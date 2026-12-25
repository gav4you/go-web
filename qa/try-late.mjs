// An experiment: does WebKit on Linux go on every time without leaving something
// out, when the data of a video comes late? And does it say so when someone skips
// to where the video is damaged?
//
//	node try-late.mjs --browser webkit
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, platform, sleep } from "./lib.mjs";
import { serve } from "./server.mjs";

const { values: flags } = parseArgs({ options: { browser: { type: "string", default: "webkit" }, only: { type: "string", default: "" } } });
const browser = await launch(flags.browser);
console.log(flags.browser, browser.version());
const dir = join(platform, "out", "repo");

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
		for (const kind of ["abort", "error", "emptied", "stalled", "loadedmetadata", "canplay", "canplaythrough", "playing", "waiting", "seeking", "seeked", "ended", "suspend", "pause", "progress"]) v.addEventListener(kind, () => note(v, kind));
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
// The video stands still at 3.87 seconds. The rest comes up to 0.6 seconds later
// the first 12 times, and then after 1.5 to 7 seconds.
for (let i = 1; i <= 36; i++)
	cases[(i % 2 ? "late " : "late after a skip ") + i] = async (site, page) => {
		const go = late(site);
		await page.goto(site.url + "course/1/");
		await sleep(500 + 37 * i);
		await page.click("#play");
		await page.waitForFunction(() => document.getElementById("video")?.currentTime > 1.5, undefined, { timeout: 20000 });
		if (i % 2 == 0) await page.click("#line-0 button");
		await page.waitForFunction(() => document.getElementById("video").currentTime > 3.4, undefined, { timeout: 20000, polling: 20 });
		await sleep(400 + (i > 12 ? 250 * (i - 7) : 50 * i));
		const look = () => page.evaluate(() => ({ time: document.getElementById("video").currentTime, now: performance.now(), says: document.getElementById("status").textContent, lines: globalThis.seen.length, seen: globalThis.seen }));
		const before = await look();
		go();
		await sleep(4000);
		const after = await look();
		const [played, passed] = [after.time - before.time, (after.now - before.now) / 1000];
		const jumps = after.seen.slice(before.lines).filter((x) => /JUMP|\* /.test(x)).map((x) => x.split(" at ")[0]);
		const how = `${before.time.toFixed(2)}, played ${played.toFixed(2)} in ${passed.toFixed(2)}, ${jumps.join(" | ")}`;
		if (after.says == "Playing" && played > 0.5 && played < passed + 1) return "as it should be, " + how;
		await sleep(14000);
		page.how = how;
	};
for (let i = 1; i <= 6; i++)
	cases["skipping to where it is damaged " + i] = async (site, page) => {
		site.fault = (entry) => /\.webm/.test(entry.path) && { change: (body) => Buffer.concat([body.subarray(0, 200000), Buffer.alloc(body.length - 200000, 0x55)]) };
		await page.goto(site.url + "course/1/");
		await sleep(500);
		await page.click("#play");
		await page.waitForFunction(() => document.getElementById("video")?.currentTime > 0.5, undefined, { timeout: 15000 });
		if (i > 4) await page.click("#line-0 button");
		await sleep(37 * i);
		await page.click("#line-4 button");
		await sleep(1500);
		const says = await page.evaluate(() => document.getElementById("status").textContent + " " + JSON.parse(localStorage.getItem(JSON.parse(document.getElementById("goweb").textContent).key)).progress.position);
		if (says == "The video stopped loading. Your place is kept. 20500") return "as it should be";
		await sleep(12000);
	};

const one = async ([name, steps]) => {
	const site = await serve({ dir, base: "/repo/" });
	const began = performance.now();
	const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
	await context.addInitScript(record);
	const page = await context.newPage();
	const lines = [];
	let right;
	try {
		right = await steps(site, page);
	} catch (e) {
		lines.push("  " + e.message);
	}
	if (!right) {
		lines.push(...(await page.evaluate(() => [...globalThis.seen, document.getElementById("status")?.textContent])).map((x) => "  " + x));
		for (const e of site.log.filter((e) => film.test(e.path))) lines.push(`  request ${((e.at - began) / 1000).toFixed(1)} ${e.path.split("/").at(-1)} ${e.range ?? ""} ${e.status} ${e.bytes}${e.left ? ", hung up" : ""}`);
	}
	console.log(`\n== ${name}: ${right ?? "WRONG " + (page.how ?? "")}\n${lines.join("\n")}`);
	await context.close();
	site.close();
};
const list = Object.entries(cases).filter(([name]) => name.includes(flags.only));
for (let i = 0; i < list.length; i += 6) await Promise.all(list.slice(i, i + 6).map(one));
await browser.close();
process.exit(0);
