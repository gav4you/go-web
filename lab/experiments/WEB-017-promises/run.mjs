// Tries each promise as a visitor would, and says whether it is kept. It ends with 3 when the browser isn't here.
//
//	node run.mjs                                              list the mistakes that have to make a difference
//	node run.mjs SITES.json chrome|firefox|safari [PROGRAM] [PART OF A NAME]
//
// SITES.json has the website as it is. After that, it can have it once for each mistake, together with the number of
// the promise and of the mistake. A check notices a mistake when something else comes out than without it.
import { readFileSync } from "node:fs";
import { createServer } from "node:http";
import { chrome, Missing, NotHere, sleep } from "../WEB-002-ordinary-pages/chrome.mjs";
import { share } from "../WEB-002-ordinary-pages/share.mjs";
import { webdriver } from "../WEB-002-ordinary-pages/webdriver.mjs";
import { promises } from "./promises.mjs";

const [, , sitesFile, kind, path, only] = process.argv;
if (!sitesFile) {
	console.log(JSON.stringify(promises.flatMap(({ mistakes }, promise) => mistakes.map(([file, from, to], mistake) => ({ promise, mistake, file, from, to })))));
	process.exit();
}
const sites = JSON.parse(readFileSync(sitesFile, "utf8"));
const film = readFileSync(new URL("_site/film.webm", import.meta.url));

// Each check has addresses of its own, so nothing comes from the browser's cache or from the one before.
let site, origin, last = 0;
const visits = new Map();
const visit = () => {
	const s = { html: (html) => html, half: 0, stay: false, lost: false, rules: [], log: [], open: [], ended: [], taken: [], letters: [], bells: [], heard: [] };
	const of = (pattern) => s.log.filter(({ name }) => pattern.test(name));
	// answer says what comes instead of a file: how many times the browser has asked for it, and how, is up to f.
	s.answer = (pattern, f) => s.rules.push([pattern, f]);
	s.asked = (pattern) => of(pattern).length;
	s.times = (pattern) => of(pattern).map(({ at }) => at);
	s.count = (pattern) => of(pattern).filter(({ method }) => method == "GET").length;
	visits.set(String(++last), s);
	return Object.assign(s, { address: `${origin}${last}/`, folder: `/${last}/` });
};
const small = (title, body) => `<!doctype html><html lang="en"><title>${title}</title><p id="goweb-stopped" hidden>This page stopped.</p>${body}`;
const server = createServer(async (request, response) => {
	const { pathname } = new URL(request.url, "http://localhost");
	const [, n, name] = pathname.match(/^\/(\d+)\/(.*)$/) || [];
	const s = visits.get(n);
	const answer = (status, body = "", type = "text/html") => response.writeHead(status, { "Content-Type": type + "; charset=utf-8", "Cache-Control": "no-store" }).end(body);
	if (!s) return answer(404);
	request.on("error", () => {});
	let body = "";
	try {
		for await (const part of request.setEncoding("utf8")) body += part;
	} catch {
		return; // the browser has given up
	}
	switch (name) {
		case "": case "film": case "report": {
			const html = s.html(site["/" + name].replaceAll('"/static/', `"${s.folder}static/`).replaceAll('"/mistakes"', `"${s.folder}mistakes"`));
			if (!s.half) return answer(200, html);
			const middle = html.indexOf('<script type="application/json"');
			response.writeHead(200, { "Content-Type": "text/html; charset=utf-8" }).write(html.slice(0, middle));
			await sleep(s.half);
			return response.end(html.slice(middle));
		}
		case "film.webm": {
			if (s.lost) return answer(404);
			// Browsers ask for a part of it when somebody skips.
			const [part, from = 0, to] = (request.headers.range || "").match(/^bytes=(\d+)-(\d*)$/) || [], end = to ? Math.min(+to + 1, film.length) : film.length;
			const range = part && { "Content-Range": `bytes ${from}-${end - 1}/${film.length}` };
			return response.writeHead(part ? 206 : 200, { "Content-Type": "video/webm", "Accept-Ranges": "bytes", "Content-Length": end - from, "Cache-Control": "no-store", ...range }).end(film.subarray(+from, end));
		}
		case "en.vtt": case "fr.vtt": return answer(200, "WEBVTT\n\n00:00.000 --> 00:06.000\n" + name + "\n", "text/vtt");
		case "empty": return answer(200, small("Empty", ""));
		case "next": return answer(200, small("Next", '<p id="next">The next page</p><form id="order" method="post" action="letter"><button id="send">Order</button></form>'));
		case "forever": return response.on("close", () => s.ended.push(name)), s.open.push(name);
		case "lose": return request.socket.destroy();
		case "take": return s.taken.push(body.length), answer(200, String(body.length), "text/plain");
		case "letter": return s.letters.push(body), s.stay ? answer(204) : answer(200, small("Letter", "The letter is here."));
		case "bell": return s.bells.push(name), answer(204);
		case "mistakes": return s.heard.push(body.split("\n")[0]), answer(204);
	}
	s.log.push({ name, method: request.method, at: Date.now() });
	const [pattern, f] = s.rules.find(([pattern]) => pattern.test(name)) || [];
	const a = f?.(s.count(pattern), request.method) || {};
	if (a.silent) return;
	if (a.wait) await sleep(a.wait);
	if (a.lose) return request.socket.destroy();
	const file = site["/" + name];
	answer(a.status || (file ? 200 : 404), a.status ? "Something went wrong" : file, a.status ? "text/plain" : "text/javascript");
});

