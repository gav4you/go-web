// Opens the page while something goes wrong, and looks whether it works, or tells its visitor. It ends with
// 3 when the browser isn't here.
//
//	node run.mjs SITE.json chrome|firefox|safari [PROGRAM] [PART OF A NAME]
import { readFileSync } from "node:fs";
import { createServer } from "node:http";
import { SourceMap } from "node:module";
import { chrome, Missing, sleep } from "../WEB-002-ordinary-pages/chrome.mjs";
import { share } from "../WEB-002-ordinary-pages/share.mjs";
import { webdriver } from "../WEB-002-ordinary-pages/webdriver.mjs";

const [, , siteFile, kind, path, only] = process.argv;
const site = JSON.parse(readFileSync(siteFile, "utf8"));
const signIn = "<!doctype html><title>Sign in</title><p>Welcome to our Wi-Fi. Please sign in.</p>";

// What can happen to a file on its way.
const accidents = {
	"loses the connection once": { lose: true, once: true, used: true },
	"loses a new connection once": { lose: true, once: true, fresh: true },
	"loses the connection": { lose: true },
	"gets no answer": { silent: true },
	"needs 7 seconds": { wait: 7000 },
	"stops in the middle": { half: true },
	"breaks off in the middle": { half: true, lose: true },
	"is gone (404)": { status: 404, body: "Not found" },
	"gets an error once (500)": { status: 500, body: "Something went wrong", once: true },
	"gets an error (500)": { status: 500, body: "Something went wrong" },
	"arrives empty": { body: "" },
	"arrives with a change": { change: true },
	"says that it is ordinary text": { type: "text/plain" },
	"is a page to sign in, as in a hotel": { body: signIn, type: "text/html" },
	"leads to such a page on another website": { status: 302, elsewhere: true },
};

