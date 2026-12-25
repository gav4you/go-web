// An experiment: what makes Safari play a video again after its end?
//
//	node try-replay.mjs --browser safari
import { readdirSync } from "node:fs";
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, platform, sleep } from "./lib.mjs";
import { serve } from "./server.mjs";

const { values: flags } = parseArgs({ options: { browser: { type: "string", default: "safari" }, repeat: { type: "string", default: "2" }, only: { type: "string", default: "" } } });
const browser = await launch(flags.browser);
console.log(flags.browser, browser.version());
const dir = join(platform, "out", "repo");
const files = readdirSync(join(dir, "media")).filter((x) => /^moon.*\.(webm|mp4)$/.test(x));

/** Writes down everything that happens to a video. */
const record = () => {
	const start = performance.now();
	const seen = (globalThis.seen = []);
	const ranges = (v) => [...Array(v.buffered.length).keys()].map((i) => v.buffered.start(i).toFixed(2) + "-" + v.buffered.end(i).toFixed(2)).join(" ") || "none";
	globalThis.note = (v, what) => seen.push([((performance.now() - start) / 1000).toFixed(2), what, "at", v.currentTime.toFixed(2), "has", ranges(v), "ready", v.readyState, "net", v.networkState, v.paused ? "paused" : "", v.seeking ? "seeking" : "", v.ended ? "ended" : "", v.error ? "error " + v.error.code + " " + v.error.message : ""].filter((x) => x !== "").join(" "));
	globalThis.follow = (v) => {
		for (const kind of ["abort", "error", "emptied", "stalled", "loadedmetadata", "canplay", "playing", "waiting", "seeking", "seeked", "ended", "suspend", "pause", "play"]) v.addEventListener(kind, () => note(v, kind));
	};
};

// Each way to play again gets the video after its end.
const ways = {
	"to 0 and play": (v) => ((v.currentTime = 0), v.play()),
	"only play": (v) => v.play(),
	"load and play": (v) => (v.load(), v.play()),
	"to 0, and play once it is there": (v) => ((v.currentTime = 0), v.addEventListener("seeked", () => v.play(), { once: true })),
	"to 0.05 and play": (v) => ((v.currentTime = 0.05), v.play()),
	"to 0 twice and play": (v) => ((v.currentTime = 0.5), (v.currentTime = 0), v.play()),
	"play, then to 0": (v) => (v.play(), (v.currentTime = 0)),
	"to 0, play, and load after 2 seconds": (v) => ((v.currentTime = 0), v.play(), setTimeout(() => v.currentTime < 0.1 && (note(v, "* load"), v.load(), v.play()), 2000)),
	"to 0, play, and to 0.01 after 2 seconds": (v) => ((v.currentTime = 0), v.play(), setTimeout(() => v.currentTime < 0.1 && (note(v, "* to 0.01"), (v.currentTime = 0.01)), 2000)),
	"to 0, play, and pause and play after 2 seconds": (v) => ((v.currentTime = 0), v.play(), setTimeout(() => v.currentTime < 0.1 && (note(v, "* pause and play"), v.pause(), v.play()), 2000)),
};
const site = await serve({ dir, base: "/repo/" });
const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
await context.addInitScript(record);
const count = {};
for (const file of files) {
	const kind = file.split(".").at(-1);
	for (const end of ["skipped to", "played to"]) {
		for (const [way, again] of Object.entries(ways)) {
			const name = `${kind}, ${end} the end, ${way}`;
			if (!name.includes(flags.only) || (end == "played to" && !/^(to 0 and|only|load and) play$/.test(way))) continue;
			for (let i = 0; i < Number(flags.repeat); i++) {
				site.extra["/repo/plain.html"] = `<!doctype html><title>plain</title><button id="go">go</button><video id="v" muted playsinline preload="none" width="640"><source type="video/${kind}" src="/repo/media/${file}?${Math.random()}"></video>`;
				const page = await context.newPage();
				await page.goto(site.url + "plain.html");
				await page.evaluate(() => {
					const v = document.getElementById("v");
					globalThis.follow(v);
					document.getElementById("go").onclick = () => v.play();
				});
				await page.click("#go");
				await page.waitForFunction(() => document.getElementById("v").currentTime > 1, undefined, { timeout: 15000 }).catch(() => {});
				await page.evaluate((at) => (document.getElementById("v").currentTime = at), end == "skipped to" ? 23.6 : 21);
				await page.waitForFunction(() => document.getElementById("v").ended, undefined, { timeout: 15000 }).catch(() => {});
				await page.evaluate(`note(document.getElementById("v"), "* ${way}"), document.getElementById("go").onclick = () => (${again})(document.getElementById("v"))`);
				const since = performance.now();
				await page.click("#go");
				const plays = await page.waitForFunction(() => document.getElementById("v").currentTime > 0.6 && document.getElementById("v").currentTime < 15, undefined, { timeout: 5000 }).then(() => true, () => false);
				const took = ((performance.now() - since) / 1000).toFixed(1);
				count[name] = (count[name] ?? "") + (plays ? ` ${took}` : " HANGS");
				if (!plays && i == 0) console.log(`\n== ${name}\n${(await page.evaluate(() => globalThis.seen)).join("\n")}`);
				await page.close();
			}
			console.log(name + ":" + count[name]);
		}
	}
}
await browser.close();
process.exit(0);
