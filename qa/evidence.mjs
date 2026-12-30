// Puts the results of a run on GitHub into ../evidence: the reports, the recorded
// steps, and the tables of STATUS.md. The sizes in ../README.md come from here, too.
//
//	gh run download <run> --dir DIR
//	node evidence.mjs --from DIR --run <run>
import { execFileSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { parseArgs } from "node:util";
import { gzipSync } from "node:zlib";
import { platform } from "./lib.mjs";

const { values: flags } = parseArgs({ options: { from: { type: "string" }, run: { type: "string" } } });
const evidence = join(platform, "..", "evidence");
const read = (...path) => JSON.parse(readFileSync(join(...path)));

const order = ["chromium", "chrome", "msedge", "firefox", "webkit", "safari", "android"];
const names = { chromium: "Chromium", chrome: "Chrome", msedge: "Edge", firefox: "Firefox", webkit: "WebKit", safari: "Safari", android: "Chrome" };
const systems = { ubuntu: "Linux", windows: "Windows", macos: "macOS", 35: "Android 15, emulated", 37.2: "Android 17, emulated", 79: "79, Linux", 83: "83, Linux", 86: "86, Linux" };
const old = (r) => /-(79|83|86)$/.test(r.id); // from 2020

// The recordings of the comparison with Go are large and the same everywhere, so
// the count in the report has to do.
const kept = /^(static|native)-(first-visit|second-visit|search)\.json$/;

const reports = [];
for (const folder of readdirSync(flags.from).sort()) {
	// Slow browsers do their checks in two parts, such as android-35-1 and android-35-2.
	const [browser, system] = folder.split("-");
	const file = join(flags.from, folder, browser + ".json");
	if (!systems[system] || !existsSync(file)) continue;
	const id = `${browser}-${system}`;
	const report = read(file);
	const other = reports.find((r) => r.id == id);
	if (other) {
		other.checks.push(...report.checks);
		for (const key of ["passed", "failed", "untested"]) other[key] += report[key];
	} else {
		reports.push({ id, title: `${names[browser]} ${systems[system]}`, ...report });
		rmSync(join(evidence, "traces", id), { recursive: true, force: true });
	}
	const traces = join(flags.from, folder, "traces", browser);
	for (const name of existsSync(traces) ? readdirSync(traces).filter((n) => kept.test(n)) : []) {
		cpSync(join(traces, name), join(evidence, "traces", id, name));
	}
}
reports.sort((a, b) => old(a) - old(b) || order.indexOf(a.browser) - order.indexOf(b.browser) || (a.id < b.id ? -1 : 1));

const number = (n) => n.toLocaleString("en");
const table = (head, ...rows) => [head, head.map(() => "---"), ...rows].map((row) => `| ${row.join(" | ")} |`).join("\n");
const find = (report, id) => report.checks.find((c) => c.id == id);
const checks = reports.find((r) => r.browser == "chromium").checks;
mkdirSync(join(evidence, "results"), { recursive: true });
for (const { id, title, ...report } of reports) {
	report.checks.sort((a, b) => checks.findIndex((c) => c.id == a.id) - checks.findIndex((c) => c.id == b.id));
	writeFileSync(join(evidence, "results", id + ".json"), JSON.stringify(report, null, "\t") + "\n");
}
const areas = [...new Set(checks.map((c) => c.area))];
const full = reports.filter((r) => r.checks.length > 1); // a browser that is too old only has to say so
const tables = {};

tables.browsers = table(
	["Browser", "Version", "System", "Each check ran", "Passed every time", "Failed once or more", "Not tested"],
	...reports.map((r) => [r.title, r.version, `${r.system}, ${r.processor.replace(/\s+/g, " ").trim()}`, r.repeat == 1 ? "once" : r.repeat + " times", r.passed, r.failed, r.untested]),
);

tables.areas = table(
	["Area", ...full.map((r) => r.title)],
	...areas.map((area) => [
		area,
		...full.map((r) => {
			const list = r.checks.filter((c) => c.area == area);
			const count = (result) => list.filter((c) => c.result == result).length;
			return `${count("passed")} of ${list.length}${count("failed") ? `, ${count("failed")} failed` : ""}`;
		}),
	]),
);

const signs = { passed: "yes", failed: "**no**", "not tested": "not tested" };
tables.checks = table(["Area", "Check", ...full.map((r) => r.title)], ...checks.map((c) => [c.area, c.name, ...full.map((r) => signs[find(r, c.id)?.result] ?? "")]));

// One line for each reason, with all the checks that it applies to.
const list = (result) =>
	reports
		.flatMap((r) => {
			const why = Object.groupBy(r.checks.filter((c) => c.result == result), (c) => c.why.replace(/\s+/g, " ").slice(0, 300));
			const times = (c) => (c.failures.length ? ` (${c.failures.length} of ${c.runs} times)` : "");
			return Object.entries(why).map(([reason, found]) => `- ${r.title}, ${found.map((c) => c.id + times(c)).join(", ")}: ${reason}`);
		})
		.join("\n") || "None.";
const parts = reports.flatMap((r) => r.checks.flatMap((c) => (c.notes?.untested ?? []).map((what) => `- ${r.title}, a part of ${c.id}: ${what}`)));
tables.untested = [list("not tested"), ...parts].join("\n");
tables.failed = list("failed");
const runs = reports.flatMap((r) => r.checks).filter((c) => c.result != "not tested");
tables.rate = `In all browsers together, checks ran ${number(runs.reduce((n, c) => n + c.runs, 0))} times, and ${number(runs.reduce((n, c) => n + c.failures.length, 0))} of these failed.`;

const [chromium] = reports;
const part = (x) => `${number(x.bytes)} in ${x.requests}`;
tables.sizes = table(
	["Course page", "Opening, bytes in requests", "Of these JavaScript", "First Play, without the video", "Playing again", "Second visit"],
	...["auto", "bundle"].flatMap((mode) =>
		[1, 100, 10000].map((n) => {
			const { opening, firstPlay, secondVisit } = find(chromium, `delivery-${mode}-${n}`).notes;
			return [`${mode == "auto" ? "Divided" : "One bundle"}, ${number(n)} course${n > 1 ? "s" : ""}`, part(opening), number(opening.script), part(firstPlay), "0", part(secondVisit)];
		}),
	),
);

// The same page code with Go's own way into the browser.
const temp = mkdtempSync(join(tmpdir(), "evidence-"));
const size = (code) => [number(code.length), number(gzipSync(code, { level: 9 }).length)];
const wasm = (experiment) => {
	const file = join(temp, "compare.wasm");
	const env = { ...process.env, GOOS: "js", GOARCH: "wasm", GOEXPERIMENT: experiment };
	execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", file, "./internal/compare"], { cwd: platform, env });
	return size(readFileSync(file));
};
execFileSync("go", ["run", "./cmd/goweb", "export", "--base", "/repo/", "--out", join(temp, "site")], { cwd: platform });
const assets = readdirSync(join(temp, "site", "assets"));
const script = (name) => size(readFileSync(join(temp, "site", "assets", assets.find((file) => RegExp(`^${name}-[0-9a-f]+\\.js$`).test(file)))));
const code = { page: script("lesson"), player: script("lesson-player"), scene: script("lesson-scene"), wasm: wasm(""), old: wasm("nojsonv2") };
rmSync(temp, { recursive: true });
if (code.page[1] != number(find(chromium, "delivery-auto-1").notes.opening.script)) throw Error("the run was with other page code than this folder has");
tables.wasm = table(
	["The code of the course page", "Bytes", "Compressed"],
	["This platform, before the page can be used", ...code.page],
	["This platform, more with the first Play", ...code.player],
	["This platform, more with the 3D model", ...code.scene],
	["Go's WebAssembly", ...code.wasm],
	["Go's WebAssembly, with the older and smaller JSON package", ...code.old],
);
const readme = {
	sizes: `${table(["", "Bytes"], ["Go's own WebAssembly target, Go 1.27", code.wasm[1]], ["This platform", code.page[1]])}

The rest comes when it is used: ${code.player[1]} bytes of code with the first Play, and ${code.scene[1]} when someone
opens the 3D model.`,
};

const lines = { none: "none", fast: "165 ms, 9 Mbit/s", slow: "560 ms, 1.6 Mbit/s" };
tables.times = table(
	["Browser", "Network", "Text visible", "Play can be pressed", "Click to answer", "Click to first picture", "The same with one bundle"],
	...full.filter((r) => find(r, "time-none-auto")?.result == "passed").flatMap((r) =>
		Object.entries(lines).map(([line, name]) => {
			const [auto, bundle] = ["auto", "bundle"].map((mode) => find(r, `time-${line}-${mode}`)?.notes?.milliseconds ?? {});
			return [r.title, name, auto.text, auto.usable, auto.click, auto.picture, bundle.picture].map((x) => x ?? "");
		}),
	),
);

const same = find(chromium, "same-auto").notes;
const grid = find(chromium, "same-grid").notes;
const all = (limits) => Object.values(limits).reduce((a, b) => a + b, 0);
const random = full.map((r) => find(r, "same-random")?.notes).filter((n) => n?.pages); // new ones in every job
const steps = (r) => ["trace-static", "trace-native"].map((id) => find(r, id)?.notes?.steps ?? 0).reduce((a, b) => a + b);
tables.same = `* ${number(same.values)} values from page code in the style of ordinary programs, in three forms of the build.
* ${number(grid.cases)} cases of ${number(grid.functions)} small functions, one for each operation, type and kind of place, with the
  values that are most likely to go wrong. In ${number(grid.stops)} cases Go stops, and so does the page, with the same
  words. In ${number(all(grid.limits))} cases the page stops at one of the limits that
  [the guide](../platform/emit/README.md#where-a-browser-differs-from-go) names, where Go goes on.
${Object.entries({
	interfaces: "that put values of every kind of type into interfaces, compare them, ask for their types and methods, and change them",
	printing: "that print values of every kind with every verb, flag, width and precision, and write and read numbers",
	generic: "and methods with type parameters, with every kind of type",
	pointers: "with pointers to every kind of value in every place, and with slices of arrays",
	packages: "that ask everything of Go's own packages that page code can use",
	times: "that ask everything of package time, with times, layouts and time zones by chance",
	numbers: "that ask everything of package math and of the packages for numbers by chance",
	letters: "that ask others about texts once more, on a page where no text has a byte that is no letter",
	loops: "with loops over functions, inside of each other and left in every way, also with goto",
	ends: "with deferred calls, for every way to leave a function and to go on after a panic",
	order: "with statements in which several parts can fail or change each other",
	reads: "with a call next to a value that it changes, in every kind of statement",
	keys: "that do steps by chance with maps, whose keys have thirty types",
	json: "that read and write JSON with every kind of type, also broken texts and those that come in parts",
})
	.map(([id, what]) => {
		const { cases, functions, stops, limits } = find(chromium, "same-" + id).notes;
		const less = all(limits) ? `, and in ${number(all(limits))} only the page does, at a limit` : "";
		return `* ${number(cases)} cases of ${number(functions)} functions ${what}. In ${number(stops)} cases both stop${less}.\n`;
	})
	.join("")}* ${number(random.reduce((sum, n) => sum + n.pages, 0))} random pages with ${number(random.reduce((sum, n) => sum + n.notes, 0))} values, in ${random.length} browsers with other pages in each.
* The other case of every Unicode character.
* The steps of real lessons, recorded in the browser and repeated by native Go: ${full.map((r) => `${steps(r)} from ${r.title}`).join("; ")}.`;

const pages = join(flags.from, "pages-check");
if (existsSync(pages)) {
	cpSync(join(pages, "demo.manifest.json"), join(evidence, "manifest.json"));
	const live = read(pages, "live", "live.json");
	writeFileSync(join(evidence, "results", "pages.json"), JSON.stringify(live, null, "\t") + "\n");
	const manifest = read(evidence, "manifest.json");
	tables.files = table(
		["File", "Downloaded when", "Bytes", "Compressed"],
		...manifest.files.map((f) => [`\`${f.url.slice(manifest.base.length) || "(home page)"}\``, f.trigger, number(f.bytes), number(f.compressed)]),
	);
	const { files, missing, search, lesson } = live.checks;
	tables.release = `Release \`${manifest.release}\` has ${manifest.files.length} files with ${number(files.bytes)} bytes. This run opened them in ${live.browser}
under the address that GitHub Pages will use, with WebAssembly removed from the browser: every file as
the manifest says (${files.result}), an address that doesn't exist (${missing.result}), the search with the same
results as native Go (${search.result}), and a lesson with nothing else requested (${lesson.result}).`;
}
const { commit, go, date } = chromium;
tables.run = `[Run ${flags.run}](https://github.com/gav4you/go-web/actions/runs/${flags.run}) on ${date.slice(0, 10)}, commit \`${commit.slice(0, 12)}\`, ${go}.`;

for (const [file, texts] of [[join(evidence, "STATUS.md"), tables], [join(evidence, "..", "README.md"), readme]]) {
	let page = readFileSync(file, "utf8");
	for (const [name, text] of Object.entries(texts)) {
		const pattern = RegExp(`(<!-- ${name} -->\n)[^]*?(<!-- end -->)`);
		if (!pattern.test(page)) throw Error(`${file} has no place for ${name}`);
		page = page.replace(pattern, (_, begin, end) => `${begin}${text}\n${end}`);
	}
	writeFileSync(file, page);
}
console.log(tables.browsers);
