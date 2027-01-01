// Makes the mistakes of mistakes.mjs, one at a time, in a small project, and looks who tells its maker: goweb
// build, Go, the server, or the browser's console. It needs Chrome, and ends with 3 when that isn't here.
//
//	node run.mjs PLATFORM GOWEB [PROGRAM] [PART OF A NAME]
//
// PLATFORM is the platform's module, and GOWEB its command.
import { execFile, spawn } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { chrome, Missing, sleep } from "../WEB-002-ordinary-pages/chrome.mjs";
import { share } from "../WEB-002-ordinary-pages/share.mjs";
import { mistakes } from "./mistakes.mjs";

const [, , platform, goweb, path, only = ""] = process.argv;
const module = readFileSync(join(platform, "go.mod"), "utf8").match(/^module (\S+)/m)[1];
const exe = process.platform == "win32" ? ".exe" : "";

// run runs a program, and gives what it says if it fails. warned hears what it says if it works in spite of that.
// command does this in dir.
const run = (options, name, args, warned = () => {}) => new Promise((yes) => execFile(name, args, options, (error, out, err) => (error ? yes((err + out).trim() || String(error)) : (warned(err), yes("")))));
const command = (cwd, name, ...args) => run({ cwd }, name, args);

// older makes goweb with Go 1.26, which Go downloads if it isn't here.
const before127 = { ...process.env, GOTOOLCHAIN: "go1.26.0" };
const older = async (dir) => {
	const file = join(dir, "older" + exe), wrong = await run({ cwd: platform, env: before127 }, "go", ["build", "-o", file, "./cmd/goweb"]);
	if (wrong) throw Error(wrong);
	return file;
};

// windows lets git write all files again, as it does on Windows, where it changes the ends of their lines.
const windows = async (dir) => {
	const settings = ["user.name=Test", "user.email=test@example.test", "commit.gpgsign=false", "core.autocrlf=true", "core.safecrlf=false"].flatMap((s) => ["-c", s]);
	for (const args of ["init -q", "add .", "commit -q -m All", "rm -r -q --cached .", "reset -q --hard"]) {
		const wrong = await command(dir, "git", ...settings, ...args.split(" "));
		if (wrong) throw Error(wrong);
	}
};

const change = (dir, list) => {
	for (const [file, from, to] of list) {
		const place = join(dir, file);
		if (!from) mkdirSync(dirname(place), { recursive: true }), writeFileSync(place, "");
		const text = readFileSync(place, "utf8");
		if (!text.includes(from)) throw Error(`${file} doesn't have ${from}`);
		writeFileSync(place, text.replaceAll(from, to.replaceAll("PLATFORM", module)));
	}
};

// project writes the project with these changes into dir.
const project = (dir, changes) => {
	cpSync("_site", dir, { recursive: true });
	for (const file of readdirSync(dir, { recursive: true }).filter((f) => f.endsWith(".go"))) writeFileSync(join(dir, file), readFileSync(join(dir, file), "utf8").replaceAll("PLATFORM", module));
	writeFileSync(join(dir, "go.mod"), `module example.test/site\n\ngo 1.26\n\nrequire ${module} v0.0.0\n\nreplace ${module} => ${JSON.stringify(platform)}\n`);
	change(dir, changes);
};

