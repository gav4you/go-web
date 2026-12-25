// An experiment: on GitHub's Macs, WebKit and Safari sometimes show the course
// page after 2 seconds, and sometimes after 0.1. Here each visit is one of
// several kinds, to see what makes the difference.
//
//	node try-paint.mjs --browser webkit
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, platform } from "./lib.mjs";
import { serve, sleep } from "./server.mjs";

const { values: flags } = parseArgs({ options: { browser: { type: "string", default: "webkit" }, rounds: { type: "string", default: "4" }, out: { type: "string", default: process.env.RUNNER_TEMP ?? "/tmp/paint" } } });
mkdirSync(flags.out, { recursive: true });
const dir = join(platform, "out", "repo");
const page = readFileSync(join(dir, "course", "1", "index.html"), "utf8").replaceAll("../../", "/repo/");
const noVideo = page.replace(/<video[^]*?<\/video>/g, "");
const controls = page.replace('<video id="video"', '<video id="video" controls');
if (controls == page || noVideo == page) throw Error("the page has changed");
const noPolicy = page.replace(/<meta http-equiv="Content-Security-Policy"[^>]*>\n?/, "");
const pages = { "/repo/a/": page, "/repo/b/": noVideo, "/repo/c/": "<!doctype html><title>Text</title><p>Text", "/repo/d/": noPolicy, "/repo/e/": controls };

const fresh = async () => {
	const site = await serve({ dir, base: "/repo/" });
	Object.assign(site.extra, pages);
	return site;
};
const browser = await launch(flags.browser);
console.log(flags.browser, browser.version());
const look = () => {
	Object.assign(globalThis, { gaps: [], creates: [] });
	let last = 0;
	setInterval(() => {
		const now = performance.now();
		if (now - last > 60) gaps.push(`${Math.round(last)}-${Math.round(now)}`);
		last = now;
	}, 5);
};
/** Opens a page and says when it showed text. Then it may play the video. */
async function visit(site, path, play) {
	const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
	await context.addInitScript(look);
	const p = await context.newPage();
	await p.goto(site.origin + path);
	await sleep(2500);
	const got = await p.evaluate(() => {
		const [n] = performance.getEntriesByType("navigation");
		const start = performance.now();
		const video = document.createElement("video");
		video.canPlayType("video/mp4");
		return {
			paint: Math.round(performance.getEntriesByName("first-contentful-paint")[0]?.startTime ?? -1),
			interactive: Math.round(n.domInteractive),
			busy: gaps.join(" "),
			video: Math.round(performance.now() - start), // to make one more
		};
	});
	if (play) {
		await p.click("#play");
		await sleep(2000);
		got.played = await p.evaluate(() => document.getElementById("video").currentTime);
	}
	await context.close();
	return got;
}

const one = await fresh();
await visit(one, "/repo/a/"); // starts everything
const kinds = {
	"the page, same address": () => visit(one, "/repo/a/"),
	"the page, new address": async () => visit(await fresh(), "/repo/a/"),
	"with the browser's controls, new address": async () => visit(await fresh(), "/repo/e/"),
	"without its video, new address": async () => visit(await fresh(), "/repo/b/"),
	"only text, new address": async () => visit(await fresh(), "/repo/c/"),
	"the page, same address, and then play": () => visit(one, "/repo/a/", true),
	"the page, new address, and then play": async () => visit(await fresh(), "/repo/a/", true),
	"without its video, new address, after a page that played": async () => (await visit(one, "/repo/a/", true), visit(await fresh(), "/repo/b/")),
	"the page, 10 s after one that played": async () => (await visit(one, "/repo/a/", true), await sleep(10000), visit(one, "/repo/a/")),
};
for (const [name, run] of Object.entries(kinds)) {
	const list = [];
	for (let i = 0; i < +flags.rounds; i++) list.push(await run());
	console.log(`\n${name}\n  paint ${list.map((r) => r.paint).join(" ")}\n  interactive ${list.map((r) => r.interactive).join(" ")}\n  busy ${list.map((r) => r.busy || "never").join(", ")}\n  one more video element ${list.map((r) => r.video).join(" ")}${list[0].played == null ? "" : "\n  played " + list.map((r) => r.played.toFixed(1)).join(" ")}`);
}

// Does the list of captions look the same with and without the policy, which
// forbids a style that Safari itself sets in it?
for (const [name, path] of Object.entries({ policy: "/repo/a/", "no-policy": "/repo/d/" })) {
	const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
	const p = await context.newPage();
	await p.goto(one.origin + path);
	await sleep(1000);
	await p.evaluate(() => {
		const list = document.getElementById("captions");
		list.disabled = false;
		list.value = "en";
		list.scrollIntoView();
	});
	await sleep(300);
	const file = join(flags.out, `${flags.browser}-list-${name}.png`);
	if (p.screenshot) await p.screenshot({ path: file });
	else writeFileSync(file, Buffer.from(await p.call("GET", "/screenshot"), "base64"));
	console.log(name, JSON.stringify(await p.evaluate(() => { const r = document.getElementById("captions").getBoundingClientRect(); return [r.x, r.y, r.width, r.height]; })));
	await context.close();
}
await browser.close();
process.exit(0);
