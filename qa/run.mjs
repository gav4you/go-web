// Runs the browser checks and writes what happened to a file.
//
//	node run.mjs                          all checks in Chromium
//	node run.mjs --browser firefox        chromium, chrome, msedge, firefox, webkit,
//	                                      safari on a Mac, or android for a phone
//	                                      that adb can reach
//	node run.mjs --program FILE           this program, such as an old version, which
//	                                      nobody drives. --browser says what it is
//	node run.mjs --only delivery,cancel   checks whose id starts like this
//	node run.mjs --part 1/2               every second check, for slow machines
//	node run.mjs --repeat 10              every check ten times
//	node run.mjs --random 5000:200        200 random pages, from number 5000 on, or new:200
//	                                      for pages that nobody has tried
//	node run.mjs --out DIR                where to build the sites and write results
import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import { join, resolve } from "node:path";
import { monitorEventLoopDelay } from "node:perf_hooks";
import { parseArgs } from "node:util";
import { launch, NotHere, platform, run, Test } from "./lib.mjs";
import address from "./checks/address.mjs";
import canvas from "./checks/canvas.mjs";
import editor from "./checks/editor.mjs";
import delivery from "./checks/delivery.mjs";
import edges from "./checks/edges.mjs";
import events from "./checks/events.mjs";
import failures from "./checks/failures.mjs";
import jobs from "./checks/jobs.mjs";
import landing from "./checks/landing.mjs";
import native from "./checks/native.mjs";
import news from "./checks/news.mjs";
import offline from "./checks/offline.mjs";
import parts from "./checks/parts.mjs";
import release from "./checks/release.mjs";
import requests from "./checks/requests.mjs";
import same from "./checks/same.mjs";
import swaps from "./checks/swaps.mjs";
import timing from "./checks/timing.mjs";
import turns from "./checks/turns.mjs";
import use from "./checks/use.mjs";

const { values: flags } = parseArgs({
	options: {
		browser: { type: "string", default: "chromium" },
		program: { type: "string" },
		only: { type: "string", default: "" },
		part: { type: "string", default: "1/1" },
		repeat: { type: "string", default: "1" },
		random: { type: "string", default: "1:100" },
		out: { type: "string", default: join(platform, "out", "qa") },
		workers: { type: "string" },
	},
});
const out = resolve(flags.out);
const exe = process.platform == "win32" ? ".exe" : "";
const world = { name: flags.browser, program: flags.program, out, goweb: join(out, "goweb" + exe), replay: join(out, "replay" + exe), landing: join(out, "landing" + exe), bases: { root: "/" } };

const only = flags.only.split(",").filter(Boolean);
const [part, of] = flags.part.split("/").map(Number);
const checks = [...use, ...delivery, ...failures, ...native, ...landing, ...release, ...same, ...parts, ...requests, ...events, ...address, ...news, ...offline, ...canvas, ...editor, ...jobs, ...turns, ...edges, ...swaps, ...timing].filter((c) => !only.length || only.some((id) => c.id.startsWith(id))).filter((_, i) => i % of == part - 1);
if (!checks.length) throw Error(`no check has an id like ${flags.only}, or part ${flags.part} is empty`);

// Build the tools and every site that the chosen checks need.
const began = performance.now();
mkdirSync(join(out, "sites"), { recursive: true });
rmSync(join(out, "traces", world.name), { recursive: true, force: true });
await Promise.all([run("go", "build", "-o", world.goweb, "./cmd/goweb"), run("go", "build", "-o", world.replay, "./internal/replay"), run("go", "build", "-C", "../examples/landing", "-o", world.landing, ".")]);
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
// The lab's program writes random pages, and compares them with Go before a browser gets them. What it says is
// for the check to tell, because nothing else needs these pages.
const random = async () => {
	const [from, pages] = flags.random.split(":");
	const seed = from == "new" ? 1000 * Math.floor(Date.now() / 1000) : from;
	const args = ["-goweb", "../../..", "-site", join(out, "sites", "random"), "-seed", seed, "-pages", pages];
	const wrong = await run("go", "run", "-C", "../lab/experiments/WEB-001-random-pages", ".", ...args).then(() => "", (e) => e.stdout + e.stderr);
	world.random = { numbers: `${seed}:${pages}`, wrong };
};
const wanted = new Set(checks.flatMap((c) => c.sites ?? []).concat("repo", "root", "trace"));
await Promise.all([
	run(world.replay, "build", join(out, "sites", "conform")),
	wanted.has("grid") && run("go", "run", "./internal/grid", join(out, "sites", "grid")),
	wanted.has("random") && random(),
	...Object.entries(sites)
		.filter(([name]) => wanted.has(name))
		.map(([name, args]) => run(world.goweb, "export", "--base", "/repo/", ...args, "--out", join(out, "sites", name))),
]);
console.log(`built in ${((performance.now() - began) / 1000).toFixed(1)} s`);

