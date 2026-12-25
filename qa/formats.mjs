// Shows how reliable a browser is with a video format. In plain pages without
// any of our code it plays the same film, pauses, goes on, jumps near the end
// and waits until the film ends, many times.
//
//	node formats.mjs --browser webkit --windows 4 --rounds 15
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, platform } from "./lib.mjs";
import { serve } from "./server.mjs";

const { values: flags } = parseArgs({
	options: {
		browser: { type: "string", default: "chromium" },
		windows: { type: "string", default: "1" },
		rounds: { type: "string", default: "10" },
	},
});

const round = async (file) => {
	const v = document.createElement("video");
	v.muted = v.controls = true;
	v.setAttribute("playsinline", "");
	const began = performance.now();
	const log = [];
	for (const name of ["loadedmetadata", "playing", "pause", "waiting", "stalled", "seeking", "seeked", "ended", "error"]) {
		v.addEventListener(name, () => log.push(`${name} ${v.currentTime.toFixed(1)} after ${Math.round(performance.now() - began)} ms${v.error ? `: ${v.error.code} ${v.error.message}` : ""}`));
	}
	const wait = async (what, f, ms) => {
		for (const end = performance.now() + ms; !f(); await new Promise((done) => setTimeout(done, 20))) {
			if (v.error) throw Error("error " + v.error.code);
			if (performance.now() > end) throw Error(`no ${what} in ${ms / 1000} s, at ${v.currentTime.toFixed(1)}`);
		}
	};
	document.body.replaceChildren(v);
	let why = "";
	try {
		v.src = file;
		v.play().catch(() => {});
		await wait("start", () => v.currentTime > 1, 10000);
		v.pause();
		await wait("pause", () => v.paused, 1000);
		v.play().catch(() => {});
		await wait("going on", () => v.currentTime > 1.5, 5000);
		v.currentTime = 23.6;
		await wait("end", () => v.ended, 10000);
	} catch (e) {
		why = e.message;
	}
	return { why, ms: Math.round(performance.now() - began), log };
};

const site = await serve({ dir: join(platform, "internal", "content", "media") });
site.extra["/"] = "<!doctype html><title>Formats</title>";
const browser = await launch(flags.browser);
const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
for (const file of ["moon.webm", "moon.mp4"]) {
	const results = [];
	await Promise.all(
		Array.from({ length: +flags.windows }, async () => {
			const page = await context.newPage();
			await page.goto(site.url);
			for (let i = 0; i < +flags.rounds; i++) results.push(await page.evaluate(round, `/${file}?${Math.random()}`));
			await page.close();
		}),
	);
	const bad = results.filter((r) => r.why);
	const times = results.map((r) => r.ms).sort((a, b) => a - b);
	console.log(`${flags.browser} ${browser.version()}, ${flags.windows} at a time, ${file}: ${results.length - bad.length} of ${results.length} rounds went well, middle ${times[times.length >> 1]} ms, longest ${times.at(-1)} ms`);
	for (const r of bad) console.log(`  ${r.why}\n    ${r.log.join("\n    ")}`);
}
await browser.close();
site.close();
