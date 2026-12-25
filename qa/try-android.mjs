// An experiment: can Playwright drive Chrome in an emulated Android phone here?
import { execFileSync } from "node:child_process";
import { platform, playwright } from "./lib.mjs";
import { serve, sleep } from "./server.mjs";

const since = performance.now();
const say = (...x) => console.log(((performance.now() - since) / 1000).toFixed(1) + " s", ...x);
const [device] = await playwright._android.devices();
say(device.model(), device.serial(), String(await device.shell("getprop ro.build.version.release")).trim(), String(await device.shell("dumpsys package com.android.chrome | grep versionName")).trim());
const site = await serve({ dir: platform + "/out/repo", base: "/repo/" });
const port = new URL(site.origin).port;
execFileSync("adb", ["reverse", "tcp:" + port, "tcp:" + port]);
const context = await device.launchBrowser();
say("browser", context.browser()?.version());
const page = await context.newPage();
page.on("console", (m) => say("console", m.text()));
await page.goto(site.url + "course/1/");
say(await page.evaluate(() => JSON.stringify([innerWidth, innerHeight, devicePixelRatio, navigator.userAgent, document.getElementById("play").disabled])));
await page.tap("#play").catch((e) => say("tap", e.message.split("\n")[0]).then?.() ?? page.click("#play"));
for (let i = 0; i < 10; i++) {
	await sleep(1000);
	say(await page.evaluate(() => JSON.stringify([document.getElementById("status").textContent, document.getElementById("video").currentTime, document.getElementById("video").currentSrc])));
}
await context.close();
await device.close();
site.close();
