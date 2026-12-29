// Sends visitors through a small shop, each on the same way once when the browser loads every page, and once for
// each script that puts the next page into the document. Whatever they look at has to be the same. It ends with 3
// when the browser isn't here.
//
//	node run.mjs SITE FOLDER chrome|firefox PROGRAM NUMBER SEED [NAME]
//
// SITE is the program that serves the shop, FOLDER has the scripts, PROGRAM is the browser, or "", NUMBER is how
// many random ways to take after those of ways.mjs, and SEED is the first one's. With NAME, only the ways with this
// text in their name count, and it says for random ones, too, what is different.
import { spawn } from "node:child_process";
import { chrome, Missing } from "../WEB-002-ordinary-pages/chrome.mjs";
import { share } from "../WEB-002-ordinary-pages/share.mjs";
import { webdriver } from "../WEB-002-ordinary-pages/webdriver.mjs";
import { walk } from "./walk.mjs";
import { random, ways } from "./ways.mjs";

const [, , site, folder, kind, path, number, seed, only = ""] = process.argv;
const names = ["turbo", "htmx-head", "htmx-body", "htmx-part"];
const follows = ["Turbo", "HTMX, with its extension for the head", "HTMX, all in the body", "HTMX, only the main part"];
const details = !!only;

const list = [...ways, ...Array.from({ length: Number(number) }, (_, i) => random(Number(seed) + i))].filter(({ name }) => name.includes(only));
if (process.env.LAB_HELPER != "1") {
	const server = spawn(site, [folder], { stdio: ["ignore", "pipe", "inherit"] });
	process.on("exit", () => server.kill());
	process.env.SHOP = await new Promise((yes) => {
		let out = "";
		server.stdout.on("data", (text) => (out += text).includes("\n") && yes(out.trim()));
	});
	const { status } = await fetch(process.env.SHOP + "nobody/browser/slow", { method: "POST", headers: { Origin: "http://another.test" } });
	if (status != 403) throw Error("the shop takes what another website sends: " + status);
}

const start = async () => {
	// A page that the browser keeps in its memory goes on after Back. This is about pages that start again.
	const browser = await (kind == "chrome" ? chrome(path, { memory: false }) : webdriver(kind, path, { memory: false }));
	const answer = async (i) => {
		const { steps, scripts } = list[i];
		const base = (follow) => `${process.env.SHOP}visitor${i}/${follow}/`;
		const right = await walk(browser, base("browser"), steps);
		const wrong = [];
		for (const follow of scripts || names) wrong.push((await walk(browser, base(follow), steps, right)) || null);
		return wrong;
	};
	return { name: browser.name, answer, close: () => browser.close() };
};
// This page forgets what the guide asks for with HTMX, so it has to say that a part of it is missing.
const control = list.push({ steps: ways[0].steps, scripts: ["htmx-none"] }) - 1;
const { name, answers } = await share([...list.keys()], kind == "safari" ? 1 : 6, start).catch((e) => {
	if (!(e instanceof Missing)) throw e;
	console.log(e.message);
	process.exit(3);
});

if (!answers[control][0]?.told) throw Error("the test doesn't notice a page without its code: " + JSON.stringify(answers[control]));
list.pop();
const row = (name, cells) => console.log(name.padEnd(70) + cells.map((cell) => cell.padEnd(8)).join("").trimEnd());
console.log(`Does a visitor see the same as when the browser loads each page?

  same    yes
  told    no, and the page says that it stopped
  SILENT  no, and nobody is told
`);
row("", ["Turbo", "HTMX,", "HTMX,", "HTMX,"]);
row("", ["", "head", "body", "part"]);
const differences = [];
const same = follows.map(() => 0);
for (const [i, { name, steps }] of list.entries()) {
	const wrong = answers[i];
	row(name, wrong.map((w) => (w ? (w.told ? "told" : "SILENT") : "same")));
	if (name.startsWith("random way")) {
		wrong.forEach((w, j) => (same[j] += !w));
		if (!details) continue;
	}
	// What is different, and with which scripts.
	const all = new Map();
	for (const [j, w] of wrong.entries()) {
		if (!w) continue;
		let looks = 0;
		const until = steps.findIndex(([what]) => what == "look" && looks++ == w.look);
		const way = (until < 0 ? steps : steps.slice(0, until)).filter(([what]) => what != "look").map((step) => step.join(" "));
		const text = [way.join(", "), ...w.what].map((line) => `~     ${line}\n`).join("");
		all.set(text, [...(all.get(text) || []), follows[j]]);
	}
	for (const [text, scripts] of all) differences.push(`~   ${name}: ${scripts.join("; ")}\n${text}`);
}
if (Number(number) && !only) row(`\n${number} random ways, of them the same`, same.map(String));
if (differences.length) console.log(`\n~ The steps up to the first look that is different, and what is different there\n${differences.join("")}`);
console.log(`~ ${name}`);
process.exit();
