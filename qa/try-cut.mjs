// An experiment: Firefox takes a damaged rest of a WebM file for its end. What
// does the browser itself still know at that moment?
//
//	node try-cut.mjs --browser firefox
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, platform } from "./lib.mjs";
import { serve, sleep } from "./server.mjs";

const { values: flags } = parseArgs({ options: { browser: { type: "string", default: "firefox" } } });
const site = await serve({ dir: join(platform, "out", "repo"), base: "/repo/" });
const browser = await launch(flags.browser);
console.log(flags.browser, browser.version());
const damage = (entry) => /\.webm/.test(entry.path) && { change: (body) => Buffer.concat([body.subarray(0, 80000), Buffer.alloc(body.length - 80000, 0x55)]) };
const all = async (name, fault, drive, wait) => {
	const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
	const page = await context.newPage();
	site.fault = fault;
	await page.goto(site.url + "course/1/");
	await page.waitForFunction(() => !document.getElementById("play").disabled);
	await page.evaluate(() => {
		const v = document.getElementById("video");
		const list = (r) => Array.from({ length: r.length }, (_, i) => `${r.start(i).toFixed(2)}-${r.end(i).toFixed(2)}`).join(" ");
		globalThis.seen = [];
		let frame = -1;
		const next = () => v.requestVideoFrameCallback?.((_, x) => ((frame = x.mediaTime), next()));
		next();
		for (const kind of ["loadedmetadata", "playing", "timeupdate", "seeking", "seeked", "waiting", "stalled", "suspend", "pause", "ended", "error", "emptied", "durationchange"])
			v.addEventListener(
				kind,
				(e) =>
					seen.push(
						`${Math.round(performance.now())} ${kind} at ${v.currentTime.toFixed(3)} of ${v.duration} ended ${v.ended} buffered ${list(v.buffered)} played ${list(v.played)} frame ${frame.toFixed(2)} frames ${v.getVideoPlaybackQuality?.().totalVideoFrames} state ${v.readyState} network ${v.networkState} error ${v.error?.code} ${e.target.id}`,
					),
				true,
			);
	});
	await page.click("#play");
	await drive?.(page);
	await sleep(wait);
	console.log(`\n${name}: ${await page.evaluate(() => document.getElementById("status").textContent)}`);
	console.log((await page.evaluate(() => seen)).join("\n"));
	await context.close();
};
await all("damaged", damage, null, 14000);
const near = (to) => async (page) => {
	await page.waitForFunction(() => document.getElementById("video").currentTime > 0.5);
	await page.evaluate((to) => (document.getElementById("video").currentTime = to), to);
};
await all("whole, from second 22", undefined, near(22), 5000);
await all("whole, moved to the end by hand", undefined, near(24), 3000);
await all("damaged, from second 22", damage, near(22), 5000);
await browser.close();
site.close();
