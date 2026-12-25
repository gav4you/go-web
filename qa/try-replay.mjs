// An experiment: does Safari play a lesson again after its end, however it is
// asked to? And in which state is a video that hangs, and what wakes it up?
//
//	node try-replay.mjs --browser safari
import { readdirSync } from "node:fs";
import { join } from "node:path";
import { parseArgs } from "node:util";
import { launch, pause, platform, plays, says, sleep } from "./lib.mjs";
import { serve } from "./server.mjs";

const { values: flags } = parseArgs({ options: { browser: { type: "string", default: "safari" }, repeat: { type: "string", default: "12" }, only: { type: "string", default: "" } } });
const browser = await launch(flags.browser);
console.log(flags.browser, browser.version());
const dir = join(platform, "out", "repo");
const film = readdirSync(join(dir, "media")).find((x) => /^moon.*\.webm$/.test(x));

/** Writes down everything that happens to the video. */
const record = () => {
	const start = performance.now();
	const seen = (globalThis.seen = []);
	const ranges = (v) => [...Array(v.buffered.length).keys()].map((i) => v.buffered.start(i).toFixed(2) + "-" + v.buffered.end(i).toFixed(2)).join(" ") || "none";
	globalThis.note = (v, what) => seen.push([((performance.now() - start) / 1000).toFixed(2), what, "at", v.currentTime.toFixed(2), "has", ranges(v), "ready", v.readyState, "net", v.networkState, v.paused ? "paused" : "", v.seeking ? "seeking" : "", v.ended ? "ended" : ""].filter((x) => x !== "").join(" "));
	let last = "";
	for (const kind of ["abort", "error", "emptied", "stalled", "loadedmetadata", "canplay", "playing", "waiting", "seeking", "seeked", "ended", "suspend", "pause", "play", "timeupdate"]) {
		document.addEventListener(kind, (e) => {
			if (!e.target.play || (kind == "timeupdate" && last == kind && !e.target.ended)) return;
			last = kind;
			note(e.target, kind);
		}, true);
	}
};
const goes = (page, timeout) => page.waitForFunction(() => [...document.querySelectorAll("video")].some((v) => v.currentTime > 0.6 && v.currentTime < 15), undefined, { timeout }).then(() => true, () => false);
const since = (start) => ((performance.now() - start) / 1000).toFixed(1);
const site = await serve({ dir, base: "/repo/" });

// The lesson, with the page's own button, with what the browser's controls do,
// and with a script that doesn't know that Safari has to wait.
const ways = {
	"the page's button": (page) => page.click("#play"),
	"the browser's controls": (page) => page.evaluate(() => void document.getElementById("video").play()),
	"to 0 and play at once": (page) => page.evaluate(() => {
		const v = document.getElementById("video");
		v.currentTime = 0;
		v.play();
	}),
};
for (const [way, again] of Object.entries(ways)) {
	if (!way.includes(flags.only)) continue;
	let results = "";
	let shown = 0;
	const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
	await context.addInitScript(record);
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
			await page.evaluate((way) => note(document.getElementById("video"), "* " + way), way);
			const start = performance.now();
			await again(page);
			result = (await goes(page, 9000)) ? since(start) : "HANGS";
			const status = await page.evaluate(() => document.getElementById("status").textContent);
			if (status != "Playing") result += " " + status;
		} catch (e) {
			result = "FAILS " + e.message.slice(0, 200);
		}
		results += " " + result;
		// Everything that took longer than usual is interesting.
		if (!(Number(result) < 1.5) && shown++ < 3) console.log(`\n== ${way}, ${result}\n${(await page.evaluate(() => globalThis.seen.slice(-40))).join("\n")}`);
		await page.close();
	}
	console.log(`${way}:${results}`);
	await context.close();
}

// A page that has nothing but a video. When it hangs, what wakes it up?
if ("plain".includes(flags.only)) {
	const context = await browser.newContext({ viewport: { width: 1100, height: 900 } });
	await context.addInitScript(record);
	const repairs = {
		"wait 3 seconds more": () => {},
		"pause and play": (v) => (v.pause(), v.play()),
		"to 0.01": (v) => void (v.currentTime = 0.01),
		"to 0, and play when it is there": (v) => (v.addEventListener("seeked", () => v.play(), { once: true }), void (v.currentTime = 0)),
		"load and play": (v) => (v.load(), void v.play()),
	};
	let results = "";
	let shown = 0;
	for (let i = 0; i < Number(flags.repeat); i++) {
		site.extra["/repo/plain.html"] = `<!doctype html><title>plain</title><button id="go">go</button><video id="v" muted playsinline preload="none" width="640"><source type="video/webm" src="/repo/media/${film}?${Math.random()}"></video>`;
		const page = await context.newPage();
		await page.goto(site.url + "plain.html");
		await page.evaluate(() => (document.getElementById("go").onclick = () => document.getElementById("v").play()));
		await page.click("#go");
		await page.waitForFunction(() => document.getElementById("v").currentTime > 1, undefined, { timeout: 15000 }).catch(() => {});
		await page.evaluate(() => (document.getElementById("v").currentTime = 23.6));
		await page.waitForFunction(() => document.getElementById("v").ended, undefined, { timeout: 15000 }).catch(() => {});
		await page.evaluate(() => {
			const v = document.getElementById("v");
			note(v, "* to 0 and play at once");
			v.currentTime = 0;
			v.play();
		});
		const start = performance.now();
		let result = (await goes(page, 3000)) ? since(start) : "";
		// Which repair works says little if an earlier one did already. So they take turns.
		const names = Object.keys(repairs);
		for (let k = 0; !result && k < names.length; k++) {
			const name = names[(k + i) % names.length];
			await page.evaluate(`note(document.getElementById("v"), "* ${name}"); (${repairs[name]})(document.getElementById("v"))`);
			const begin = performance.now();
			if (await goes(page, 3000)) result = `HANGS until "${name}", ${since(begin)}`;
			else console.log("no help:", name);
		}
		results += ` ${result || "HANGS for good"};`;
		if (/HANGS/.test(result || "HANGS") && shown++ < 4) console.log(`\n== plain, ${result}\n${(await page.evaluate(() => globalThis.seen.slice(-40))).join("\n")}`);
		await page.close();
		await sleep(100);
	}
	console.log("plain, to 0 and play at once:" + results);
}
await browser.close();
process.exit(0);
