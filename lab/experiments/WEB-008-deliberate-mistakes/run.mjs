// Puts mistakes into the JavaScript that connects page code with the page, one at a time, and sees whether a
// test notices it in Chrome. It prints a line for each: the test, and the place with the mistake in brackets.
//
//	node --expose-internals run.mjs COPY PART/OF KNOWN.txt BROWSER PROGRAM ""|new|all [TESTS]
//
// COPY is a copy of this repository, and gets changed. KNOWN.txt has lines from an earlier run: what a test
// noticed then is tried with this test first, and what none did is left out. With "new", it is the other way
// round: only mistakes that no test noticed, or that KNOWN.txt doesn't have. With "all", none is left out.
// BROWSER is chrome, or chromium for the one that Playwright brings. PROGRAM is the browser for the experiments of
// the lab, or "". TESTS is one of the groups below, such as WEB-017, and then only this one looks for the mistakes.
import { spawn } from "node:child_process";
import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { mistakes } from "./mistakes.mjs";

const [, , copy, share, known, browser, program, which, tests] = process.argv;
const [part, of] = share.split("/").map(Number);

// The platform's own checks. Those that measure how long something takes don't look at mistakes, and nor do
// those with the same page code and more data.
const checks = [];
for (const file of readdirSync(join(copy, "qa", "checks"))) checks.push(...(await import(pathToFileURL(join(copy, "qa", "checks", file)))).default.filter((c) => !c.alone).map((c) => c.id));
const measures = /^(delivery-(auto-100|bundle)|native-slow|time-|look|wasm-)/;
const quick = /^(landing|order|keys|fields|early|others|back|elements|saving|cancel|tabs|native-same)/;

// One failure is enough, so the quick tests come first.
const own = (list) => ["qa", process.execPath, ["run.mjs", "--browser", browser, "--only", list.join()], /^failed +(\S+)/m];
const lab = (name) => ["lab/experiments/" + readdirSync(join(copy, "lab", "experiments")).find((f) => f.startsWith(name)), "go", ["run", ".", "-browser", "chrome", "-program", program]];
const groups = {
	"quick checks": own(checks.filter((id) => quick.test(id))),
	"WEB-002": lab("WEB-002"),
	"WEB-005": lab("WEB-005"),
	"other checks": own(checks.filter((id) => !quick.test(id) && !measures.test(id))),
	"WEB-003": lab("WEB-003"),
	"WEB-017": lab("WEB-017"),
};
if (tests && !groups[tests]) throw Error(`there are no tests called ${tests}, only ${Object.keys(groups).join(", ")}`);

// fails runs a group, and returns the name of the test that failed first, or nothing.
const fails = (name, [folder, command, args, failed]) =>
	new Promise((yes) => {
		const child = spawn(command, args, { cwd: join(copy, folder), detached: true, stdio: ["ignore", "pipe", "pipe"] });
		const stop = () => {
			try {
				process.kill(-child.pid, "SIGKILL"); // with its browsers
			} catch {}
		};
		process.once("exit", stop);
		let out = "", what;
		const read = (text) => {
			out += text;
			if ((what ??= failed && out.match(failed)?.[1])) stop();
		};
		child.stdout.on("data", read);
		child.stderr.on("data", read);
		child.on("close", (status) => {
			stop();
			process.off("exit", stop);
			if (status && process.env.VERBOSE) console.error(out);
			yes(what || (status ? name : undefined));
		});
	});

// A test can fail for a reason of its own. So it has only noticed a mistake when it fails twice.
const noticed = async (name, group) => {
	for (;;) {
		const what = await fails(name, group);
		if (!what || (await fails(what, checks.includes(what) ? own([what]) : group))) return what;
	}
};

const all = async (first) => {
	if (tests) return noticed(tests, groups[tests]);
	if (checks.includes(first)) {
		if (await noticed(first, own([first]))) return first;
	} else if (groups[first] && (await noticed(first, groups[first]))) return first;
	for (const [name, group] of Object.entries(groups)) {
		const start = Date.now(), what = name != first && (await noticed(name, group));
		if (process.env.TIMES) console.error(`${name}: ${((Date.now() - start) / 1000).toFixed(0)} s ${what || ""}`);
		if (what) return what;
	}
};

const short = (text, n) => text.replace(/\s+/g, " ").replace(RegExp(`^(.{${n}}).{2,}$`), "$1…");
const jobs = [];
for (const [name, folder] of [["web.js", "web"], ["first.js", "pages"], ["start.js", "emit"]]) {
	const file = join(copy, "platform", folder, name), code = readFileSync(file, "utf8");
	const times = {};
	for (const [from, to, now] of mistakes(code)) {
		const before = code.slice(code.lastIndexOf("\n", from - 1) + 1, from).trimStart(), after = code.slice(to).split("\n", 1)[0];
		let text = `${before.length > 50 ? "…" + before.slice(-49) : before}[${short(code.slice(from, to), 50)} -> ${short(now, 20)}]${to - from > 80 ? "" : short(after, 30)}`;
		times[text] = (times[text] || 0) + 1;
		if (times[text] > 1) text += ` (${times[text]})`;
		jobs.push({ file, code, now: code.slice(0, from) + now + code.slice(to), line: `${name} ${code.slice(0, from).split("\n").length}: ${text}`, key: `${name}: ${text}` });
	}
}
const before = new Map(
	(existsSync(known) ? readFileSync(known, "utf8") : "").split(/\r?\n/).flatMap((line) => {
		const [, by, file, text] = line.match(/^(.{22})  (\S+) \d+: (.*)$/) || [];
		return by ? [[`${file}: ${text}`, by.trim()]] : [];
	}),
);

const wrong = await all();
if (wrong) throw Error(`${wrong} fails without a mistake`);
const chosen = jobs.filter((j) => which == "all" || (which == "new" ? (before.get(j.key) ?? "NOTHING") == "NOTHING" : before.get(j.key) != "NOTHING"));
for (const j of chosen.filter((_, i) => i % of == part - 1)) {
	const first = before.get(j.key);
	writeFileSync(j.file, j.now);
	const by = (await all(first)) || "NOTHING";
	writeFileSync(j.file, j.code);
	console.log(`${by.padEnd(22)}  ${j.line}${first && first != "NOTHING" && by == "NOTHING" ? `\nWORSE: ${first} noticed this before` : ""}`);
}
process.exit(0);
