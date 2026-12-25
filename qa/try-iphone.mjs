// An experiment: does Safari's driver work with the iPhone Simulator here?
import { execFileSync, spawn } from "node:child_process";
import { writeFileSync } from "node:fs";
import { platform } from "./lib.mjs";
import { serve, sleep } from "./server.mjs";

const run = (program, ...args) => execFileSync(program, args, { encoding: "utf8", maxBuffer: 1 << 26 });
const since = performance.now();
const say = (...x) => console.log(((performance.now() - since) / 1000).toFixed(1) + " s", ...x);
const all = JSON.parse(run("xcrun", "simctl", "list", "devices", "available", "--json")).devices;
for (const [runtime, devices] of Object.entries(all)) say(runtime, devices.map((d) => d.name).join(", "));
const [runtime, phones] = Object.entries(all).map(([r, d]) => [r, d.filter((x) => /^iPhone/.test(x.name))]).filter(([r, d]) => /iOS/.test(r) && d.length).at(-1);
const phone = phones[0];
say("boots", runtime, phone.name, phone.udid);
run("xcrun", "simctl", "boot", phone.udid);
run("xcrun", "simctl", "bootstatus", phone.udid, "-b");
say("booted");
const settings = (...args) => run("xcrun", "simctl", "spawn", phone.udid, "defaults", ...args);
for (const domain of ["com.apple.webinspectord", "com.apple.WebInspector"]) {
	for (const key of ["RemoteAutomationEnabled", "RemoteInspectorEnabled"]) settings("write", domain, key, "-bool", "true");
}
// The first time, Safari shows a tip that takes every press. These switches
// belong to Apple's TipKit.
for (const domain of ["-g", "com.apple.mobilesafari"]) settings("write", domain, "com.apple.TipKit.HideAllTips", "-bool", "true");
const site = await serve({ dir: platform + "/out/repo", base: "/repo/" });
const driver = spawn("safaridriver", ["-p", "4455"], { stdio: "inherit" });
const call = async (method, path, body) => {
	const answer = await fetch("http://127.0.0.1:4455/session" + path, { method, body: body && JSON.stringify(body) });
	const { value } = await answer.json();
	if (value?.error) throw Error(`${value.error}: ${value.message}`);
	return value;
};
let session;
for (let i = 0; !session && i < 4; i++) {
	await sleep(3000);
	session = await call("POST", "", { capabilities: { alwaysMatch: { browserName: "safari", platformName: "iOS", "safari:useSimulator": true, "safari:deviceType": "iPhone", ...(i % 2 ? {} : { "safari:deviceUDID": phone.udid }) } } }).catch((e) => say(String(e), e.cause ?? ""));
}
if (session) {
	say(JSON.stringify(session.capabilities));
	const id = "/" + session.sessionId;
	await call("POST", id + "/url", { url: site.url + "course/1/" });
	const js = (script) => call("POST", id + "/execute/sync", { script: "return " + script, args: [] });
	say(await js("JSON.stringify([innerWidth, innerHeight, devicePixelRatio, navigator.userAgent, document.getElementById('play').disabled])"));
	const picture = async (name) => {
		writeFileSync(`${process.env.RUNNER_TEMP}/${name}-page.png`, Buffer.from(await call("GET", id + "/screenshot"), "base64"));
		run("xcrun", "simctl", "io", phone.udid, "screenshot", `${process.env.RUNNER_TEMP}/${name}-phone.png`);
	};
	const state = () => js("JSON.stringify([globalThis.seen, document.getElementById('status').textContent, document.getElementById('video').currentTime, document.getElementById('video').currentSrc, document.getElementById('play').getBoundingClientRect(), scrollY, document.hasFocus(), document.visibilityState])");
	await js("(globalThis.seen = [], ['touchstart','touchend','pointerdown','pointerup','click'].forEach((n) => addEventListener(n, (e) => seen.push([n, e.target.id || e.target.localName, Math.round(e.clientX), Math.round(e.clientY), e.isTrusted]), true)))");
	await picture("1-open");
	say(await state());
	const button = Object.values(await call("POST", id + "/element", { using: "css selector", value: "#play" }))[0];
	// Nothing arrived. What does Safari know about its tips, and can the Mac's own
	// ways to control programs press the button that closes one?
	const explore = async () => {
		const attempt = (what, f) => {
			try {
				say(what, f());
			} catch (e) {
				say(what, "failed:", String(e.stderr ?? e).slice(0, 500));
			}
		};
		attempt("settings", () => settings("read", "com.apple.mobilesafari").slice(0, 6000));
		attempt("words", () => run("bash", "-c", `strings "$(xcrun simctl get_app_container ${phone.udid} com.apple.mobilesafari app)/MobileSafari" | grep -iE 'tip' | grep -viE 'multip|descriptip' | sort -u | head -80`));
		const script = `with timeout of 60 seconds
			tell application "System Events" to tell process "Simulator"
				set frontmost to true
				set found to ""
				repeat with e in (entire contents of window 1)
					try
						set found to found & (role of e) & " | " & (description of e) & " | " & (item 1 of (position of e as list)) & "," & (item 2 of (position of e as list)) & linefeed
						if description of e is in {"Close", "close", "Dismiss"} then
							click e
							return found & "pressed"
						end if
					end try
				end repeat
				return found
			end tell
		end timeout`;
		attempt("the Mac sees", () => run("osascript", "-e", script).slice(0, 6000));
		await sleep(1500);
		await picture("2-explored");
	};
	const ways = {
		click: () => call("POST", `${id}/element/${button}/click`, {}),
		touch: () => call("POST", id + "/actions", { actions: [{ type: "pointer", id: "finger", parameters: { pointerType: "touch" }, actions: [{ type: "pointerMove", duration: 0, origin: { "element-6066-11e4-a52e-4f735466cecf": button }, x: 0, y: 0 }, { type: "pointerDown", button: 0 }, { type: "pause", duration: 100 }, { type: "pointerUp", button: 0 }] }] }),
		clickAgain: () => call("POST", `${id}/element/${button}/click`, {}),
		script: () => js("document.getElementById('play').click()"),
	};
	for (const [name, way] of Object.entries(ways)) {
		say(name, await way().catch(String));
		for (let i = 0; i < 4; i++) {
			await sleep(1000);
			say(await state());
		}
		await picture("2-" + name);
		if (await js("document.getElementById('status').textContent")) break;
		if (name == "click") await explore();
	}
	for (let i = 0; i < 8; i++) {
		await sleep(1000);
		say(await state());
	}
	await picture("3-end");
	await call("DELETE", id);
}
driver.kill();
site.close();
process.exit(session ? 0 : 1);
