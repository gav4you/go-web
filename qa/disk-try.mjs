import { mkdtempSync, writeFileSync, readFileSync, cpSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { launchSafari } from "./safari.mjs";
import { sleep } from "./server.mjs";
const html = (extra = "") => `<!doctype html><html><head><script>globalThis.qa = { a: 1 };</script>${extra}</head><body><p id="play">Play</p><p id="goweb-waiting">waiting</p></body></html>`;
const state = (page) => page.evaluate(() => ({ href: location.href, ready: document.readyState, qa: typeof qa, play: document.getElementById("play")?.textContent, length: document.documentElement.outerHTML.length, start: document.documentElement.outerHTML.slice(0, 200), text: document.body?.innerText.slice(0, 200) })).catch((e) => "error: " + e.message);
const browser = await launchSafari();
console.log("safari", browser.version());
const context = await browser.newContext();
for (const top of [process.env.RUNNER_TEMP, "/tmp", process.env.HOME, "/Users/Shared"]) {
	try {
		const folder = mkdtempSync(join(top, "disk-"));
		writeFileSync(join(folder, "page.html"), html());
		writeFileSync(join(folder, "code.js"), "globalThis.ran = true;");
		writeFileSync(join(folder, "script.html"), html('<script type="module" id="goweb-code" src="./code.js" onerror="qa.failed = true"></script>'));
		for (const name of ["page.html", "script.html"]) {
			const page = await context.newPage();
			const url = pathToFileURL(join(folder, name)).href;
			await page.goto(url).then(() => console.log("went to", url), (e) => console.log("goto failed", e.message));
			for (const ms of [0, 1500]) {
				await sleep(ms);
				console.log(ms, JSON.stringify(await state(page)));
			}
			console.log(JSON.stringify(await page.evaluate(() => ({ ran: globalThis.ran, qa: globalThis.qa })).catch((e) => e.message)));
			await page.close();
		}
	} catch (e) {
		console.log(top, e.message);
	}
}
// A file that a person opens.
const folder = mkdtempSync(join("/tmp", "disk-"));
writeFileSync(join(folder, "page.html"), html());
const before = await browser.call("GET", "/window/handles");
console.log(execFileSync("open", ["-a", "Safari", join(folder, "page.html")]).toString());
await sleep(3000);
const after = await browser.call("GET", "/window/handles");
console.log("windows", before.length, after.length);
await context.close();
await browser.close();
process.exit(0);
