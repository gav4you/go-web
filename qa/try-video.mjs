// An experiment: what does Safari do with a video file that is damaged after
// its first seconds, and with a server that stops sending?
//
//	node try-video.mjs --browser safari
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, platform } from "./lib.mjs";
import { serve, sleep } from "./server.mjs";

const { values: flags } = parseArgs({ options: { browser: { type: "string", default: "chromium" } } });
const browser = await launch(flags.browser);
console.log(flags.browser, browser.version());
const faults = {
	"damaged after 80,000 bytes": (entry) => /\.webm/.test(entry.path) && { change: (body) => Buffer.concat([body.subarray(0, 80000), Buffer.alloc(body.length - 80000, 0x55)]) },
	"stops after 120,000 bytes": (entry) => /\.(webm|mp4)/.test(entry.path) && { cut: 120000, hold: new Promise(() => {}) },
	"never answers": (entry) => /\.(webm|mp4)/.test(entry.path) && { wait: new Promise(() => {}) },
};
for (const [name, fault] of Object.entries(faults)) {
	const site = await serve({ dir: join(platform, "out", "repo"), base: "/repo/" });
	site.fault = fault;
	const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
	const page = await context.newPage();
	await page.goto(site.url + "course/1/");
	await page.evaluate(() => {
		globalThis.seen = [];
		const start = performance.now();
		const note = (what, v) => seen.push(`${((performance.now() - start) / 1000).toFixed(1)} ${what} at ${v.currentTime?.toFixed(2)}, ready ${v.readyState}, network ${v.networkState}${v.paused ? ", paused" : ""}${v.error ? ", error " + v.error.message : ""}`);
		for (const kind of ["loadstart", "progress", "suspend", "abort", "error", "emptied", "stalled", "loadedmetadata", "loadeddata", "canplay", "canplaythrough", "playing", "waiting", "seeking", "seeked", "ended", "play", "pause", "ratechange"])
			addEventListener(kind, (e) => note(kind + (e.target.localName == "video" ? "" : " of " + e.target.localName), e.target.localName == "source" ? e.target.parentNode ?? {} : e.target), true);
		const status = document.getElementById("status");
		new MutationObserver(() => seen.push(`${((performance.now() - start) / 1000).toFixed(1)} the page says: ${status.textContent}`)).observe(status, { childList: true, subtree: true, characterData: true });
	});
	const began = performance.now();
	await page.click("#play");
	await sleep(32000);
	console.log(`\n${name}`);
	const seen = await page.evaluate(() => globalThis.seen);
	let last = "";
	for (const line of seen) {
		// Only the first of many equal lines.
		const what = line.replace(/^\S+ /, "");
		if (what != last) console.log("  " + line);
		last = what;
	}
	console.log("  requests");
	for (const e of site.log.filter((e) => /\.(webm|mp4)/.test(e.path))) console.log(`  ${((e.at - began) / 1000).toFixed(1)} ${e.path.split("/").at(-1)} ${e.range ?? ""} ${e.status} ${e.bytes}${e.left ? ", hung up" : ""}`);
	await context.close();
	site.close();
}
await browser.close();
process.exit(0);
