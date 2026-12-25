// Lets a browser and page code send the same random forms, and compares what arrives. It ends with 3 when the
// browser isn't here.
//
//	node run.mjs SITE.json chrome|firefox|safari SEED [PROGRAM]
import { createServer } from "node:http";
import { readFileSync } from "node:fs";
import { chrome, Missing } from "../WEB-002-ordinary-pages/chrome.mjs";
import { webdriver } from "../WEB-002-ordinary-pages/webdriver.mjs";

const [, , siteFile, kind, seed, path] = process.argv;
const site = JSON.parse(readFileSync(siteFile, "utf8"));
const script = readFileSync("forms.js", "utf8");

// What arrived: the fields by name, and the values of each name in their order.
let got;
const fields = (text) => {
	const all = {};
	for (const [name, value] of new URLSearchParams(text)) (all["=" + name] ||= []).push(value);
	return JSON.stringify(Object.keys(all).sort().map((name) => [name.slice(1), ...all[name]]));
};
const server = createServer(async (request, response) => {
	const { pathname } = new URL(request.url, "http://localhost");
	const send = (type, text) => response.writeHead(200, { "Content-Type": type + "; charset=utf-8", "Cache-Control": "no-store" }).end(text);
	if (request.method == "POST") {
		let text = "";
		for await (const part of request.setEncoding("utf8")) text += part;
		got.set(pathname, fields(text));
		return send("text/html", `<!doctype html><title>${pathname.split("/")[2]}</title>`);
	}
	if (pathname.endsWith(".js")) return send("text/javascript", site[pathname]);
	if (site[pathname]) return send("text/html", `${site[pathname]}<script>${script}</script>`);
	response.writeHead(404).end();
});
await new Promise((yes) => server.listen(0, "127.0.0.1", yes));
const address = `http://127.0.0.1:${server.address().port}/`;

let browser;
try {
	browser = await (kind == "chrome" ? chrome(path) : webdriver(kind, path));
} catch (e) {
	if (!(e instanceof Missing)) throw e;
	console.log(e.message);
	process.exit(3);
}

// compare sends forms on a page, and returns those that arrived in two ways.
const compare = async (page, count) => {
	got = new Map();
	const t = await browser.tab();
	await t.go(address + page);
	await t.until("document.getElementById('sent').textContent == '0'", 20000);
	await t.run(`void tryForms(${count}, ${seed}).then((forms) => { window.forms = forms; })`);
	if (!(await t.until("!!window.forms", 300000))) throw Error("the page doesn't get to its end");
	const forms = JSON.parse(await t.run("JSON.stringify(forms)"));
	const stopped = await t.run("!document.getElementById('goweb-stopped').hidden");
	await t.close();
	if (stopped) throw Error("the page stopped after " + forms.at(-1));
	const all = forms.map((html, i) => ({ html, browser: got.get(`/plain/${i + 1}`), page: got.get(`/page/${i + 1}`) }));
	return { sent: all.length, different: all.filter((f) => f.browser != f.page) };
};

const { sent, different } = await compare("careful", 400);
console.log(`${sent - different.length} of ${sent} random forms reach page code as the browser sends them.`);
for (const f of different.slice(0, 5)) console.log(`\n  ${f.html}\n    browser: ${f.browser}\n    page:    ${f.page}`);
const found = await compare("careless", 40);
console.log(`Page code that forgets a value: ${found.different.length} of ${found.sent} forms are different.`);
console.log(`~ ${browser.name}, seed ${seed}`);
await browser.close();
process.exit(sent == 400 && !different.length && found.different.length > 30 ? 0 : 1);
