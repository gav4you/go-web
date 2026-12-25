// An experiment: what does Safari do when the data of a video comes late, or
// not at all?
//
//	node try-video.mjs --browser safari
import { mkdirSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, platform } from "./lib.mjs";
import { serve, sleep } from "./server.mjs";

const { values: flags } = parseArgs({ options: { browser: { type: "string", default: "chromium" }, only: { type: "string", default: "" }, out: { type: "string", default: process.env.RUNNER_TEMP ?? "/tmp/video" } } });
mkdirSync(flags.out, { recursive: true });
const browser = await launch(flags.browser);
console.log(flags.browser, browser.version());
const dir = join(platform, "out", "repo");
const course = readFileSync(join(dir, "course", "1", "index.html"), "utf8").replaceAll("../../", "/repo/");
const media = readdirSync(join(dir, "media"));
const [webm, mp4] = [".webm", ".mp4"].map((end) => media.find((name) => name.startsWith("moon-") && name.endsWith(end)));
console.log(webm, mp4);

// The video of the lesson alone. When it runs past the end of its data, "back"
// moves it there, "before" to a place shortly before it, and "pause" pauses it
// until there is more.
const html = `<!doctype html><title>Video</title><button id="go">Go</button><video id="v" controls playsinline preload="none" width="640" height="360"></video>
<script>
const v = document.getElementById("v");
const start = performance.now();
globalThis.seen = [];
const ranges = () => [...Array(v.buffered.length).keys()].map((i) => v.buffered.start(i).toFixed(1) + "-" + v.buffered.end(i).toFixed(1)).join(" ") || "none";
const note = (what) => seen.push([((performance.now() - start) / 1000).toFixed(1), what, "at", v.currentTime.toFixed(2), "has", ranges(), "ready", v.readyState, "network", v.networkState, v.paused ? "paused" : "", v.seeking ? "seeking" : "", v.ended ? "ended" : "", "frames", v.getVideoPlaybackQuality?.().totalVideoFrames, "bytes", v.webkitVideoDecodedByteCount, v.webkitAudioDecodedByteCount, v.error ? "error " + v.error.code + " " + v.error.message : ""].filter((x) => x !== "").join(" "));
for (const kind of ["abort", "error", "emptied", "stalled", "loadedmetadata", "canplay", "canplaythrough", "playing", "waiting", "seeking", "seeked", "ended", "play", "pause", "suspend"]) v.addEventListener(kind, () => note(kind));
document.getElementById("go").onclick = () => {
	const [file, back] = location.hash.slice(1).split(",");
	v.src = "/repo/media/" + file;
	v.play().catch((e) => seen.push("play says " + e));
	setInterval(() => note("-"), 1000);
	const last = () => {
		let end = -1;
		for (let i = 0; i < v.buffered.length; i++) if (v.buffered.start(i) <= v.currentTime) end = Math.max(end, v.buffered.end(i));
		return end;
	};
	let held = 0;
	if (back) setInterval(() => {
		const end = last();
		if (held && end > held + 1) {
			note("goes on");
			held = 0;
			v.play().catch((e) => seen.push("play says " + e));
		}
		if (!v.paused && !v.seeking && end >= 0 && v.currentTime > end + 0.2 && end < v.duration - 1) {
			note("moves back to " + end.toFixed(2) + ", " + back);
			if (back == "pause") (held = end), v.pause();
			v.currentTime = end + (back == "back" ? 0.01 : -0.1);
		}
	}, 100);
};
</script>`;

const never = new Promise(() => {});
const cases = {
	"webm, nothing more after 120,000 bytes": { file: webm, stop: never },
	"mp4, nothing more after 120,000 bytes": { file: mp4, stop: never },
	"webm, 6 seconds of silence after 120,000 bytes": { file: webm, stop: 6000 },
	"webm, 6 seconds of silence after 120,000 bytes, moving back": { file: webm + ",back", stop: 6000 },
	"webm, 6 seconds of silence after 120,000 bytes, moving before the end": { file: webm + ",before", stop: 6000 },
	"webm, 6 seconds of silence after 120,000 bytes, paused meanwhile": { file: webm + ",pause", stop: 6000 },
	"mp4, 6 seconds of silence after 120,000 bytes": { file: mp4, stop: 6000 },
	"webm, 15,000 bytes per second": { file: webm, rate: 15000 },
	"webm, 15,000 bytes per second, moving back": { file: webm + ",back", rate: 15000 },
	"mp4, 15,000 bytes per second": { file: mp4, rate: 15000 },
};
for (const [name, { file, stop, rate }] of Object.entries(cases)) {
	if (!name.includes(flags.only)) continue;
	const site = await serve({ dir, base: "/repo/" });
	site.extra["/repo/try/"] = html;
	const began = performance.now();
	let first = true;
	site.fault = (entry) => {
		if (!/\.(webm|mp4)/.test(entry.path)) return;
		if (stop && first) {
			first = false;
			return { stop: 120000, hold: stop == never ? never : new Promise((done) => (entry.go = done)) };
		}
		if (stop == never) return { stop: 0, hold: never };
	};
	if (rate) site.rate = rate;
	const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
	const page = await context.newPage();
	await page.goto(site.url + "try/#" + file);
	await page.click("#go");
	const end = performance.now() + 22000;
	while (performance.now() < end) {
		await sleep(250);
		const held = site.log.find((e) => e.go && e.bytes >= 100000);
		if (held && typeof stop == "number") {
			held.since ??= performance.now();
			if (performance.now() - held.since > stop + 3000) held.go(); // the first 3 seconds of silence don't matter yet
		}
	}
	console.log(`\n${name}`);
	for (const line of await page.evaluate(() => globalThis.seen)) console.log("  " + line);
	for (const e of site.log.filter((e) => /\.(webm|mp4)/.test(e.path))) console.log(`  request ${((e.at - began) / 1000).toFixed(1)} ${e.path.split("/").at(-1)} ${e.range ?? ""} ${e.status} ${e.bytes}${e.left ? ", hung up" : ""}`);
	await context.close();
	site.close();
}

// Does Safari's list look the same with the policy, which forbids a style that
// Safari itself sets in it?
if (!flags.only) {
	const site = await serve({ dir, base: "/repo/" });
	site.extra["/repo/policy/"] = course;
	site.extra["/repo/no-policy/"] = course.replace(/<meta http-equiv="Content-Security-Policy"[^>]*>\n?/, "");
	for (const name of ["policy", "no-policy"]) {
		const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
		const page = await context.newPage();
		await page.goto(`${site.url}${name}/`);
		await sleep(1000);
		await page.evaluate(() => {
			const list = document.getElementById("captions");
			list.disabled = false;
			list.value = "en";
		});
		await sleep(300);
		const file = join(flags.out, `${flags.browser}-list-${name}.png`);
		if (page.find) writeFileSync(file, Buffer.from(await page.call("GET", (await page.find("#captions")) + "/screenshot"), "base64"));
		else await page.locator("#captions").screenshot({ path: file });
		await context.close();
	}
}
await browser.close();
process.exit(0);
