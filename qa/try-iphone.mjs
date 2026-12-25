// An experiment: which way of pressing works in the iPhone Simulator?
import { execFileSync } from "node:child_process";
import { launch, platform } from "./lib.mjs";
import { serve, sleep } from "./server.mjs";

const since = performance.now();
const say = (...x) => console.log(((performance.now() - since) / 1000).toFixed(1) + " s", ...x);
const browser = await launch("iphone");
say(browser.system, browser.version());
const site = await serve({ dir: platform + "/out/repo", base: "/repo/" });
const context = await browser.newContext();
const page = await context.newPage();

const listen = () =>
	page.evaluate(() => {
		globalThis.seen = [];
		for (const name of ["touchstart", "touchend", "touchcancel", "pointerdown", "pointerup", "pointercancel", "mousedown", "click", "selectionchange", "contextmenu", "scroll"]) {
			addEventListener(name, (e) => globalThis.seen.push([Math.round(performance.now()), name, e.target.id || e.target.localName, e.clientX ?? e.touches?.[0]?.clientX, e.clientY ?? e.touches?.[0]?.clientY].join(" ")), true);
			if (name == "selectionchange") document.addEventListener(name, () => globalThis.seen.push(Math.round(performance.now()) + " selected " + getSelection()));
		}
	});
const where = (selector, center) =>
	page.evaluate(([selector, center]) => {
		const e = document.querySelector(selector);
		if (center) e.scrollIntoView({ block: "center" });
		const r = e.getBoundingClientRect();
		return { x: Math.round(r.x + r.width / 2), y: Math.round(r.y + r.height / 2), scroll: Math.round(scrollY), view: visualViewport.offsetTop + " " + visualViewport.pageTop, now: Math.round(performance.now()) };
	}, [selector, center]);
const ways = {
	click: async (selector) => page.call("POST", (await page.find(selector)) + "/click", {}),
	touch: async (selector) => {
		const { x, y } = await where(selector);
		await page.call("POST", "/actions", { actions: [{ type: "pointer", id: "finger", parameters: { pointerType: "touch" }, actions: [{ type: "pointerMove", duration: 0, x, y, origin: "viewport" }, { type: "pointerDown", button: 0 }, { type: "pointerUp", button: 0 }] }] });
	},
	mouse: async (selector) => {
		const { x, y } = await where(selector);
		await page.call("POST", "/actions", { actions: [{ type: "pointer", id: "mouse", parameters: { pointerType: "mouse" }, actions: [{ type: "pointerMove", duration: 0, x, y, origin: "viewport" }, { type: "pointerDown", button: 0 }, { type: "pointerUp", button: 0 }] }] });
	},
};
const attempt = async (what, way, selector, before) => {
	try {
		await page.goto(site.url + "course/1/?" + what.replaceAll(/\W+/g, "-"));
		await sleep(1000);
		await before?.();
		await listen();
		const place = await where(selector, true);
		await sleep(500);
		const began = performance.now();
		await ways[way](selector);
		const took = Math.round(performance.now() - began);
		await sleep(2500);
		say(`${what}: wanted ${JSON.stringify(place)}, took ${took} ms`);
		const { seen, status, time } = await page.evaluate(() => ({ seen: globalThis.seen, status: document.getElementById("status").textContent, time: document.getElementById("video")?.currentTime }));
		console.log("   " + (seen.slice(0, 24).join("\n   ") || "no event"), `\n   status "${status}", video at ${time}`);
	} catch (e) {
		say(what, "FAILS", String(e).slice(0, 400));
	}
};
for (const way of Object.keys(ways)) {
	await attempt(way + " on Play", way, "#play");
	await attempt(way + " on a line", way, "#line-3 button");
	await attempt(way + " after a reload", way, "#open-scene", async () => {
		await page.evaluate(() => scrollTo(0, 500));
		await sleep(500);
		await page.reload();
		await sleep(1500);
	});
}
try {
	execFileSync("xcrun", ["simctl", "io", "booted", "screenshot", `${process.env.RUNNER_TEMP}/pressed.png`]);
} catch (e) {
	say(String(e));
}
await context.close();
await browser.close();
site.close();
process.exit(0);
