// An experiment: on GitHub's Macs, WebKit shows the course page after 2 seconds
// since the page has an import map. Is it the map, the preloads or the computer?
//
//	node try-paint.mjs --browser webkit --old ../../old/go-web-platform/platform/out/old
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, platform } from "./lib.mjs";
import { serve, sleep } from "./server.mjs";

const { values: flags } = parseArgs({ options: { browser: { type: "string", default: "webkit" }, old: { type: "string" }, rounds: { type: "string", default: "5" } } });
const now = join(platform, "out", "repo");
const page = readFileSync(join(now, "course", "1", "index.html"), "utf8");
const without = (...patterns) => patterns.reduce((text, p) => {
	if (!p.test(text)) throw Error("nothing matches " + p);
	return text.replace(p, "");
}, page);
const map = /<script type="importmap">[^]*?<\/script>\n?/;
const preload = /<link rel="modulepreload"[^>]*>\n?/g;
const policy = /<meta http-equiv="Content-Security-Policy"[^>]*>\n?/;
const variants = {
	"as it is": page,
	"no import map": without(map),
	"no preload": preload.test(page) ? page.replace(preload, "") : undefined,
	"no policy": without(policy),
	"no script at all": page.replace(/<script type="module"[^>]*><\/script>\n?/, "").replace(preload, "").replace(map, ""),
	"no picture": page.replace(/<img [^>]*>/g, ""),
	"no select": page.replace(/<select[^]*?<\/select>/g, ""),
	"no video": page.replace(/<video[^]*?<\/video>/g, ""),
	"no style": page.replace(/<link rel="stylesheet"[^>]*>\n?/, ""),
	"only text": "<!doctype html><title>Text</title><p>Text",
};
console.log(page.slice(0, page.indexOf("<body>")));

const site = await serve({ dir: now, base: "/repo/" });
const places = {};
for (const [name, text] of Object.entries(variants)) {
	if (text === undefined) continue;
	const path = `/repo/course/${name.replaceAll(" ", "-")}/`;
	site.extra[path] = text.replaceAll("../../", "/repo/");
	places[name] = site.origin + path;
}
if (flags.old) {
	const old = await serve({ dir: flags.old, base: "/repo/" });
	places["the old page"] = old.url + "course/1/";
}
const browser = await launch(flags.browser);
// What the page's policy forbids, and when the page has no time for a timer.
const look = () => {
	Object.assign(globalThis, { forbidden: [], gaps: [] });
	addEventListener("securitypolicyviolation", (e) => forbidden.push([Math.round(performance.now()), e.violatedDirective, e.blockedURI, e.sourceFile, e.lineNumber, e.columnNumber, e.sample, e.target.outerHTML?.slice(0, 300) ?? String(e.target)]));
	let last = 0;
	setInterval(() => {
		const now = performance.now();
		if (now - last > 60) gaps.push(`${Math.round(last)}-${Math.round(now)}`);
		last = now;
	}, 5);
};
console.log(flags.browser, browser.version());
const all = {};
for (let round = 0; round <= +flags.rounds; round++) {
	for (const [name, url] of Object.entries(places)) {
		const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
		await context.addInitScript(look);
		const p = await context.newPage();
		await p.goto(url + "?" + Math.random());
		await sleep(round ? 2600 : 4000);
		const got = await p.evaluate(() => {
			const [n] = performance.getEntriesByType("navigation");
			const paint = (kind) => Math.round(performance.getEntriesByName(kind)[0]?.startTime ?? -1);
			const list = performance.getEntriesByType("resource").map((e) => `${e.name.split("/").pop().replace(/-?[0-9a-f]{16}/, "").slice(0, 24)} ${Math.round(e.startTime)}-${Math.round(e.responseEnd)}`);
			return {
				asked: Math.round(n.requestStart),
				got: Math.round(n.responseEnd),
				interactive: Math.round(n.domInteractive),
				content: Math.round(n.domContentLoadedEventEnd),
				load: Math.round(n.loadEventEnd),
				paint: paint("first-contentful-paint"),
				state: document.visibilityState,
				forbidden,
				gaps,
				list,
			};
		});
		await context.close();
		if (round) (all[name] ??= []).push(got);
	}
}
for (const [name, list] of Object.entries(all)) {
	const values = (key) => list.map((r) => r[key]).join(" ");
	console.log(`\n${name}\n  paint ${values("paint")}\n  asked ${values("asked")}, got ${values("got")}, interactive ${values("interactive")}, content ${values("content")}, load ${values("load")}, ${values("state")}\n  busy ${list.map((r) => r.gaps.join(" ") || "never").join(", ")}\n  forbidden ${JSON.stringify(list.at(-1).forbidden)}\n  ${list.at(-1).list.join(", ")}`);
}
await browser.close();
process.exit(0);
