// Runs the browser checks and writes what happened to a file.
//
//	node run.mjs                          all checks in Chromium
//	node run.mjs --browser firefox        chromium, chrome, msedge, firefox, webkit,
//	                                      safari or iphone (in the Simulator) on a
//	                                      Mac, or android for a phone that adb can
//	                                      reach
//	node run.mjs --only delivery,cancel   checks whose id starts like this
//	node run.mjs --part 1/2               every second check, for slow machines
//	node run.mjs --out DIR                where to build the sites and write results
import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import { join, resolve } from "node:path";
import { parseArgs } from "node:util";
import { launch, NotHere, platform, run, Test } from "./lib.mjs";
import delivery from "./checks/delivery.mjs";
import failures from "./checks/failures.mjs";
import native from "./checks/native.mjs";
import release from "./checks/release.mjs";
import same from "./checks/same.mjs";
import timing from "./checks/timing.mjs";
import use from "./checks/use.mjs";

const { values: flags } = parseArgs({
	options: {
		browser: { type: "string", default: "chromium" },
		only: { type: "string", default: "" },
		part: { type: "string", default: "1/1" },
		out: { type: "string", default: join(platform, "out", "qa") },
		workers: { type: "string" },
	},
});
const out = resolve(flags.out);
const exe = process.platform == "win32" ? ".exe" : "";
const world = { name: flags.browser, out, goweb: join(out, "goweb" + exe), replay: join(out, "replay" + exe), bases: { root: "/" } };

const only = flags.only.split(",").filter(Boolean);
const [part, parts] = flags.part.split("/").map(Number);
const checks = [...use, ...delivery, ...failures, ...native, ...release, ...same, ...timing].filter((c) => !only.length || only.some((id) => c.id.startsWith(id))).filter((_, i) => i % parts == part - 1);
if (!checks.length) throw Error(`no check has an id like ${flags.only}, or part ${flags.part} is empty`);

// Build the tools and every site that the chosen checks need.
const began = performance.now();
mkdirSync(join(out, "sites"), { recursive: true });
rmSync(join(out, "traces", world.name), { recursive: true, force: true });
await Promise.all([run("go", "build", "-o", world.goweb, "./cmd/goweb"), run("go", "build", "-o", world.replay, "./internal/replay")]);
const sites = {
	repo: [],
	root: ["--base", "/"],
	trace: ["--trace"],
	"auto-1": ["--courses", "1"],
	"auto-100": ["--courses", "100"],
	"auto-10000": ["--courses", "10000"],
	"bundle-1": ["--courses", "1", "--delivery", "bundle"],
	"bundle-100": ["--courses", "100", "--delivery", "bundle"],
	"bundle-10000": ["--courses", "10000", "--delivery", "bundle"],
};
const wanted = new Set(checks.flatMap((c) => c.sites ?? []).concat("repo", "root", "trace"));
await Promise.all([
	run(world.replay, "build", join(out, "sites", "conform")),
	wanted.has("grid") && run("go", "run", "./internal/grid", join(out, "sites", "grid")),
	...Object.entries(sites)
		.filter(([name]) => wanted.has(name))
		.map(([name, args]) => run(world.goweb, "export", "--base", "/repo/", ...args, "--out", join(out, "sites", name))),
]);
console.log(`built in ${((performance.now() - began) / 1000).toFixed(1)} s`);

world.browser = await launch(world.name);
const results = [];
const one = async (check, first) => {
	const t = new Test(world);
	const start = performance.now();
	const result = { id: check.id, area: check.area, name: check.name, result: "passed" };
	let timer;
	try {
		// "apart" checks need two browser profiles that know nothing of each other.
		if (check.apart && ["safari", "iphone"].includes(world.name)) throw new NotHere("Safari's driver has one profile for all windows");
		const limit = new Promise((_, fail) => (timer = setTimeout(() => fail(Error("took longer than 3 minutes. The last step was " + t.step)), 180000)));
		const skipped = await Promise.race([check.run(t), limit]);
		if (typeof skipped == "string") Object.assign(result, { result: "not tested", why: skipped });
	} catch (e) {
		if (e instanceof NotHere) Object.assign(result, { result: "not tested", why: e.message });
		const why = e.message.split("\nCall log")[0] + (e.cause ? ": " + e.cause.message : "");
		if (result.result == "passed") Object.assign(result, { result: "failed", why: why.slice(0, 1500) });
	}
	clearTimeout(timer);
	await t.end();
	if (first) {
		result.firstTry = first.why;
		// A second try that can't be made doesn't make up for the first one.
		if (result.result == "not tested") Object.assign(result, { result: "failed", why: `${first.why}. There was no second try: ${result.why}` });
	}
	if (Object.keys(t.notes).length) result.notes = t.notes;
	results.push(result);
	console.log(`${result.result.padEnd(10)} ${check.id} (${((performance.now() - start) / 1000).toFixed(1)} s)${result.why ? "\n           " + result.why : ""}`);
};
// Playing several videos at a time is work. Checks that measure time run alone,
// after the others.
const cores = os.availableParallelism();
const atOnce = flags.workers ?? (["safari", "iphone", "android"].includes(world.name) ? 1 : cores < 4 ? cores - 1 : Math.min(6, 2 * cores - 2));
const queue = checks.filter((c) => !c.alone);
await Promise.all(
	Array.from({ length: Math.max(1, atOnce) }, async () => {
		while (queue.length) await one(queue.shift());
	}),
);
for (const check of checks.filter((c) => c.alone)) await one(check);

// The virtual computers of GitHub sometimes stand still for seconds. What failed
// gets a second try with the computer to itself, and the report tells about the
// first one.
for (const first of results.filter((r) => r.result == "failed")) {
	console.log("second try of " + first.id);
	results.splice(results.indexOf(first), 1);
	await one(checks.find((c) => c.id == first.id), first);
}
const second = results.filter((r) => r.result == "passed" && r.firstTry);
if (process.env.GITHUB_ACTIONS) for (const r of second) console.log(`::warning title=${world.name} passed ${r.id} on the second try::${r.firstTry.replaceAll("\n", " ")}`);

results.sort((a, b) => checks.findIndex((c) => c.id == a.id) - checks.findIndex((c) => c.id == b.id));
const count = (kind) => results.filter((r) => r.result == kind).length;
const report = {
	browser: world.name,
	version: world.browser.version(),
	system: world.browser.system ?? `${os.type()} ${os.release()} ${os.arch()}`,
	processor: `${os.cpus().length} x ${os.cpus()[0]?.model}`,
	machine: process.env.GITHUB_ACTIONS ? "GitHub Actions, " + process.env.ImageOS : "cloud container",
	commit: process.env.COMMIT ?? (await run("git", "rev-parse", "HEAD")).trim(),
	changed: !process.env.GITHUB_SHA && (await run("git", "status", "--porcelain", "..")).trim() != "",
	go: (await run("go", "env", "GOVERSION")).trim(),
	release: JSON.parse(readFileSync(join(out, "sites", "repo.manifest.json"))).release, // the same on every system
	date: new Date().toISOString(),
	passed: count("passed"),
	passedOnSecondTry: second.length,
	failed: count("failed"),
	untested: count("not tested"),
	checks: results,
};
await world.browser.close();
writeFileSync(join(out, world.name + ".json"), JSON.stringify(report, null, "\t") + "\n");
console.log(`${world.name} ${report.version}: ${report.passed} passed${second.length ? ` (${second.length} on the second try)` : ""}, ${report.failed} failed, ${report.untested} not tested, in ${((performance.now() - began) / 1000).toFixed(0)} s`);
process.exit(report.failed ? 1 : 0);