// makes makes the mistake, and gives [who tells its maker, what they say], or how the page goes on without a word.
const makes = async (browser, { changes, later = [], checked, installed, windows: other, before, presses = "document.querySelector('#price, #prise')", does, names }) => {
	const dir = mkdtempSync(join(tmpdir(), "WEB-009-"));
	let child, warning = "";
	try {
		project(dir, changes);
		// This is what the comments for go generate run.
		const comments = [...readFileSync(join(dir, "main.go"), "utf8").matchAll(/^\/\/go:generate go tool goweb build (.*)$/gm)].map(([, text]) => text.split(" "));
		const [comment] = comments;
		let wrong = "";
		for (const comment of comments) wrong ||= await run({ cwd: dir }, installed ? await older(dir) : goweb, ["build", ...comment], (text) => (warning += text));
		if (wrong) return ["goweb build", wrong];
		if (checked) wrong = await run({ cwd: dir, env: before127 }, await older(dir), ["build", "--check", ...comment]);
		if (other) await windows(dir), (wrong = await command(dir, goweb, "build", "--check", ...comment));
		if (wrong) return ["goweb build --check", wrong];
		change(dir, later);
		wrong = await command(dir, "go", "build", "-o", "site" + exe, ".");
		if (wrong) return ["Go", wrong];
		child = spawn(join(dir, "site" + exe), { cwd: dir, stdio: ["ignore", "pipe", "pipe"] });
		let out = "", err = "";
		child.stderr.on("data", (text) => (err += text));
		const address = await new Promise((yes) => {
			child.stdout.on("data", (text) => (out += text).includes("\n") && yes(out.trim()));
			child.on("exit", () => setTimeout(yes, 50));
		});
		if (!address) return ["the server", err];

		const t = await browser.tab();
		const said = await t.console(), start = Date.now();
		await t.go(address);
		await t.click("thing");
		await t.type("milk");
		await t.press("Enter");
		await sleep(300);
		await before?.(t);
		await (typeof presses == "string" ? t.run(`${presses}?.click()`) : presses(t));
		const fine = "document.getElementById('list')?.textContent.endsWith('milk') && document.getElementById('thing')?.value == '' && document.getElementById('cost')?.textContent.includes('1.50')";
		let works = await t.until(fine, 1000);
		const did = !works || !does || (await does(t));
		works &&= did === true;
		// The message about code that is missing comes after a second here, and the one about two pages in one
		// document after two.
		const wait = () => Date.now() - start < (said().length || err ? 2000 : 3500);
		while (!works && wait()) await sleep(50);
		const stopped = await t.run("!!document.getElementById('goweb-stopped')?.offsetHeight");
		const missing = await t.run("(() => { const e = document.getElementById('goweb-waiting'); return !!e && getComputedStyle(e).visibility == 'visible'; })()");
		await t.close();
		const told = [["goweb build", warning], ["the console", [...new Set(said())].join("\n")], ["the server", err]].filter(([, text]) => text);
		if (told.length) return told.find(([, text]) => names?.test(text)) || told[0];
		if (works) return ["", "it works"];
		return ["", stopped ? "the page stops" : missing ? "the page says that something is missing" : typeof did == "string" ? did : "the page does something else"];
	} finally {
		child?.kill();
		await sleep(50);
		rmSync(dir, { recursive: true, force: true, maxRetries: 10 });
	}
};

const list = Object.entries(mistakes).flatMap(([where, all]) => Object.keys(all).map((what) => [where, what])).filter((item) => item.join(", ").includes(only));
const start = async () => {
	const browser = await chrome(path);
	return { name: browser.name, answer: ([where, what]) => (where ? makes(browser, mistakes[where][what]) : makes(browser, { changes: [] })), close: () => browser.close() };
};
// The first is the project without a mistake.
const { name, answers } = await share([["", ""], ...list], 4, start).catch((e) => {
	if (!(e instanceof Missing)) throw e;
	console.log(e.message);
	process.exit(3);
});
const [clean] = answers.splice(0, 1);
if (clean.join() != ",it works") throw Error(`the project doesn't work without a mistake: ${clean}`);

let area;
const count = {};
for (const [i, [where, what]] of list.entries()) {
	if (where != area) console.log(`\n${(area = where)}`);
	const [who, said] = answers[i], { names } = mistakes[where][what];
	const how = !who ? (said == "it works" ? "it makes no difference" : `NOBODY, and ${said}`) : names?.test(said) ? who : `${who}, but not what it is`;
	const kind = !who ? how.split(",")[0] : names?.test(said) ? "told" : "not what it is";
	count[kind] = (count[kind] || 0) + 1;
	console.log(`  ${what.padEnd(58)}${how}`);
	if (process.env.VERBOSE && who) console.log(said.replaceAll(/\S*WEB-009-\w+[/\\]/g, "").split("\n").slice(0, 4).map((line) => "      " + line).join("\n"));
}
console.log(`\nOf ${list.length} mistakes, the maker hears of ${count.told || 0}. Of ${count["not what it is"] || 0} they hear something, but not what it is. ${count["it makes no difference"] || 0} make no difference, and nobody tells them of ${count.NOBODY || 0}.`);
console.log(`\n~ ${name}`);
process.exit();
