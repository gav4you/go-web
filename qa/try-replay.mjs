// An experiment: how does Safari play a lesson again after its end? The page is
// the real one. Each way changes what its calls to the video do.
//
//	node try-replay.mjs --browser safari
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, pause, platform, plays, says } from "./lib.mjs";
import { serve } from "./server.mjs";

const { values: flags } = parseArgs({ options: { browser: { type: "string", default: "safari" }, repeat: { type: "string", default: "5" }, only: { type: "string", default: "" } } });
const browser = await launch(flags.browser);
console.log(flags.browser, browser.version());

/** Writes down everything that happens to the video. */
const record = () => {
	const start = performance.now();
	const seen = (globalThis.seen = []);
	const ranges = (v) => [...Array(v.buffered.length).keys()].map((i) => v.buffered.start(i).toFixed(2) + "-" + v.buffered.end(i).toFixed(2)).join(" ") || "none";
	globalThis.note = (v, what) => seen.push([((performance.now() - start) / 1000).toFixed(2), what, "at", v.currentTime.toFixed(2), "has", ranges(v), "ready", v.readyState, "net", v.networkState, v.paused ? "paused" : "", v.seeking ? "seeking" : "", v.ended ? "ended" : "", v.currentSrc.split(".").at(-1)].filter((x) => x !== "").join(" "));
	for (const kind of ["abort", "error", "emptied", "stalled", "loadedmetadata", "canplay", "playing", "waiting", "seeking", "seeked", "ended", "suspend", "pause", "play"]) document.addEventListener(kind, (e) => e.target.play && note(e.target, kind), true);
	const proto = HTMLMediaElement.prototype;
	const { get, set } = Object.getOwnPropertyDescriptor(proto, "currentTime");
	globalThis.original = { play: proto.play, set };
	/** Replaces how the video is moved after its end, and how it is started then. */
	globalThis.change = ({ move, play }) => {
		Object.defineProperty(proto, "currentTime", {
			get,
			set(x) {
				this.over = this.ended && x < 0.1;
				if (this.over) note(this, "* to " + x);
				if (this.over && move) move(this, x);
				else set.call(this, x);
			},
		});
		proto.play = function () {
			const over = this.over;
			this.over = false;
			if (over) note(this, "* play");
			return over && play ? play(this) : original.play.call(this);
		};
	};
};

const ways = {
	"as it is": () => change({}),
	"only play": () => change({ move: () => {} }),
	"play when it is there": () => change({ play: (v) => new Promise((ok) => v.addEventListener("seeked", () => ok(original.play.call(v)), { once: true })) }),
	"play first": () => change({ move: () => {}, play: (v) => { const p = original.play.call(v); original.set.call(v, 0); return p; } }),
	"load first": () => change({ move: (v) => v.load() }),
	"load after 2 seconds": () => change({ play: (v) => (setTimeout(() => v.currentTime < 0.1 && (note(v, "* load"), v.load(), original.play.call(v)), 2000), original.play.call(v)) }),
};
const site = await serve({ dir: join(platform, "out", "repo"), base: "/repo/" });
for (const [way, script] of Object.entries(ways)) {
	if (!way.includes(flags.only)) continue;
	let results = "";
	const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
	await context.addInitScript(record);
	await context.addInitScript(script);
	for (let i = 0; i < Number(flags.repeat); i++) {
		const page = await context.newPage();
		let result;
		try {
			await page.goto(site.url + "course/1/");
			await page.click("#play");
			await plays(page, 1);
			if (i % 2) {
				await pause(page);
				await page.click("#play");
				await plays(page, 1.5);
			}
			await page.evaluate(() => (document.getElementById("video").currentTime = 23.6));
			await says(page, "status", /finished/, 20000);
			const since = performance.now();
			await page.click("#play");
			const good = await page.waitForFunction(() => document.getElementById("video").currentTime > 0.6 && document.getElementById("video").currentTime < 15, undefined, { timeout: 6000 }).then(() => true, () => false);
			result = good ? ((performance.now() - since) / 1000).toFixed(1) : "HANGS";
		} catch (e) {
			result = "FAILS " + e.message.slice(0, 200);
		}
		results += " " + result;
		if (i < 2) console.log(`\n== ${way}, ${result}\n${(await page.evaluate(() => globalThis.seen.slice(-24))).join("\n")}`);
		await page.close();
	}
	console.log(`${way}:${results}`);
	await context.close();
}
await browser.close();
process.exit(0);
