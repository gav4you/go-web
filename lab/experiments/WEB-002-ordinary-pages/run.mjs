// Uses each page as a visitor does, first the one made by hand, then the one made with Go Web. It ends
// with 3 when the browser isn't here.
//
//	node run.mjs PAGES.json FOLDER chrome|firefox|safari [PROGRAM] [PART OF A NAME] [SCRIPT]
//
// With a script, such as an old library, every page loads it first, and the results also say whether the page
// tells its visitor when something doesn't work.
import { createServer } from "node:http";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { readFile } from "node:fs/promises";
import { join, normalize } from "node:path";
import { pathToFileURL } from "node:url";
import { chrome, Missing, NotHere, sleep } from "./chrome.mjs";
import { share } from "./share.mjs";
import { webdriver } from "./webdriver.mjs";
import { apps } from "./apps.mjs";
import { scenarios } from "./scenarios.mjs";

const [, , pagesFile, work, kind, path, only, script] = process.argv;
const folder = join(work, String(process.pid)); // each copy of this program has its own
const { pages, releases } = JSON.parse(readFileSync(pagesFile, "utf8"));

// The guide asks every page for two messages, and for this style, which shows the first after 4 seconds.
const style = `<style>
#goweb-waiting { height: 0; margin: 0; overflow: hidden; visibility: hidden; animation: waiting 0s 4s forwards }
@keyframes waiting { to { height: auto; visibility: visible } }
</style>`;
const messages = `<p id="goweb-waiting">A part of this page is missing.</p>
<p id="goweb-stopped" hidden>This page stopped.</p>`;

// Both versions have the same HTML.
const html = (s, head, end) => `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>${s.name}</title>${script ? '\n<script src="/beside.js"></script>' : ""}
${head}
</head>
<body>
${s.html}
${end}
</body>
</html>
`;
const everything = [...scenarios, ...apps];
everything.forEach((s, i) => {
	// A page can have several parts with code and data of their own.
	const data = [s.data || '"none"'].flat();
	const put = (kind, name, text) => {
		mkdirSync(join(folder, kind, String(i)), { recursive: true });
		writeFileSync(join(folder, kind, String(i), name), text);
	};
	if (s.plain) put("js", "index.html", html(s, "", `<p id="goweb-stopped" hidden>This page stopped.</p>\n<script type="application/json" id="goweb-data">${data[0]}</script>\n<script>${s.plain}</script>`));
	const parts = [s.page].flat().map((name) => pages[name] || { refused: "_pages has no page " + name });
	s.refused = parts.find((p) => p.refused)?.refused;
	if (s.refused) return;
	const ends = parts.map((p, i) => p.End.replace('"DATA"', () => data[i]));
	put("go", "index.html", html(s, [...parts.map((p) => p.Head), style].join("\n"), [messages, ...ends].join("\n")));
	for (const p of parts) for (const [name, code] of Object.entries(p.Files || {})) put("go", name, code);
});

const left = []; // what pages sent when somebody left them
let release = 0; // the one that the server has now
const types = { html: "text/html; charset=utf-8", js: "text/javascript; charset=utf-8" };
const server = createServer(async (request, response) => {
	const url = new URL(request.url, "http://localhost");
	let body = "";
	for await (const part of request.setEncoding("utf8")) body += part;
	const answer = (status, text, type = "text/plain; charset=utf-8") => response.writeHead(status, { "Content-Type": type, "Cache-Control": "no-cache" }).end(text);
	const [, first, ...rest] = url.pathname.split("/");
	switch (first) {
		case "empty": return answer(200, "<!doctype html><title>Empty</title>", types.html);
		case "beside.js": return answer(200, readFileSync(script), types.js);
		case "deploy": return (release = 1), answer(200, "done");
		case "static": return releases[release][url.pathname] ? answer(200, releases[release][url.pathname], types.js) : answer(404, "not in this release");
		case "length": return answer(200, String(body.length));
		case "slowly": return await sleep(500), answer(200, "");
		case "comments": return request.method != "POST" ? answer(405, "only POST") : request.headers.authorization != "Token abc" ? answer(401, "who are you?") : answer(201, "created");
		case "cookie": return answer(200, request.headers.cookie || "");
		case "search": return await sleep(600 / url.searchParams.get("q").length), answer(200, "results for " + url.searchParams.get("q")); // the first is the slowest
		case "left": return left.push(body), answer(200, "");
		case "public": return response.setHeader("Access-Control-Allow-Origin", "*"), answer(200, "for everybody");
		case "row": return answer(200, "<li><b>Milk</b> 2.50</li>", types.html);
		case "order": return response.writeHead(303, { Location: "/empty/42" }).end();
		case "signup": return request.method == "POST" ? answer(200, "<!doctype html><title>Welcome</title>", types.html) : answer(405, "only POST");
		case "upload": return answer(200, /filename="hello\.txt"[^]*\r\n\r\nhello\r\n/.test(body) ? "the photo is there" : "no photo");
		case "live": return response.writeHead(200, { "Content-Type": "text/event-stream", "Cache-Control": "no-store" }), setTimeout(() => response.write("data: news\n\n"), 300);
		case "prepare": {
			const next = JSON.stringify(url.search.slice(1));
			return answer(200, `<!doctype html><title>Prepare</title><script type="speculationrules">{"prerender":[{"urls":[${next}],"eagerness":"immediate"}]}</script><script>setTimeout(() => fetch("/left", { method: "POST", body: "opening" }).then(() => { location.href = ${next}; }), 2000)</script>`, types.html);
		}
		case "frame": return answer(200, `<!doctype html><title>Frame</title><iframe sandbox="allow-scripts" src="/${rest.join("/")}" width="600" height="300"></iframe>`, types.html);
	}
	const code = url.pathname.endsWith(".js");
	if (first == "slow" && code) await sleep(1000);
	if (first == "missing" && code) return answer(404, "missing");
	const file = first == "slow" || first == "missing" ? rest.join("/") : url.pathname;
	try {
		const name = normalize(file.endsWith("/") ? file + "index.html" : file);
		const type = name.split(".").at(-1);
		// The same server is another website under its other name.
		answer(200, type == "html" ? (await readFile(join(folder, name), "utf8")).replaceAll("ELSEWHERE", site.slice(0, -1).replace("127.0.0.1", "localhost")) : await readFile(join(folder, name)), types[type]);
	} catch {
		answer(404, "missing");
	}
});
let site;

