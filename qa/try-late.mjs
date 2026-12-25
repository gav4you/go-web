// An experiment: how does WebKit on Linux go on without leaving something out,
// when the data of a video comes late? And what does it do when someone skips to
// where the video is damaged?
//
//	node try-late.mjs --browser webkit
import { readdirSync } from "node:fs";
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, platform, sleep } from "./lib.mjs";
import { serve } from "./server.mjs";

const { values: flags } = parseArgs({ options: { browser: { type: "string", default: "webkit" }, only: { type: "string", default: "" } } });
const browser = await launch(flags.browser);
console.log(flags.browser, browser.version());
const dir = join(platform, "out", "repo");
const webm = readdirSync(join(dir, "media")).find((name) => name.startsWith("moon-") && name.endsWith(".webm"));

// Writes down everything that happens to a video, and who asked for it.
const record = () => {
	const start = performance.now();
	const seen = (globalThis.seen = []);
	const ranges = (v) => [...Array(v.buffered.length).keys()].map((i) => v.buffered.start(i).toFixed(2) + "-" + v.buffered.end(i).toFixed(2)).join(" ") || "none";
	const note = (globalThis.note = (v, what) => seen.push([((performance.now() - start) / 1000).toFixed(2), what, "at", v.currentTime.toFixed(2), "has", ranges(v), "ready", v.readyState, "net", v.networkState, v.paused ? "paused" : "", v.seeking ? "seeking" : "", v.ended ? "ended" : "", v.error ? "error " + v.error.code + " " + v.error.message : ""].filter((x) => x !== "").join(" ")));
	const proto = HTMLMediaElement.prototype;
	for (const name of ["play", "pause", "load"]) {
		const real = proto[name];
		proto[name] = function () {
			note(this, "* " + name + "()");
			return real.call(this);
		};
	}
	const place = Object.getOwnPropertyDescriptor(proto, "currentTime");
	Object.defineProperty(proto, "currentTime", {
		get() {
			return place.get.call(this);
		},
		set(x) {
			note(this, "* to " + x.toFixed(3));
			place.set.call(this, x);
		},
	});
	const known = new Set();
	globalThis.follow = (v) => {
		if (known.has(v)) return;
		known.add(v);
		for (const kind of ["abort", "error", "emptied", "stalled", "loadedmetadata", "canplay", "canplaythrough", "playing", "waiting", "seeking", "seeked", "ended", "suspend", "pause"]) v.addEventListener(kind, () => note(v, kind));
		let times = 0;
		v.addEventListener("timeupdate", () => times++);
		let [before, when] = [v.currentTime, performance.now()];
		let line = 0;
		setInterval(() => {
			const [now, clock] = [v.currentTime, performance.now()];
			const left = now - before - (clock - when) / 1000;
			if (left > 0.3) note(v, `JUMP from ${before.toFixed(2)}, left out ${left.toFixed(2)},`);
			[before, when] = [now, clock];
			if (++line % 5 == 0) note(v, `- (${times} timeupdates)`), (times = 0);
		}, 100);
		let last = 0;
		const picture = (_, about) => {
			if (about.mediaTime > last + 0.3) note(v, `PICTURE ${about.mediaTime.toFixed(2)} after ${last.toFixed(2)},`);
			last = about.mediaTime;
			v.requestVideoFrameCallback(picture);
		};
		v.requestVideoFrameCallback?.(picture);
	};
	new MutationObserver(() => {
		const v = document.querySelector("video");
		if (v) follow(v);
	}).observe(document, { subtree: true, childList: true });
};