let browser;
const start = async () => {
	await new Promise((yes) => server.listen(0, "127.0.0.1", yes));
	origin = `http://127.0.0.1:${server.address().port}/`;
	browser = await (kind == "chrome" ? chrome(path) : webdriver(kind, path));
	const answer = async ({ promise, Site }) => {
		site = sites[Site].Files;
		const s = visit(), t = await browser.tab();
		try {
			return String(await promises[promise].check(t, s));
		} catch (e) {
			return (e instanceof NotHere ? "not tested, because " : "the test stops: ") + e.message.split("\n")[0];
		} finally {
			await t.close().catch(() => {});
		}
	};
	return { name: browser.name, answer, close: () => browser.close() };
};

const some = (promise) => !only || promises[promise].name.includes(only);
const mistaken = sites.length > 1;
const plain = promises.flatMap((_, promise) => (some(promise) ? [{ promise, Site: 0 }] : []));
const list = [...plain, ...sites.flatMap(({ Promise: promise, Mistake }, Site) => (Site && some(promise) ? [{ promise, Mistake, Site }] : []))];
// Safari's driver has only one session at a time.
const { name, answers } = await share(list, kind == "safari" ? 1 : 6, start).catch((e) => {
	if (!(e instanceof Missing)) throw e;
	console.log(e.message);
	process.exit(3);
});
let area, count = 0;
const short = (text) => text.replace(/\s+/g, " ").trim().replace(/^(.{60}).{2,}$/, "$1…");
for (const [k, { promise, Mistake }] of list.entries()) {
	const p = promises[promise], got = answers[k];
	if (mistaken && k < plain.length) continue;
	if (p.area != area) console.log(`${area ? "\n" : ""}${(area = p.area)}`);
	if (mistaken) {
		const [file, from, to] = p.mistakes[Mistake], without = answers[plain.findIndex((x) => x.promise == promise)];
		const noticed = got != without, open = !noticed && without != p.want;
		if (noticed) count++;
		console.log(`  ${noticed ? "noticed" : open ? "-      " : "MISSED "}  ${file.split("/")[1]}: ${short(from)} -> ${short(to) || "nothing"}\n             ${noticed ? got : open ? "This promise is broken without the mistake, too" : p.name}`);
		continue;
	}
	const kept = got == p.want, known = got.startsWith("not tested");
	if (kept) count++;
	console.log(`  ${kept ? "kept   " : known ? "-      " : "BROKEN "}  ${p.name}${kept ? "" : `\n             ${known ? got : `${got}, instead of: ${p.want}`}`}`);
}
console.log(mistaken ? `\nThe checks notice ${count} of ${list.length - plain.length} mistakes.` : `\n${count} of ${list.length} promises are kept.`);
console.log(`~ ${name}`);
process.exit();
