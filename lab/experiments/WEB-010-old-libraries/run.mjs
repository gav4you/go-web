// Opens the pages of a small site next to other scripts, and prints as JSON what became of each. With "true", it
// also asks which of the browser's own functions these pages call, and what happens when another script has
// replaced one of them. It needs Chrome, and ends with 3 when that isn't here.
//
//	node run.mjs SITE FOLDER PROGRAM true|false SCRIPT...
//
// SITE is the program that serves the pages, FOLDER has the scripts, and PROGRAM is the browser, or "".
import { spawn } from "node:child_process";
import { copyFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { chrome, Missing, sleep } from "../WEB-002-ordinary-pages/chrome.mjs";
import { share } from "../WEB-002-ordinary-pages/share.mjs";

const [, , site, folder, path, each, ...scripts] = process.argv;

const server = spawn(site, [folder], { stdio: ["ignore", "pipe", "inherit"] });
process.on("exit", () => server.kill());
const { Address, Programs } = JSON.parse(await new Promise((yes) => {
	let out = "";
	server.stdout.on("data", (text) => (out += text).includes("\n") && yes(out));
}));

const says = `["goweb-waiting", "goweb-stopped"].some((id) => document.getElementById(id)?.offsetHeight > 0)`;
const filled = "3 Ada|Ada, large, yes, first|Line 1|Done.||name|Ada, large, yes, first|";

// use opens a page as a visitor does, and gives what it shows, whether it says that something is wrong, and which
// functions it calls if uses.js is there.
const use = async (browser, script, page) => {
	const t = await browser.tab();
	try {
		const address = Address + (page == "form" ? `form/${script}` : `page/${script}/${page}`);
		await t.go(address);
		const uses = () => t.run("document.documentElement.dataset.uses");
		if (page != "form") return { text: await t.text("out"), says: await t.run(says), uses: await uses() };
		await t.click("name");
		await t.type("Ada");
		await t.press("Enter");
		await t.until(`!document.getElementById("done").hidden && !document.getElementById("send").disabled`, 1000);
		const text = await t.run(`((e) => [e("typed").textContent, e("list").textContent, e("list").firstChild?.title, e("done").hidden ? "" : e("done").textContent, e("name").value, document.activeElement.id].join("|"))((id) => document.getElementById(id))`);
		const said = await t.run(says), first = await uses();
		await t.go(address);
		const answer = { text: `${text}|${await t.text("saved")}|${await t.text("status")}`, says: said || (await t.run(says)), uses: `${first};${await uses()}` };
		await t.run("localStorage.clear()");
		return answer;
	} finally {
		await t.close();
	}
};

// Without one of its functions, page code can go round in circles.
const patience = 3000;
const wanted = (page) => (page == "form" ? filled : Programs[page].Result);
const start = async () => {
	let browser = await chrome(path, { apart: true });
	// answer opens these pages, until one of them is wrong without a word.
	const answer = async ([script, pages]) => {
		const answers = [];
		for (const page of pages) {
			let a = await Promise.race([use(browser, script, page), sleep(patience).then(() => null)]);
			if (!a) {
				browser.close();
				browser = await chrome(path, { apart: true });
				a = { text: "nothing, because it goes round in circles" };
			}
			a.result = a.text === wanted(page) ? "right" : a.says ? "told" : "wrong";
			answers.push(a);
			if (a.result == "wrong" && pages.length > 1) break;
		}
		return answers;
	};
	return { name: browser.name, answer, close: () => browser.close() };
};
const ask = (list) =>
	share(list, 4, start).catch((e) => {
		if (!(e instanceof Missing)) throw e;
		console.log(e.message);
		process.exit(3);
	});

copyFileSync("uses.js", join(folder, "uses.js"));
const pages = [...Programs.keys(), "form"];
const title = (page) => (page == "form" ? "a form" : Programs[page].Name);
const list = [...scripts, ...(each == "true" ? ["uses.js"] : [])].flatMap((script) => pages.map((page) => [script, [page]]));
const { name, answers } = await ask(list);
const uses = new Map(); // the pages that call a function
const results = [];
for (const [i, [script, [page]]] of list.entries()) {
	const [{ text, result, uses: called }] = answers[i];
	if (script != "uses.js") {
		results.push({ Script: script, Page: title(page), Result: result, Text: text });
		continue;
	}
	if (result != "right") throw Error(`${title(page)} isn't right next to uses.js: ${text}`);
	for (const f of new Set(called.split(";"))) if (f && f != "undefined") uses.set(f, [...(uses.get(f) || []), page]);
}

// Each of these functions is replaced by one that does nothing.
const functions = [...uses.keys()].sort();
functions.forEach((f, i) => {
	const place = f.replace("new ", "").split("."), key = place.pop();
	writeFileSync(join(folder, `gone${i}.js`), `Object.defineProperty(${["window", ...place].join(".")}, ${JSON.stringify(key)}, { value: function () {}, writable: true, configurable: true });\n`);
});
const { answers: without } = await ask(functions.map((f, i) => [`gone${i}.js`, uses.get(f)]));
const worst = ["wrong", "told", "right"];
const needs = functions.map((f, i) => ({ Name: f, Result: worst.find((r) => without[i].some((a) => a.result == r)) }));
console.log(JSON.stringify({ Browser: name, Pages: results, Needs: needs }));
process.exit();
