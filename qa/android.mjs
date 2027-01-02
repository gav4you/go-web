// Drives Chrome in an Android phone that adb can reach, a real one or an
// emulator. A phone runs one browser with one profile at a time, so checks that
// need two at once are left out.
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { NotHere } from "./page.mjs";
import { sleep } from "./server.mjs";

const chrome = "com.android.chrome";
const ask = promisify(execFile);
// A phone can give no answer at all, and neither adb nor Playwright ever stop waiting for
// one. All of this can be asked for twice.
const within = async (seconds, what, start) => {
	for (let last = false; ; last = true) {
		let timer;
		const late = new Promise((_, no) => (timer = setTimeout(() => no(Object.assign(Error(`${what} got no answer from the phone within ${seconds} seconds`), { late: true })), seconds * 1000)));
		try {
			return await Promise.race([start(), late]);
		} catch (e) {
			if (last || !e.late) throw e;
			console.log("once more: " + e.message);
		} finally {
			clearTimeout(timer);
		}
	}
};
const adb = (...args) => within(60, "adb " + args.join(" "), async () => (await ask("adb", args, { timeout: 61000 })).stdout.trim());
let device;
let current; // what holds the browser

/** Connects to the phone. Chrome gets args each time it starts. */
export async function launchAndroid(android, args = []) {
	device ??= (await android.devices())[0];
	if (!device) throw Error("adb finds no phone");
	device.setDefaultTimeout(60000);
	const property = (name) => adb("shell", "getprop", name);
	const emulated = (await property("ro.boot.qemu")) == "1";
	const [, version] = /versionName=(\S+)/.exec(await adb("shell", "dumpsys", "package", chrome));
	return {
		phone: true,
		emulated,
		system: `Android ${await property("ro.build.version.release")}, ${emulated ? "emulated " : ""}${await property("ro.product.model")}`,
		version: () => version,
		browserType: () => ({ name: () => "chromium" }),
		/** Lets the phone open a server that runs on this computer. */
		reach({ origin }) {
			const port = "tcp:" + new URL(origin).port;
			return adb("reverse", port, port);
		},
		async newContext({ viewport, isMobile, hasTouch, ...options } = {}) {
			if (current) throw new NotHere("a phone has one browser");
			const mine = (current = {});
			const free = () => {
				if (current == mine) current = undefined;
			};
			try {
				await adb("shell", "pm", "clear", chrome); // forgets everything
				// Otherwise, Chrome asks for this in a window that takes all taps.
				await adb("shell", "pm", "grant", chrome, "android.permission.POST_NOTIFICATIONS").catch(() => {}); // new in Android 13
				const context = await within(120, "starting Chrome", () => device.launchBrowser({ ...options, hasTouch: true, args }));
				context.on("close", free);
				const open = context.newPage.bind(context);
				context.newPage = async () => {
					const page = await open();
					// There is no mouse. Chrome ignores taps for a moment after it has drawn the
					// page. And while the keyboard is open, only a part of the page can be seen,
					// and Playwright would tap beside the element. That also happens on a page that
					// is wider than the screen, so a script does it there. For quick taps, a page needs touch-action:
					// manipulation. Without it, Chrome waits for a second tap that could mean
					// zooming, and forgets the first one if the second lands elsewhere.
					page.phone = true;
					page.click = async (selector) => {
						await page.evaluate((selector) => document.querySelector(selector)?.contains(document.activeElement) || document.activeElement?.blur(), selector);
						const shown = () => {
							const times = [...performance.getEntriesByType("paint").map((e) => e.startTime), performance.getEntriesByType("navigation")[0].loadEventEnd || Infinity];
							return times.length > 1 && performance.now() - Math.max(...times) > 1000 && visualViewport.height * visualViewport.scale > innerHeight - 1;
						};
						for (const end = performance.now() + 20000; performance.now() < end && !(await page.evaluate(shown)); ) await sleep(50);
						const [width, screen] = await page.evaluate(() => [document.documentElement.scrollWidth, Math.round(visualViewport.width * visualViewport.scale)]);
						if (width > screen) {
							return page.evaluate((selector) => {
								const x = document.querySelector(selector);
								x.focus();
								x.click();
							}, selector);
						}
						return page.tap(selector);
					};
					return page;
				};
				return context;
			} catch (e) {
				free();
				throw e;
			}
		},
		/** Stops a browser that the last check left behind. */
		async reset() {
			if (!current) return;
			await adb("shell", "am", "force-stop", chrome);
			current = undefined;
		},
		async close() {},
	};
}
