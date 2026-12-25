// Opens an address in an older Chromium or Firefox on Linux, and downloads the browser if it isn't here
// yet. No driver works with all of them, so the page has to do everything itself, and tell its server
// what came out. The browser closes when the input of this program ends.
//
//	node older.mjs chromium-83 http://127.0.0.1:8080/ FOLDER-FOR-BROWSERS
import { spawn, spawnSync } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

// The number is that of the change in Chromium's repository from which the build was made. Google keeps
// builds for some of them, and each of these belongs to the version in front of it.
const chromium = { 83: 756066, 88: 827102, 90: 850002, 92: 884014, 93: 900005, 98: 950341, 111: 1097615 };

const run = (program, ...args) => {
	const { status, error } = spawnSync(program, args, { stdio: "inherit" });
	if (error || status) throw error || Error(`${program} ended with ${status}`);
};

// get returns the program of a browser such as chromium-83 or firefox-91.0. Firefox before 102 also needs
// the library libdbus-glib-1.so.2, and version 78 didn't start here.
const get = (name, folder) => {
	const [kind, version] = name.split("-");
	const fox = kind == "firefox";
	if (!fox && !chromium[version]) throw Error(`there is no build of ${name} in the list`);
	const place = join(folder, name), program = join(place, fox ? "firefox/firefox" : "chrome-linux/chrome");
	if (existsSync(program)) return program;
	mkdirSync(place, { recursive: true });
	const file = join(place, "download");
	run("curl", "-fsSL", "-o", file, fox ? `https://archive.mozilla.org/pub/firefox/releases/${version}/linux-x86_64/en-US/firefox-${version}.tar.bz2` : `https://storage.googleapis.com/chromium-browser-snapshots/Linux_x64/${chromium[version]}/chrome-linux.zip`);
	if (fox) run("tar", "-xjf", file, "-C", place);
	else run("unzip", "-q", file, "-d", place);
	rmSync(file);
	return program;
};

/** Opens the address in the browser, and returns a function that closes it. */
export const older = (name, address, folder) => {
	const program = get(name, folder);
	const profile = mkdtempSync(join(tmpdir(), "older-"));
	const fox = name.startsWith("firefox");
	// Otherwise the first start opens other pages or asks something.
	const settings = { "browser.shell.checkDefaultBrowser": false, "datareporting.policy.dataSubmissionEnabled": false, "toolkit.telemetry.reportingpolicy.firstRun": false, "app.update.enabled": false, "network.proxy.type": 0 };
	if (fox) writeFileSync(join(profile, "user.js"), Object.entries(settings).map(([name, value]) => `user_pref(${JSON.stringify(name)}, ${value});\n`).join(""));
	const args = fox ? ["--headless", "--no-remote", "--profile", profile, address] : ["--headless", "--no-sandbox", "--disable-gpu", "--no-proxy-server", "--no-first-run", "--user-data-dir=" + profile, "--remote-debugging-port=0", address];
	const browser = spawn(program, args, { stdio: "ignore" });
	return async () => {
		const gone = new Promise((yes) => browser.on("exit", yes));
		browser.kill("SIGKILL");
		await gone;
		rmSync(profile, { recursive: true, force: true, maxRetries: 10 });
	};
};

if (process.argv[1] == fileURLToPath(import.meta.url)) {
	const close = older(...process.argv.slice(2, 5));
	process.stdin.resume().on("end", async () => { await close(); process.exit(); });
}
