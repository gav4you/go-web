// An experiment: does Safari's driver work with the iPhone Simulator here?
import { execFileSync, spawn } from "node:child_process";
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
for (const domain of ["com.apple.webinspectord", "com.apple.WebInspector"]) {
	for (const key of ["RemoteAutomationEnabled", "RemoteInspectorEnabled"]) run("xcrun", "simctl", "spawn", phone.udid, "defaults", "write", domain, key, "-bool", "true");
}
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
	const button = await call("POST", id + "/element", { using: "css selector", value: "#play" });
	await call("POST", `${id}/element/${Object.values(button)[0]}/click`, {});
	for (let i = 0; i < 10; i++) {
		await sleep(1000);
		say(await js("JSON.stringify([document.getElementById('status').textContent, document.getElementById('video').currentTime, document.getElementById('video').currentSrc])"));
	}
	await call("DELETE", id);
}
driver.kill();
site.close();
process.exit(session ? 0 : 1);