const more = "Other conditions", maker = "What its maker hears", control = "The page without its messages";
let place, accident; // what happens now, and to which file
let drawn; // whether the browser has drawn something of the page since then
let policy, elsewhere;
let heard = []; // what the page told the server about mistakes
let loads = 0; // each page gets new addresses for its files, so that none comes from the browser's cache
const kinds = { js: "text/javascript", css: "text/css", json: "application/json" };
const server = createServer(async (request, response) => {
	const pathname = new URL(request.url, "http://localhost").pathname.replace(/^\/\d+\//, "/");
	if (accident?.fresh) response.shouldKeepAlive = false;
	if (pathname == "/frame") return response.writeHead(200, { "Content-Type": "text/html" }).end(`<!doctype html><title>Frame</title><iframe sandbox="allow-scripts" src="/" width="600" height="400"></iframe>`);
	if (pathname == "/mistakes") {
		const parts = [];
		for await (const part of request) parts.push(part);
		heard.push(String(Buffer.concat(parts)));
		return response.writeHead(204).end();
	}
	let body = site[pathname];
	if (body == undefined) return response.writeHead(404).end();
	const isPage = ["/", "/nonce", "/report"].includes(pathname);
	// Rules can name the digest of what stands in the page, so nothing may change in it then.
	if (isPage && !policy?.includes(site.policy)) body = body.replaceAll("/static/", `/${++loads}/static/`);
	const a = place?.test(pathname) ? accident : {};
	if (a.once) place = undefined;
	if (a.silent) return;
	if (a.wait) await sleep(a.wait);
	if (a.lose && !a.half) return request.socket.destroy();
	if (a.change) body += " ";
	const headers = { "Content-Type": `${a.type || kinds[pathname.split(".")[1]] || "text/html"}; charset=utf-8`, "Cache-Control": "no-store", "X-Content-Type-Options": "nosniff" };
	if (a.elsewhere) headers.Location = elsewhere;
	if (policy && isPage) headers["Content-Security-Policy"] = policy;
	const bytes = Buffer.from(a.body ?? body);
	response.writeHead(a.status || 200, { ...headers, "Content-Length": bytes.length });
	if (!a.half) return response.end(bytes);
	// The page ends before its form.
	response.write(bytes.subarray(0, isPage ? bytes.indexOf("<form") : bytes.length >> 1));
	if (!a.lose) return;
	// The visitor sees the first half before the connection breaks. Otherwise the browser would show its own
	// page about that. Safari doesn't say what it has drawn.
	for (const end = Date.now() + 5000; !drawn && Date.now() < end; ) await sleep(50);
	await sleep(200);
	request.socket.destroy();
});
const other = createServer((request, response) => response.writeHead(200, { "Content-Type": "text/html" }).end(signIn));
const listen = (server) => new Promise((yes) => server.listen(0, "127.0.0.1", () => yes(`http://127.0.0.1:${server.address().port}/`)));
let address, browser;
const start = async () => {
	address = await listen(server);
	elsewhere = await listen(other);
	browser = await (kind == "chrome" ? chrome(path) : webdriver(kind, path));
	return { name: browser.name, answer: ([name, what]) => ask[name]?.(what) ?? happens(places[name], accidents[what]), close: () => browser.close() };
};

// open starts the page, and ready waits until it is complete.
const open = async (at = "") => {
	const t = await browser.tab();
	await t.start(address + at);
	return t;
};
const ready = async (at) => {
	const t = await open(at);
	await t.until("location.href != 'about:blank' && document.readyState == 'complete'", 20000);
	return t;
};

// seen is what a visitor sees: one of the two messages, or what the page's code says. Before the browser has
// drawn the page, nobody sees anything. It waits for the style sheet with that, which hides the messages.
// Safari doesn't tell a page in a frame with sandbox whether it has drawn it.
const seen = `(() => {
	if (!performance.getEntriesByType("paint").length && !(origin == "null" && document.querySelector("link")?.sheet)) return "";
	for (const id of ["goweb-waiting", "goweb-stopped"]) {
		const e = document.getElementById(id);
		if (e && e.offsetHeight > 9 && getComputedStyle(e).visibility == "visible") return "Sorry";
	}
	return document.getElementById("status")?.textContent || "";
})()`;

// look waits until the page works or, if told, says that something is wrong.
const look = async (t, works, seconds, told = true) => {
	const start = Date.now();
	for (let gone = 0; gone < seconds; await sleep(50)) {
		gone = (Date.now() - start) / 1000;
		if (accident?.half) drawn ||= (await t.run("performance.getEntriesByType('paint').length").catch(() => 0)) > 0;
		const text = String(await t.run(seen).catch(() => ""));
		// A visitor should know after five seconds. The sixth is for slow computers.
		if (told && text.startsWith("Sorry")) return gone < 6 ? "it says so" : `it says so after ${Math.round(gone)} seconds`;
		if (await works(t, text)) return "it works";
	}
};

// hears is what look finds out, or SILENT. As long as the browser hasn't drawn anything of a page, its visitor
// still sees the page before, and that the browser is loading. No page can say anything then.
const hears = async (t, works, seconds) =>
	(await look(t, works, seconds)) || ((await t.run("performance.getEntriesByType('paint').length")) ? "SILENT" : "the browser shows nothing of it");

// Each place has a file, and a way to use it. use needs it for the first time, and again after that.
const counts = async (t) => {
	await t.run("document.getElementById('count')?.click()").catch(() => {});
	return Number(await t.run("document.getElementById('number')?.textContent").catch(() => "")) > 0;
};
const done = async (t, text) => text.startsWith("Done");
const presses = (id) => {
	const press = `document.getElementById("${id}").click()`;
	return {
		// Browsers ask again by themselves when they lose a connection that they have used before. So there has to be one.
		use: async (at) => { const t = await ready(at); await t.run(accident?.used ? `void fetch("/nothing").then((r) => r.text()).then(() => ${press})` : press); return t; },
		again: (t) => t.run(press),
		works: done,
	};
};
const places = {
	"The page itself": { file: /^\/$/, use: open, again: (t) => t.start(address), works: counts },
	"The code that opens the page": { file: /^\/static\/order-[0-9a-f]+\.js$/, use: open, again: (t) => t.start(address), works: counts },
	"Code that comes later": { file: /^\/static\/order-send-/, ...presses("send") },
	"Data": { file: /^\/price\.json$/, ...presses("ask") },
};

// happens gives what the visitor sees after an accident, and whether the page recovers from it.
const happens = async ({ file, use, again, works }, a) => {
	[place, accident, drawn] = [file, a, false];
	const t = await use();
	const said = await hears(t, works, 25);
	let recovers = said == "it works" || (a.wait && (await look(t, works, 10, false)));
	place = undefined;
	// The visitor tries it again every two seconds, now that nothing is wrong any more.
	for (const end = Date.now() + 30000; !recovers && Date.now() < end; ) await again(t), (recovers = await look(t, works, 2, false));
	await t.close();
	accident = undefined;
	return { said, recovers: !!recovers };
};

// Where a page can be opened, and what a server can forbid.
const under = (rules, { file, use, works }, what, at) => async () => {
	policy = rules;
	if (what) [place, accident] = [file, accidents[what]];
	const t = await use(at);
	return [t, await look(t, works, 25)];
};
const [opening, later] = [places["The code that opens the page"], places["Code that comes later"]];
const self = "default-src 'self'";
const guide = `${self}; script-src 'self' ${site.policy}`;
const types = `${guide}; require-trusted-types-for 'script'`;
const nonce = `${self}; script-src 'nonce-n'`; // the page at /nonce has it, too
const conditions = {
	"in a frame with sandbox": async () => { const t = await ready("frame"); return [t, await t.inFrame((f) => look(f, counts, 25))]; },
	"rules that allow the website's own files": under(self, opening),
	"the rules that the guide names": under(guide, opening),
	"the same, for code that comes later": under(guide, later),
	"the same with Trusted Types": under(types, opening),
	"and with those, code that comes later": under(types, later),
	"and with those, an error that comes once": under(types, opening, "gets an error once (500)"),
	"rules that only trust a nonce": under(`script-src 'nonce-n' ${site.policy}`, opening),
	"the same, and the page has the nonce": under(nonce, opening, "", "nonce"),
	"the same with strict-dynamic": under(`${nonce} 'strict-dynamic'`, opening, "", "nonce"),
	"with a nonce, code that comes later": under(nonce, later, "", "nonce"),
	"with a nonce, an error that comes once": under(nonce, opening, "gets an error once (500)", "nonce"),
	"rules that forbid all code": under(`${self}; script-src 'none'`, { use: open, works: async () => false }),
};

// tells does something wrong, and says what the server heard of it. The first call in the message that comes from
// Go has to lead to the line with the mistake in the file.
const tells = (use, works, file) => async () => {
	heard = [];
	const t = await use("report");
	await look(t, works, 25);
	for (const end = Date.now() + 3000; !heard.length && Date.now() < end; ) await sleep(50);
	if (!heard.length) return [t, "nothing"];
	if (!file) return [t, "the server hears of it"];
	const lines = readFileSync(`_site/order/${file}`, "utf8").split("\n");
	for (const [, name, row, column] of heard[0].matchAll(/([^/\s(@]+-[0-9a-f]{16}\.js)\S*?:(\d+):(\d+)/g)) {
		const { originalSource, originalLine } = new SourceMap(JSON.parse(site[`/static/${name}.map`])).findEntry(row - 1, column - 1);
		if (!originalSource) continue; // a function of the translator's own
		return [t, originalSource.endsWith("/" + file) && lines[originalLine].includes("a mistake, on purpose") ? "the server hears of it, and the line in Go" : `the server hears of it, but with the line ${originalSource}:${originalLine + 1}`];
	}
	return [t, "the server hears of it, but without a line in Go"];
};
const press = (id) => async (at) => { const t = await ready(at); await t.until("!document.getElementById('goweb-waiting')"); await t.run(`document.getElementById("${id}").click()`); return t; };
const reports = {
	"a mistake in the page's code": tells(press("wrong"), async () => false, "order.go"),
	"a mistake in code that comes later": tells(async (at) => { const t = await ready(at); await t.run(`document.getElementById("name").value = "Wrong"`); await t.run(`document.getElementById("send").click()`); return t; }, async () => false, "send/send.go"),
	"the code is gone (404)": async () => { [place, accident] = [opening.file, accidents["is gone (404)"]]; return tells(open, async () => heard.length > 0)(); },
};
const ask = {
	[maker]: async (what) => {
		const [t, said] = await reports[what]();
		place = undefined;
		await t.close();
		return { said, recovers: true };
	},
	[more]: async (what) => {
		const [t, said = "SILENT"] = await conditions[what]();
		policy = place = undefined;
		await t.close();
		return { said, recovers: true };
	},
	// Without its two messages, a page can't tell anything. This has to find that.
	[control]: async () => {
		const page = site["/"];
		site["/"] = page.replace(/<p id="goweb-(waiting|stopped)".*\n/g, "");
		[place, accident] = [places["The code that opens the page"].file, accidents["is gone (404)"]];
		const t = await open();
		const said = await hears(t, counts, 10);
		site["/"] = page;
		place = undefined;
		await t.close();
		return { said };
	},
};

const list = [];
for (const [name, { file }] of Object.entries(places)) {
	// Half a page is still a page. With the other accidents, the browser shows its own page or somebody else's.
	for (const [what, a] of Object.entries(accidents)) if (!file.test("/") || a.half) list.push([name, what]);
}
list.push(...Object.keys(conditions).map((what) => [more, what]), ...Object.keys(reports).map((what) => [maker, what]), [control, "when its code is gone"]);
const some = list.filter((item) => !only || item.join(" ").includes(only));

// Safari's driver has only one session at a time.
const { name, answers } = await share(some, kind == "safari" ? 1 : 8, start).catch((e) => {
	if (!(e instanceof Missing)) throw e;
	console.log(e.message);
	process.exit(3);
});
let silent = 0, lost = 0, before;
for (const [i, [name, what]] of some.entries()) {
	const { said, recovers } = answers[i];
	if (name == control) {
		console.log(`\n${silent} accidents leave the visitor without a word. After ${lost} of them, trying it again doesn't help.`);
		console.log(`${name}, ${what}: ${said}`);
		continue;
	}
	if (name != before) console.log(`\n${(before = name)}`);
	if (said == "SILENT") silent++;
	if (!recovers) lost++;
	console.log(`  ${what.padEnd(41)}${said}${recovers ? "" : ", and doesn't work when somebody tries it again"}`);
}
console.log(`\n~ ${name}`);
process.exit();