// A page that comes back from the browser's memory never lost its fields, so two scenarios need a
// browser without that. Safari can't do without it, and only one can run at a time.
const browsers = new Map();
const browserFor = async ({ memory = true }) => {
	memory ||= kind == "safari";
	if (!browsers.has(memory)) browsers.set(memory, await (kind == "chrome" ? chrome(path, { memory, apart: !!script }) : webdriver(kind, path, { memory })));
	return browsers.get(memory);
};

const use = async (s, i, by, is) => {
	let t;
	try {
		const browser = await browserFor(s);
		const at = `${by}/${i}/`;
		const address = (s.from == "disk" ? pathToFileURL(join(folder, by, String(i), "index.html")).href : site + (s.from ? s.from + "/" : "") + at) + (s.address || "");
		t = await browser.tab();
		release = 0;
		if (s.from == "slow") {
			await t.start(address);
			await t.until("!!document.getElementById('out')");
		} else await t.go(address);
		if (is) return await s.check(t, is, { address });
		const got = String(await s.check(t, { browser, site, left, address, file: join(folder, "hello.txt") })).trim();
		if (!script || by == "js" || got == s.want) return got;
		const says = await t.run(`["goweb-waiting", "goweb-stopped"].some((id) => { const e = document.getElementById(id); return e?.offsetHeight && getComputedStyle(e).visibility == "visible"; })`);
		return `${got || "nothing is shown"} (${says ? "the page says that something is wrong" : "NOBODY says that something is wrong"})`;
	} catch (e) {
		if (e instanceof Missing) throw e;
		if (e instanceof NotHere) return "not tested, because " + e.message;
		return "the test stops: " + e.message.split("\n")[0];
	} finally {
		await t?.close();
	}
};

writeFileSync(join(folder, "hello.txt"), "hello");
const start = async () => {
	await new Promise((yes) => server.listen(0, "127.0.0.1", yes));
	site = `http://127.0.0.1:${server.address().port}/`;
	const { name } = await browserFor({});
	const answer = async ({ i }) => {
		const s = everything[i];
		if (i >= scenarios.length) {
			let right = 0;
			const wrong = [];
			const stopped = await use(s, i, "go", (what, got, want) => (got === want ? right++ : wrong.push(`${what}: ${JSON.stringify(got)} instead of ${JSON.stringify(want)}`)));
			if (stopped) wrong.push(stopped);
			return { right, wrong };
		}
		const plain = await use(s, i, "js");
		return { plain, got: plain != s.want || s.refused ? "" : await use(s, i, "go") };
	};
	const close = async () => { for (const b of browsers.values()) await b.close(); };
	return { name, answer, close };
};

const list = everything.flatMap(({ name }, i) => (!only || name.includes(only) ? [{ i, name }] : []));
// Safari's driver has only one session at a time.
const { name, answers } = await share(list, kind == "safari" ? 1 : 4, start).catch((e) => {
	if (!(e instanceof Missing)) throw e;
	console.log(e.message);
	process.exit(3);
});
let area, broken = 0;
const count = { works: 0, fails: 0, refused: 0 };
for (const [k, { i }] of list.entries()) {
	if (i >= scenarios.length) break;
	const s = scenarios[i], { plain, got } = answers[k];
	if (s.area != area) console.log(`\n${(area = s.area)}`);
	const show = (mark, text = "") => console.log(`  ${mark.padEnd(8)} ${s.name}${text}`);
	if (plain != s.want) {
		const known = plain.startsWith("not tested");
		if (!known) broken++;
		show(known ? "-" : "?", `\n             ${known ? plain : `made by hand: ${plain}, instead of ${s.want}`}`);
		continue;
	}
	const { refused } = s;
	const result = refused ? "refused" : got == s.want ? "works" : "fails";
	count[result]++;
	show(result, result == "works" ? "" : `\n             ${refused ? refused.split("\n")[0].replace(/^.*?\.go:\d+:\d+: /, "") : got || "nothing is shown"}`);
}
console.log(`\n${count.works} work, ${count.fails} fail, ${count.refused} are refused when they are built. All of them work when they are made by hand.`);

console.log("\nWell-known test apps, made with Go Web");
for (const [k, { i }] of list.entries()) {
	if (i < scenarios.length) continue;
	const { right, wrong } = answers[k];
	console.log(`  ${everything[i].name}: ${right} of ${right + wrong.length} right${wrong.map((w) => "\n             " + w).join("")}`);
}
console.log(`\n~ ${name}`);
if (broken && !script) console.log(`${broken} scenarios don't work when they are made by hand, so their tests are wrong.`), (process.exitCode = 1);
