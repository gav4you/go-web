// Sends visitors through the shop of WEB-011, each once directly, and on the same way once more with each program that
// stands between the website and them. Whatever they look at has to be the same. It ends with 3 when the browser isn't
// here.
//
//	node between.mjs SITE FOLDER BETWEEN LOADER chrome|firefox PROGRAM [NAME]
//
// SITE is the program that serves the shop, FOLDER is one for it, BETWEEN is the program between, LOADER is
// Cloudflare's file, and PROGRAM is the browser, or "". With NAME, only the ways with this text in their name count.
import { spawn } from "node:child_process";
import { chrome, Missing } from "../WEB-002-ordinary-pages/chrome.mjs";
import { share } from "../WEB-002-ordinary-pages/share.mjs";
import { webdriver } from "../WEB-002-ordinary-pages/webdriver.mjs";
import { walk } from "../WEB-011-pages-in-one-document/walk.mjs";
import { ways } from "../WEB-011-pages-in-one-document/ways.mjs";

const [, , site, folder, between, loader, kind, path, only = ""] = process.argv;
const changes = [
	["html", "HTML", "a program makes the HTML smaller"],
	["code", "code", "it makes the JavaScript smaller, too"],
	["address", "address", "the scripts come from another address"],
	["bar", "bar", "somebody adds a bar and scripts of their own"],
	["rocket", "Rocket", "Cloudflare's Rocket Loader starts the scripts"],
];

const list = ways.filter(({ name }) => name.includes(only));
if (process.env.LAB_HELPER != "1") {
	// lines starts a program, and gives the lines that it prints when it's ready.
	const lines = (file, args, number) =>
		new Promise((yes) => {
			const child = spawn(file, args, { stdio: ["ignore", "pipe", "inherit"] });
			process.on("exit", () => child.kill());
			let out = "";
			child.stdout.on("data", (text) => (out += text).split("\n").length > number && yes(out.trim().split("\n")));
		});
	const [shop] = await lines(site, [folder], 1);
	const places = await lines(between, [shop, loader], changes.length + 1);
	process.env.PLACES = JSON.stringify({ shop, ...Object.fromEntries(places.map((line) => line.split("\t"))) });
}
const places = JSON.parse(process.env.PLACES);

const start = async () => {
	const browser = await (kind == "chrome" ? chrome(path, { memory: false }) : webdriver(kind, path, { memory: false }));
	const answer = async (i) => {
		const { steps, by } = list[i];
		const base = (name) => `${places[name]}visitor${i}-${name}/browser/`;
		const right = await walk(browser, base("shop"), steps);
		const wrong = [];
		for (const name of by || changes.map(([name]) => name)) wrong.push((await walk(browser, base(name), steps, right)) || null);
		return wrong;
	};
	return { name: browser.name, answer, close: () => browser.close() };
};
// A program that takes out all scripts leaves a page that has to say that a part of it is missing.
const control = list.push({ steps: ways[0].steps, by: ["none"] }) - 1;
const { name, answers } = await share([...list.keys()], kind == "safari" ? 1 : 6, start).catch((e) => {
	if (!(e instanceof Missing)) throw e;
	console.log(e.message);
	process.exit(3);
});
if (!answers[control][0]?.told) throw Error("the test doesn't notice a page without its scripts: " + JSON.stringify(answers[control]));
list.pop();

console.log(`Does a visitor see the same when another program changes the pages on their way?

${changes.map(([, title, what]) => `  ${title.padEnd(9)}${what}`).join("\n")}

  same    yes
  told    no, and the page says that it stopped or that a part is missing
  SILENT  no, and nobody is told
`);
const row = (name, cells) => console.log(name.padEnd(70) + cells.map((cell) => cell.padEnd(9)).join("").trimEnd());
row("", changes.map(([, title]) => title));
const differences = [];
for (const [i, { name, steps }] of list.entries()) {
	const wrong = answers[i];
	row(name, wrong.map((w) => (w ? (w.told ? "told" : "SILENT") : "same")));
	// What is different, and with which programs. What a page says when it stops is the same on every way.
	for (const [j, w] of wrong.entries()) {
		if (!w || w.told) continue;
		let looks = 0;
		const until = steps.findIndex(([what]) => what == "look" && looks++ == w.look);
		const way = (until < 0 ? steps : steps.slice(0, until)).filter(([what]) => what != "look").map((step) => step.join(" "));
		differences.push(`~   ${name}, when ${changes[j][2]}\n${[way.join(", "), ...w.what].map((line) => `~     ${line}\n`).join("")}`);
	}
}
if (differences.length) console.log(`\n~ The steps up to the first look that is different, and what is different there\n${differences.join("").trimEnd()}`);
console.log(`\n~ ${name}`);
process.exit();