// A video alone, with different ways to go on.
const alone = `<!doctype html><title>Video</title><button id="play">Go</button><video id="video" controls playsinline preload="none" width="640" height="360"></video>
<script>
const v = document.getElementById("video");
const [way, after] = location.hash.slice(1).split(",");
const end = () => {
	let end = -1;
	for (let i = 0; i < v.buffered.length; i++) if (v.buffered.start(i) <= v.currentTime + 0.01) end = Math.max(end, v.buffered.end(i));
	return end;
};
document.getElementById("play").onclick = () => {
	v.src = "/repo/media/${webm}";
	v.play();
	let at = 0, since = performance.now(), held = -1, had = 0;
	const go = () => v.play().catch((e) => seen.push("play says " + e));
	setInterval(() => {
		const now = v.currentTime;
		if (now != at) [at, since] = [now, performance.now()];
		if (held < 0) {
			if (v.paused || v.seeking || v.ended || v.readyState < 3 || at < 0.5 || performance.now() - since < +after || end() > v.duration - 1) return;
			held = at;
			had = end();
			note(v, "STANDS,");
			if (way == "pause" || way == "pause-back-play" || way == "pause-then-back") v.pause();
			if (way == "pause-back-play") v.currentTime = held - 0.1;
			if (way == "none") held = -1, since = Infinity;
		} else if (end() > had + 1) {
			note(v, "MORE,");
			const to = held;
			held = -1;
			since = performance.now() + 3000;
			if (way == "pause" || way == "pause-back-play") go();
			if (way == "back") v.currentTime = to - 0.05;
			if (way == "pause-then-back") {
				v.addEventListener("seeked", go, { once: true });
				v.currentTime = to - 0.05;
			}
		}
	}, 50);
};
</script>`;

const film = /\.(webm|mp4)/;
/** The rest of the video comes when someone says so. */
const late = (site) => {
	let go;
	const rest = new Promise((done) => (go = done));
	let first = true;
	site.fault = (entry) => {
		if (!film.test(entry.path)) return;
		const stop = first ? 120000 : 0;
		first = false;
		return { stop, hold: rest };
	};
	return go;
};
const cases = {};
for (const way of ["none,1000", "pause,300", "pause,1000", "pause-back-play,1000", "pause-then-back,300", "pause-then-back,1000", "back,1000"])
	cases["alone, " + way] = async (site, page) => {
		const go = late(site);
		await page.goto(site.url + "try/#" + way);
		await page.click("#play");
		await sleep(11000);
		go();
		await sleep(5000);
	};
for (const time of [1, 2])
	cases["the lesson, late " + time] = async (site, page) => {
		const go = late(site);
		await page.goto(site.url + "course/1/");
		await sleep(1000);
		await page.click("#play");
		await sleep(11000);
		go();
		await sleep(5000);
	};
for (const time of [1, 2, 3])
	cases["the lesson, skipping to where it is damaged " + time] = async (site, page) => {
		site.fault = (entry) => /\.webm/.test(entry.path) && { change: (body) => Buffer.concat([body.subarray(0, 200000), Buffer.alloc(body.length - 200000, 0x55)]) };
		await page.goto(site.url + "course/1/");
		await sleep(1000);
		await page.click("#play");
		await page.waitForFunction(() => document.getElementById("video")?.currentTime > 0.5, undefined, { timeout: 15000 });
		await page.click("#line-4 button");
		await sleep(12000);
	};

const one = async ([name, steps]) => {
	const site = await serve({ dir, base: "/repo/" });
	site.extra["/repo/try/"] = alone;
	const began = performance.now();
	const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
	await context.addInitScript(record);
	const page = await context.newPage();
	const lines = [];
	try {
		await steps(site, page);
	} catch (e) {
		lines.push("  " + e.message);
	}
	lines.push(...(await page.evaluate(() => [...globalThis.seen, document.getElementById("status")?.textContent])).map((x) => "  " + x));
	for (const e of site.log.filter((e) => film.test(e.path))) lines.push(`  request ${((e.at - began) / 1000).toFixed(1)} ${e.path.split("/").at(-1)} ${e.range ?? ""} ${e.status} ${e.bytes}${e.left ? ", hung up" : ""}`);
	console.log(`\n== ${name}\n${lines.join("\n")}`);
	await context.close();
	site.close();
};
const list = Object.entries(cases).filter(([name]) => name.includes(flags.only));
for (let i = 0; i < list.length; i += 4) await Promise.all(list.slice(i, i + 4).map(one));
await browser.close();
process.exit(0);
