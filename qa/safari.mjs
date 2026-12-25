// Drives the real Safari of a Mac, or of an iPhone in Apple's Simulator, through
// its WebDriver, with the few functions of Playwright that the checks use.
// Playwright itself can't: its WebKit is the same engine in another program.
//
// Safari can't run a script before the page's own code, so the test server
// writes such scripts into the pages. It also allows one session at a time. So
// all windows share one browser profile, and checks that need two are left out.
import { execFile, spawn } from "node:child_process";
import http from "node:http";
import { createServer } from "node:net";
import { promisify } from "node:util";
import { sites, sleep } from "./server.mjs";

/** Says why a check can't run in this browser. */
export class NotHere extends Error {}

const keys = { Tab: "\uE004", Enter: "\uE007", Shift: "\uE008", Alt: "\uE00A", Escape: "\uE00C", End: "\uE010", Home: "\uE011", ArrowLeft: "\uE012", ArrowUp: "\uE013", ArrowRight: "\uE014", ArrowDown: "\uE015" };
const element = "element-6066-11e4-a52e-4f735466cecf";

const freePort = () =>
	new Promise((done) => {
		const server = createServer().listen(0, "127.0.0.1", () => {
			const { port } = server.address();
			server.close(() => done(port));
		});
	});

/** Starts the newest iPhone that the Simulator has. */
async function startPhone() {
	const simctl = async (...args) => (await promisify(execFile)("xcrun", ["simctl", ...args], { maxBuffer: 1 << 26 })).stdout;
	const { devices } = JSON.parse(await simctl("list", "devices", "available", "--json"));
	const systems = Object.keys(devices).filter((name) => /\.iOS-/.test(name) && devices[name].some((d) => /^iPhone/.test(d.name)));
	const version = (name) => name.split(".iOS-")[1].replaceAll("-", ".");
	const newest = systems.sort((a, b) => version(a).localeCompare(version(b), "en", { numeric: true })).at(-1);
	const { name, udid } = devices[newest].find((d) => /^iPhone/.test(d.name));
	await simctl("bootstatus", udid, "-b"); // starts it, too
	const set = (domain, key) => simctl("spawn", udid, "defaults", "write", domain, key, "-bool", "true");
	for (const domain of ["com.apple.webinspectord", "com.apple.WebInspector"]) await set(domain, "RemoteAutomationEnabled");
	// The first time, Safari shows a tip that takes every press.
	await set("-g", "com.apple.TipKit.HideAllTips");
	return { system: `iOS ${version(newest)}, simulated ${name}`, udid };
}

let running;

/** Starts Safari, or returns the one that runs. */
export async function launchSafari(name) {
	running ??= name == "iphone" ? startPhone().then(start) : start();
	const browser = await running;
	browser.users++;
	return browser;
}

async function start(phone) {
	const port = await freePort();
	const driver = spawn("safaridriver", ["-p", String(port)], { stdio: "inherit" });
	// Every command has a connection of its own, because the driver may close one
	// that waits to be used again.
	const call = (method, path, body) =>
		new Promise((done, fail) => {
			const request = http.request({ host: "127.0.0.1", port, method, path: "/session" + path, agent: false, headers: { "Content-Type": "application/json" } }, async (answer) => {
				try {
					const parts = [];
					for await (const part of answer) parts.push(part);
					const { value } = JSON.parse(Buffer.concat(parts));
					if (value?.error) throw Error(`Safari: ${value.error}: ${value.message}`);
					done(value);
				} catch (e) {
					fail(e);
				}
			});
			request.on("error", fail);
			request.end(body && JSON.stringify(body));
		});
	const wanted = { browserName: "safari", ...(phone && { platformName: "iOS", "safari:useSimulator": true, "safari:deviceUDID": phone.udid }) };
	let session;
	for (let i = 0; !session; i++) {
		session = await call("POST", "", { capabilities: { alwaysMatch: wanted } }).catch((e) => {
			if (i > 20) throw e;
			return sleep(500);
		});
	}
	const id = "/" + session.sessionId;
	const browser = new Browser((method, path, body) => call(method, id + path, body), session.capabilities.browserVersion);
	if (phone) Object.assign(browser, { phone: true, emulated: true, system: phone.system });
	await browser.call("POST", "/timeouts", { script: 120000 });
	browser.first = browser.current = await browser.call("GET", "/window"); // stays open, so that the session does
	browser.stop = async () => {
		running = undefined;
		await call("DELETE", id).catch(() => {});
		driver.kill();
	};
	return browser;
}

class Browser {
	users = 0;
	constructor(call, version) {
		this.call = call;
		this.version = () => version;
		this.browserType = () => ({ name: () => "safari" });
	}
	/** Makes the next commands go to a window. */
	async use(handle) {
		if (this.current != handle) await this.call("POST", "/window", { handle });
		this.current = handle;
	}
	async newContext({ viewport = {}, isMobile, javaScriptEnabled = true } = {}) {
		if (!this.phone && (isMobile || viewport.width < 600)) throw new NotHere("Safari on a Mac can't act as a phone");
		if (!javaScriptEnabled) throw new NotHere("Safari's driver can't switch JavaScript off");
		return new Context(this, viewport);
	}
	async close() {
		if (--this.users == 0) await this.stop();
	}
}