world.browser = await launch(world.name, world);
// How long a check can take. GitHub's Macs for Safari are slow, and so are emulated phones.
world.minutes = world.browser.phone ? 15 : world.name == "safari" ? 10 : 5;
const results = new Map();
const one = async (check, alone) => {
	const t = new Test(world);
	const start = performance.now();
	const result = { result: "passed" };
	const pauses = monitorEventLoopDelay();
	pauses.enable();
	let timer;
	try {
		// "apart" checks need two browser profiles that know nothing of each other.
		if (check.apart && world.name == "safari") throw new NotHere("Safari's driver has one profile for all windows");
		const { minutes } = world;
		const limit = new Promise((_, fail) => (timer = setTimeout(() => fail(Error(`took longer than ${minutes} minutes. The last step was ${t.step}`)), minutes * 60000)));
		const skipped = await Promise.race([check.run(t), limit]);
		if (typeof skipped == "string") Object.assign(result, { result: "not tested", why: skipped });
	} catch (e) {
		if (e instanceof NotHere) Object.assign(result, { result: "not tested", why: e.message });
		const [what, log] = e.message.split("\nCall log:"); // Playwright's, the end says what it waited for
		const why = what + (log ? " " + log.replace(/\s+/g, " ").slice(-500) : "") + (e.cause ? ": " + e.cause.message : "");
		if (result.result == "passed") Object.assign(result, { result: "failed", why: why.slice(0, 1500) });
	}
	clearTimeout(timer);
	pauses.disable();
	// The servers of the checks are in this program, too, and stand still with it.
	const still = pauses.max / 1e9;
	if (still > 1) t.notes.stoodStill = +still.toFixed(1);
	if (still > 1 && result.result == "failed") result.why += `\n           (this program stood still for ${still.toFixed(1)} s in that time)`;
	await t.end();
	const more = [result.why, ...(t.notes.untested ?? []).map((what) => "not tested: " + what)].filter(Boolean);
	console.log([`${result.result.padEnd(10)} ${check.id} (${((performance.now() - start) / 1000).toFixed(1)} s)`, ...more].join("\n           "));
	if (alone) return result.result;
	// One failure is enough: what works most of the time doesn't work.
	const all = results.get(check.id) ?? { id: check.id, area: check.area, name: check.name, runs: 0, failures: [] };
	all.runs++;
	if (result.result == "failed") all.failures.push(result.why);
	const worst = all.failures.length ? { result: "failed", why: all.failures[0] } : all.result == "not tested" ? {} : result;
	results.set(check.id, Object.assign(all, worst, Object.keys(t.notes).length && { notes: t.notes }));
};
// Playing several videos at a time is work, most of all for the Macs of GitHub,
// which have no graphics card. A browser without a driver starts anew for every
// check. Checks that measure time run alone, after the others.
const cores = os.availableParallelism();
const atOnce = flags.workers ?? (["safari", "android"].includes(world.name) ? 1 : world.program || cores < 4 || process.platform == "darwin" ? cores - 1 : Math.min(6, 2 * cores - 2));
const repeat = Array(Number(flags.repeat)).fill(checks).flat();
const queue = repeat.filter((c) => !c.alone);
await Promise.all(
	Array.from({ length: Math.max(1, atOnce) }, async () => {
		while (queue.length) await one(queue.shift());
	}),
);
for (const check of repeat.filter((c) => c.alone)) await one(check);

// What failed runs once more, with the computer to itself. That changes no
// result, but it helps to find the reason.
const list = checks.map((c) => results.get(c.id));
for (const r of list.filter((r) => r.result == "failed")) {
	console.log("once more, alone: " + r.id);
	r.alone = await one(checks.find((c) => c.id == r.id), true);
}
const count = (kind) => list.filter((r) => r.result == kind).length;
const git = (...args) => run("git", ...args).then((out) => out.trim(), () => "unknown"); // a copy may have no history
const report = {
	browser: world.name,
	version: world.browser.version(),
	system: world.browser.system ?? `${os.type()} ${os.release()} ${os.arch()}`,
	processor: `${os.cpus().length} x ${os.cpus()[0]?.model}`,
	machine: process.env.GITHUB_ACTIONS ? "GitHub Actions, " + process.env.ImageOS : "cloud container",
	commit: process.env.COMMIT ?? (await git("rev-parse", "HEAD")),
	changed: !process.env.GITHUB_SHA && (await git("status", "--porcelain", "..")) != "",
	go: (await run("go", "env", "GOVERSION")).trim(),
	release: JSON.parse(readFileSync(join(out, "sites", "repo.manifest.json"))).release, // the same on every system
	date: new Date().toISOString(),
	repeat: Number(flags.repeat),
	passed: count("passed"),
	failed: count("failed"),
	untested: count("not tested"),
	checks: list,
};
await world.browser.close();
writeFileSync(join(out, world.name + ".json"), JSON.stringify(report, null, "\t") + "\n");
const times = report.repeat > 1 ? `, each ${report.repeat} times` : "";
console.log(`${world.name} ${report.version}: ${report.passed} passed, ${report.failed} failed, ${report.untested} not tested${times}, in ${((performance.now() - began) / 1000).toFixed(0)} s`);
process.exit(report.failed ? 1 : 0);
