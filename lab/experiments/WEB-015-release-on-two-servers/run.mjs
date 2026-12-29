// Lets visitors open a page while its new version is on one of two servers, and says what they see. It ends with
// 3 when the browser isn't here.
//
//	node run.mjs SITES.json chrome|firefox [PROGRAM]
//
// It prints JSON with an answer for each visitor.
import { readFileSync } from "node:fs";
import { createServer } from "node:http";
import { chrome, Missing, sleep } from "../WEB-002-ordinary-pages/chrome.mjs";
import { share } from "../WEB-002-ordinary-pages/share.mjs";
import { webdriver } from "../WEB-002-ordinary-pages/webdriver.mjs";

const [, , sitesFile, kind, path] = process.argv;
const { old, fresh, visitors } = JSON.parse(readFileSync(sitesFile, "utf8"));

// The same page by hand. Its files have the version in their names, too, and the new server also has the old ones.
const byHand = (site, version, versions) => {
	site["/hand"] = `<!doctype html><html lang="en"><meta charset="utf-8"><title>Shop</title><link rel="stylesheet" href="/style.css">
<button id="count">One more</button> <span id="number"></span><button id="send">Order</button><p id="status"></p>
<script type="module" src="/hand/page-${version}.js"></script>`;
	for (const v of versions) {
		site[`/hand/page-${v}.js`] = `let n = 0;
document.getElementById("count").onclick = () => (document.getElementById("number").textContent = ++n);
document.getElementById("send").onclick = () => import("/hand/send-${v}.js").then((m) => m.send());`;
		site[`/hand/send-${v}.js`] = `export const send = () => (document.getElementById("status").textContent = "Done");`;
	}
};
byHand(old, 1, [1]);
byHand(fresh, 2, [1, 2]);

// chance gives a number from 0 to 1 that depends on nothing but its arguments, so that every run asks the same.
const chance = (...parts) => {
	let h = 2166136261;
	for (const c of parts.join("/")) h = Math.imul(h ^ c.charCodeAt(0), 16777619);
	for (const s of [15, 13, 16]) h = Math.imul(h ^ (h >>> s), 2246822519);
	return (h >>> 0) / 4294967296;
};

let visitor; // who is there now, and how often they asked for each file
const kinds = { js: "text/javascript", css: "text/css", json: "application/json" };
const server = createServer((request, response) => {
	const { pathname } = new URL(request.url, "http://localhost");
	const n = (visitor.asked[pathname] = (visitor.asked[pathname] || 0) + 1);
	const site = chance(visitor.number, visitor.part, pathname.replace(/[0-9a-f]{16}/, ""), n) < visitor.part ? fresh : old;
	const body = site[pathname];
	if (body == undefined) return response.writeHead(404, { "Cache-Control": "no-store" }).end("404 page not found");
	response.writeHead(200, { "Content-Type": `${kinds[pathname.split(".")[1]] || "text/html"}; charset=utf-8`, "Cache-Control": "no-store" }).end(body);
});

// seen is what somebody sees: the message that a part is missing, or what the page's code says.
const seen = `(() => {
	for (const id of ["goweb-waiting", "goweb-stopped"]) {
		const e = document.getElementById(id);
		if (e && e.offsetHeight > 9 && getComputedStyle(e).visibility == "visible") return "Sorry";
	}
	return document.getElementById("status")?.textContent || "";
})()`;

// look waits for the page to work or to say that something is wrong.
const look = async (t, works, seconds) => {
	for (const end = Date.now() + seconds * 1000; Date.now() < end; await sleep(30)) {
		const text = String(await t.run(seen).catch(() => ""));
		if (text.startsWith("Sorry")) return "told";
		if (await works(text)) return "works";
	}
	return "SILENT";
};

const visit = async ({ number, part, page }) => {
	visitor = { number, part, asked: {} };
	const hand = page == "/hand";
	const t = await browser.tab();
	const open = async () => {
		await t.start(address + page.slice(1));
		await t.until("location.href != 'about:blank' && document.readyState == 'complete'", 10000);
	};
	const opens = async () => {
		await t.run("document.getElementById('count')?.click()").catch(() => {});
		return Number(await t.run("document.getElementById('number')?.textContent").catch(() => "")) > 0;
	};
	const press = () => t.run("document.getElementById('send').click()");
	const answer = { part, page };
	await open();
	answer.opened = await look(t, opens, hand ? 2 : 25);
	// Whoever reads that a part is missing loads the page again.
	for (answer.loads = 1; answer.loads < 30 && !(await opens()); answer.loads++) await open(), await look(t, opens, hand ? 2 : 25);
	await press();
	answer.sent = await look(t, async (text) => text.startsWith("Done"), hand ? 1 : 25);
	for (answer.presses = 1; answer.presses < 30 && !String(await t.run(seen)).startsWith("Done"); answer.presses++) await press(), await look(t, async (text) => text.startsWith("Done"), 1);
	await t.close();
	return answer;
};

let address, browser;
const start = async () => {
	await new Promise((yes) => server.listen(0, "127.0.0.1", yes));
	address = `http://127.0.0.1:${server.address().port}/`;
	browser = await (kind == "chrome" ? chrome(path) : webdriver(kind, path));
	return { name: browser.name, answer: visit, close: () => browser.close() };
};

const list = [];
for (const part of [0, 0.25, 0.5, 0.75, 1]) for (const page of ["/", "/hand"]) for (let number = 1; number <= (part % 1 ? visitors : 5); number++) list.push({ number, part, page });
const { name, answers } = await share(list, 8, start).catch((e) => {
	if (!(e instanceof Missing)) throw e;
	console.log(e.message);
	process.exit(3);
});
// Without the callback, the end of a long text can get lost.
process.stdout.write(JSON.stringify({ name, answers }), () => process.exit(0));
