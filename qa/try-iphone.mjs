// An experiment: which commands of Safari's driver work with the iPhone
// Simulator?
import { execFileSync } from "node:child_process";
import { writeFileSync } from "node:fs";
import { launch, platform } from "./lib.mjs";
import { serve, sleep } from "./server.mjs";

const since = performance.now();
const say = (...x) => console.log(((performance.now() - since) / 1000).toFixed(1) + " s", ...x);
const attempt = async (what, f) => {
	try {
		const got = await f();
		say(what, "works", got === undefined ? "" : JSON.stringify(got).slice(0, 600));
		return got;
	} catch (e) {
		say(what, "FAILS", String(e).slice(0, 600));
	}
};
const picture = (name) => {
	try {
		execFileSync("xcrun", ["simctl", "io", "booted", "screenshot", `${process.env.RUNNER_TEMP}/${name}.png`]);
	} catch (e) {
		say(String(e));
	}
};
const browser = await attempt("starting", () => launch("iphone").then((b) => ((globalThis.b = b), b.system + ", Safari " + b.version()))).then(() => globalThis.b);
if (!browser) process.exit(1);
const site = await serve({ dir: platform + "/out/repo", base: "/repo/" });
await attempt("windows", () => browser.call("GET", "/window/handles"));
const context = await browser.newContext();
let page = await attempt("a new tab", async () => ((globalThis.p = await context.newPage()), globalThis.p.handle)).then(() => globalThis.p);
await attempt("windows", () => browser.call("GET", "/window/handles"));
if (!page) {
	// The first window has to do.
	const other = await attempt("a new window", () => browser.call("POST", "/window/new", { type: "window" }));
	await attempt("a new window without a type", () => browser.call("POST", "/window/new", {}));
	say("other", JSON.stringify(other));
	process.exit(1);
}
const state = () => page.evaluate(() => {
	const v = document.getElementById("video");
	return [document.getElementById("status").textContent, v && [v.currentTime, v.paused, v.readyState, v.currentSrc.split("/").at(-1), [...v.textTracks].map((t) => t.language + " " + t.mode)], document.getElementById("captions").value, document.activeElement?.id, innerWidth, innerHeight, scrollY, document.visibilityState, document.hasFocus(), globalThis.seen];
});
await attempt("opening a page", () => page.goto(site.url + "course/1/").then(() => sleep(2000)));
await attempt("listening", () => page.evaluate(() => void ((globalThis.seen = []), ["touchstart", "touchend", "pointerdown", "pointerup", "click", "keydown"].forEach((n) => addEventListener(n, (e) => globalThis.seen.push([n, e.target.id || e.target.localName, e.key ?? "", e.isTrusted]), true)))));
picture("1-open");
await attempt("a press", () => page.click("#play"));
for (let i = 0; i < 6; i++) await attempt("the page", () => sleep(1000).then(state));
picture("2-playing");
await attempt("a key", () => page.press("ArrowRight"));
await attempt("the page", () => sleep(500).then(state));
await attempt("Tab", () => page.press("Tab"));
await attempt("the page", () => sleep(500).then(state));
await attempt("a press on a line", () => page.click("#line-3 button"));
await attempt("the page", () => sleep(2000).then(state));
await attempt("a reload", () => page.reload());
await attempt("the page", () => sleep(2000).then(state));
await attempt("the 3D Moon", () => page.click("#open-scene"));
await attempt("its state", () => sleep(2000).then(() => page.evaluate(() => [document.getElementById("scene-status").textContent, document.getElementById("phase").textContent, document.querySelector("canvas")?.width])));
picture("3-scene");
await attempt("a second tab", async () => ((globalThis.q = await context.newPage()), await globalThis.q.goto(site.url), await globalThis.q.title()));
await attempt("back to the first", () => page.title());
await attempt("typing", async () => (await globalThis.q.locator("#query").pressSequentially("moon"), await sleep(1500), globalThis.q.evaluate(() => [document.getElementById("query").value, document.getElementById("count").textContent])));
picture("4-search");
await attempt("closing the tabs", () => context.close());
await attempt("windows", () => browser.call("GET", "/window/handles"));
await browser.close();
site.close();
process.exit(0);