class Context {
	scripts = [];
	pages = [];
	constructor(browser, viewport) {
		Object.assign(this, { browser, viewport });
	}
	setDefaultTimeout() {}
	setOffline() {
		throw new NotHere("Safari's driver can't take the network away");
	}
	addInitScript(script) {
		this.scripts.push(typeof script == "function" ? `(${script})();` : script);
	}
	async newPage() {
		await this.browser.use(this.browser.first);
		const { handle } = await this.browser.call("POST", "/window/new", { type: this.browser.phone ? "tab" : "window" });
		const page = new Page(this, handle);
		this.pages.push(page);
		const { width = 1100, height = 900 } = this.viewport;
		if (!this.browser.phone) await page.call("POST", "/window/rect", { x: 0, y: 0, width, height: height + 90 }); // with the address bar
		return page;
	}
	async close() {
		for (const page of this.pages) await page.close().catch(() => {});
	}
}

class Page {
	constructor(context, handle) {
		this.handle = handle;
		this.context = () => context;
		this.on = () => {};
		this.keyboard = { press: (key) => this.press(key) };
	}
	/** Sends a command to this window. */
	async call(method, path, body) {
		const { browser } = this.context();
		await browser.use(this.handle);
		return browser.call(method, path, body);
	}
	async goto(url) {
		const { origin, pathname } = new URL(url);
		const site = sites.get(origin);
		if (site) site.inject = this.context().scripts;
		await this.call("POST", "/url", { url });
		return { status: () => site?.log.findLast((e) => e.path == pathname)?.status };
	}
	reload() {
		return this.call("POST", "/refresh", {});
	}
	url() {
		return this.call("GET", "/url");
	}
	title() {
		return this.call("GET", "/title");
	}
	async evaluate(f, arg) {
		// JSON inside of JSON, because a driver doesn't have to accept half characters.
		const script = `const [arg, done] = arguments;
			(async () => (${f})(JSON.parse(arg)))().then((value) => done({ value }), (e) => done({ error: String(e?.message ?? e) }));`;
		const { value, error } = await this.call("POST", "/execute/async", { script, args: [JSON.stringify(arg ?? null)] });
		if (error) throw Error(error);
		return value;
	}
	async waitForFunction(f, arg, { timeout = 15000 } = {}) {
		for (const end = performance.now() + timeout; ; await sleep(40)) {
			const value = await this.evaluate(f, arg).catch((e) => {
				if (!/null is not|undefined is not/.test(e.message)) throw e; // the page is still loading
			});
			if (value) return value;
			if (performance.now() > end) throw Error("Timeout");
		}
	}
	async find(selector) {
		const found = await this.call("POST", "/element", { using: "css selector", value: selector });
		return "/element/" + found[element];
	}
	async click(selector) {
		const press = async () => this.call("POST", (await this.find(selector)) + "/click", {});
		if (!this.context().browser.phone) return press();
		// A slow Simulator loses presses. The page knows whether it got one.
		for (let i = 0; i < 3; i++) {
			const before = await this.evaluate((selector) => {
				document.querySelector(selector).scrollIntoView({ block: "center" });
				if (globalThis.clicks == undefined) addEventListener("click", () => globalThis.clicks++, true);
				return (globalThis.clicks ??= 0);
			}, selector);
			await press();
			for (const end = performance.now() + 3000; performance.now() < end; await sleep(100)) {
				if ((await this.evaluate(() => globalThis.clicks)) != before) return; // or it opened another page
			}
		}
		throw Error("the iPhone doesn't press " + selector);
	}
	/** Presses a key like "a" or "Shift+Tab". */
	async press(key) {
		if (key.endsWith("Tab") && this.context().browser.phone) throw new NotHere("an iPhone has no Tab key");
		const list = key.split("+").map((k) => keys[k] ?? k);
		const actions = [...list.map((value) => ({ type: "keyDown", value })), ...list.reverse().map((value) => ({ type: "keyUp", value }))];
		return this.call("POST", "/actions", { actions: [{ type: "key", id: "keyboard", actions }] });
	}
	set(selector, value, events) {
		return this.evaluate(
			([selector, value, events]) => {
				const e = document.querySelector(selector);
				e.focus();
				e.value = value;
				for (const name of events) e.dispatchEvent(new Event(name, { bubbles: true }));
			},
			[selector, value, events],
		);
	}
	fill(selector, value) {
		return this.set(selector, value, ["input"]);
	}
	selectOption(selector, value) {
		return this.set(selector, value, ["input", "change"]);
	}
	isDisabled(selector) {
		return this.evaluate((selector) => document.querySelector(selector).disabled, selector);
	}
	getAttribute(selector, name) {
		return this.evaluate(([selector, name]) => document.querySelector(selector).getAttribute(name), [selector, name]);
	}
	locator(selector) {
		return {
			textContent: () => this.evaluate((selector) => document.querySelector(selector).textContent, selector),
			getAttribute: (name) => this.getAttribute(selector, name),
			pressSequentially: async (text) => {
				if (this.context().browser.phone) await this.click(selector); // opens the keyboard
				const at = await this.find(selector);
				for (const letter of text) await this.call("POST", at + "/value", { text: letter });
			},
		};
	}
	bringToFront() {
		return this.context().browser.use(this.handle);
	}
	async close() {
		const context = this.context();
		if (!context.pages.includes(this)) return;
		context.pages.splice(context.pages.indexOf(this), 1);
		await this.call("DELETE", "/window");
		context.browser.current = undefined;
	}
}
