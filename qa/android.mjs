// Drives Chrome in an Android phone that adb can reach, a real one or an
// emulator. A phone runs one browser with one profile at a time, so checks that
// need two at once are left out.
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { NotHere } from "./safari.mjs";

const chrome = "com.android.chrome";
const adb = async (...args) => (await promisify(execFile)("adb", args)).stdout.trim();
let device;
let busy = false;

/** Connects to the phone. Chrome gets args each time it starts. */
export async function launchAndroid(android, args = []) {
	device ??= (await android.devices())[0];
	if (!device) throw Error("adb finds no phone");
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
			if (busy) throw new NotHere("a phone has one browser");
			busy = true;
			try {
				await adb("shell", "pm", "clear", chrome); // forgets everything
				const context = await device.launchBrowser({ ...options, hasTouch: true, args });
				context.on("close", () => (busy = false));
				const open = context.newPage.bind(context);
				context.newPage = async () => {
					const page = await open();
					page.click = page.tap; // there is no mouse
					return page;
				};
				return context;
			} catch (e) {
				busy = false;
				throw e;
			}
		},
		async close() {},
	};
}
