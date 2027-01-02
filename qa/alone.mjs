// Runs the checks in a browser that has no driver, such as a version of years ago.
// The browser starts with a page of this program, the desk. The desk opens the
// windows for the checks, and passes on what this program asks for. A script that
// the test server writes into each page does it there, and answers the desk.
//
// So nobody really presses a button or a key: the script sends the events, and
// does what a browser does then. Checks that need more are left out.
import { spawn } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { rm } from "node:fs/promises";
import http from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { NotHere, Page } from "./page.mjs";
import { sites, sleep } from "./server.mjs";

// These two run in the browser. They only use JavaScript that is older than what
// Go Web needs, because a page also has to say something in a browser that is too
// old.
const atDesk = () => {
	const windows = {};
	let last = Promise.resolve(); // so that news arrive in their order
	const tell = (news) => (last = last.then(() => fetch("tell", { method: "POST", body: JSON.stringify(news) })));
	tell({ agent: navigator.userAgent });
	addEventListener("message", (e) => {
		for (const name of Object.keys(windows)) if (windows[name] == e.source) tell(Object.assign({ window: name }, JSON.parse(e.data)));
	});
	const acts = {
		open: (x) => {
			windows[x.window] = window.open("about:blank", "", x.features);
			if (!windows[x.window]) tell({ window: x.window, blocked: true });
		},
		go: (x) => (windows[x.window].location.href = x.url),
		run: (x) => windows[x.window].postMessage(x.text, "*"),
		close: (x) => windows[x.window].close(),
	};
	const work = () =>
		fetch("next")
			.then((r) => r.json())
			.then((list) => (list.forEach((x) => acts[x.act](x)), work()));
	work();
};
const byHand = () => {
	let field; // that someone writes into
	let before; // what was in it
	const changed = () => {
		if (field && field.value != before) field.dispatchEvent(new CustomEvent("change", { bubbles: true }));
	};
	// Only some browsers know that someone wrote into a field, and tell so themselves.
	addEventListener("change", (e) => e.isTrusted && e.target == field && e.stopImmediatePropagation(), true);

	const go = (to) => {
		if (to == document.activeElement) return;
		changed();
		if (to) to.focus();
		else if (document.activeElement) document.activeElement.blur();
		field = undefined;
	};
	/** Puts a text where the cursor is or in place of everything, or takes the letter
	 * before the cursor out. */
	const write = (e, text, all) => {
		if (field != e) before = e.value;
		field = e;
		if (document.execCommand(text ? "insertText" : "delete", false, text)) return;
		// Firefox before 89 can't do that in a field.
		if (e.selectionStart == null) {
			const next = all ? text : text ? e.value + text : e.value.slice(0, -1);
			e.value = next;
			if (e.value != next) return `a script can't write "${next}" into a field for a ${e.type}`;
		} else {
			if (!text && e.selectionStart == e.selectionEnd) e.setSelectionRange(Math.max(0, e.selectionStart - 1), e.selectionEnd);
			e.setRangeText(text, e.selectionStart, e.selectionEnd, "end");
		}
		e.dispatchEvent(new InputEvent("input", { inputType: text ? "insertText" : "deleteContentBackward", data: text || null, bubbles: true, composed: true }));
	};
	const press = (e) => {
		if (e.click) e.click();
		else e.dispatchEvent(new MouseEvent("click", { bubbles: true, cancelable: true, composed: true }));
	};
	const writes = (e) => e.localName == "textarea" || (e.localName == "input" && !/^(checkbox|radio|range|button|submit|reset|file|color|image)$/.test(e.type));
	const place = (e, by) => {
		if (e.selectionStart != null) e.setSelectionRange(Math.max(0, by(e)), Math.max(0, by(e)));
	};
	const moves = { Home: () => 0, End: (e) => e.value.length, ArrowLeft: (e) => e.selectionStart - 1, ArrowRight: (e) => e.selectionEnd + 1 };
	const group = (e) => Array.from(document.querySelectorAll("input[type=radio]")).filter((x) => x.name == e.name && x.form == e.form);
	/** What a browser does with a key that the page leaves to it. */
	const does = (e, key) => {
		const text = key == "Backspace" ? "" : key == "Enter" && e.localName == "textarea" ? "\n" : key;
		if (writes(e) && text.length < 2) return write(e, text);
		if (writes(e) && moves[key]) return place(e, moves[key]);
		if (e.type == "radio" && /^Arrow/.test(key)) {
			const all = group(e);
			const next = all[(all.indexOf(e) + (/Left|Up/.test(key) ? all.length - 1 : 1)) % all.length];
			next.focus();
			next.click();
		} else if (key == "Enter" && writes(e) && e.form) {
			changed();
			before = e.value;
			const send = Array.from(document.querySelectorAll("button, input")).find((x) => x.form == e.form && x.type == "submit");
			if (send) send.click();
			else e.form.requestSubmit();
		} else if (key == "Enter" ? e.localName == "button" || e.href : key == " " && /^(button|submit|reset|checkbox|radio)$/.test(e.type)) {
			e.click();
		}
	};
	window.byHand = {
		focus: (selector) => go(document.querySelector(selector)),
		fill(selector, text) {
			const e = document.querySelector(selector);
			go(e);
			e.select();
			if (text || e.value) return write(e, text, true);
		},
		/** Clicks into the middle of an element, if that is possible. */
		click(selector) {
			const e = document.querySelector(selector);
			if (!e || !e.getClientRects().length || e.disabled) return false;
			e.scrollIntoView({ block: "center" });
			const { left, top, width, height } = e.getClientRects()[0]; // a link can take several lines
			const at = document.elementFromPoint(left + width / 2, top + height / 2);
			if (!e.contains(at)) return false;
			let to = at;
			while (to && !(to.tabIndex >= 0 || to.contentEditable == "true")) to = to.parentElement;
			go(to);
			press(at);
			return true;
		},
		/** Presses a key, such as "a" or "Shift+a". */
		press(keys) {
			const held = keys.split("+");
			const key = held.pop();
			const state = { shiftKey: held.includes("Shift"), ctrlKey: held.includes("Control"), altKey: held.includes("Alt"), metaKey: held.includes("Meta") };
			const send = (type, key) => (document.activeElement || document.body).dispatchEvent(new KeyboardEvent(type, Object.assign({ key, bubbles: true, cancelable: true, composed: true }, state)));
			held.forEach((key) => send("keydown", key));
			const e = document.activeElement || document.body;
			const why = send("keydown", key) && (!held.length || (held[0] == "Shift" && key.length == 1)) ? does(e, key) : undefined;
			send("keyup", key);
			held.reverse().forEach((key) => send("keyup", key));
			return why;
		},
		/** Puts the cursor to the end of a field. */
		end(selector) {
			const e = document.querySelector(selector);
			go(e);
			place(e, moves.End);
		},
	};
};
const inPage = () => {
	const desk = window.opener;
	if (!desk) return;
	const page = Math.random();
	const tell = (news) => {
		// An old library can change how lists are written, see library.mjs.
		const { toJSON } = Array.prototype;
		delete Array.prototype.toJSON;
		const text = JSON.stringify(Object.assign({ page }, news));
		if (toJSON) Array.prototype.toJSON = toJSON;
		desk.postMessage(text, "*");
	};
	addEventListener("message", (e) => {
		if (e.source != desk) return;
		e.stopImmediatePropagation();
		const { call, f, arg } = JSON.parse(e.data);
		new Promise((done) => done((0, eval)(`(${f})`)(arg))).then(
			(value) => tell({ call, value }),
			(error) => tell({ call, error: String((error && error.message) || error) }),
		);
	});
	tell({ state: "here" });
	addEventListener("load", () => Promise.resolve().then(() => tell({ state: "loaded" })));
	addEventListener("pageshow", (e) => e.persisted && tell({ state: "loaded" }));
};

const desks = new Map();
let address;

/** Starts the server of the desks, once. */
const serveDesks = () =>
	(address ??= new Promise((done) => {
		const server = http.createServer(async (request, response) => {
			const [, id, what] = request.url.split("/");
			const desk = desks.get(id);
			const parts = [];
			for await (const part of request) parts.push(part);
			if (!desk) return response.writeHead(404).end();
			if (what == "next") return desk.waits(response);
			if (what == "tell") desk.hear(JSON.parse(Buffer.concat(parts)));
			response.setHeader("Content-Type", "text/html; charset=utf-8");
			response.end(what ? "" : `<!doctype html><title>The checks of Go Web</title><script>(${atDesk})()</script>`);
		});
		server.listen(0, "127.0.0.1", () => done(`http://127.0.0.1:${server.address().port}/`));
		server.unref();
	}));

// Otherwise an old Firefox turns into the newest one within minutes.
const firefoxSettings = {
	"app.update.auto": false,
	"app.update.lastUpdateTime.background-update-timer": Math.floor(Date.now() / 1000),
	"app.update.staging.enabled": false,
	"browser.shell.checkDefaultBrowser": false,
	"datareporting.policy.dataSubmissionEnabled": false,
	"dom.disable_open_during_load": false, // lets the desk open windows
	"media.autoplay.blocking_policy": 0,
	"media.autoplay.default": 0,
	"network.proxy.type": 0,
	"network.http.phishy-userpass-length": 255, // old versions ask whether a name in the address is right
	"toolkit.telemetry.reportingpolicy.firstRun": false,
};

const running = new Map();

/** Starts a screen that nobody sees, if Xvfb is installed. On a screen of its own,
 * the window of a browser has the focus, as it has for a visitor, and old versions
 * of Firefox can draw in 3D. */
const screen = () =>
	new Promise((done, fail) => {
		const child = spawn("Xvfb", ["-displayfd", "3", "-screen", "0", "1600x1200x24", "-nolisten", "tcp"], { stdio: ["ignore", "ignore", "ignore", "pipe"] });
		const kill = () => child.kill();
		let name = "";
		child.on("error", () => done()).on("exit", () => (running.delete(child), fail(Error("Xvfb didn't start"))));
		child.stdio[3].on("data", (text) => (name += text)).on("end", () => name && done({ name: ":" + name.trim(), kill }));
		running.set(child, kill);
	});

/** Starts the program with a profile and a screen of its own, and returns how to
 * stop it. */
const start = async (program, { args = [], firefoxUserPrefs }, { width, height, zone, scale }, url) => {
	const profile = mkdtempSync(join(tmpdir(), "alone-"));
	const own = await screen();
	const hidden = own ? [] : ["--headless"];
	if (firefoxUserPrefs) {
		const settings = Object.entries({ ...firefoxSettings, ...firefoxUserPrefs, "layout.css.devPixelsPerPx": `"${scale}"` });
		writeFileSync(join(profile, "user.js"), settings.map(([name, value]) => `user_pref(${JSON.stringify(name)}, ${value});\n`).join(""));
		args = [...hidden, "--no-remote", "--profile", profile];
	} else {
		// Without the port, Chromium's old kind of "headless" ends with the first page.
		args = [...hidden, "--remote-debugging-port=0", "--no-sandbox", "--no-first-run", "--no-proxy-server", "--disable-background-networking", "--disable-popup-blocking", "--autoplay-policy=no-user-gesture-required", "--mute-audio", `--window-size=${width},${height}`, `--force-device-scale-factor=${scale}`, "--user-data-dir=" + profile, ...args];
	}
	// In a group of its own, all processes of a browser can be stopped at once.
	// The sandboxes of old versions of Firefox don't know today's Linux.
	const env = { ...process.env, DISPLAY: own?.name, MOZ_DISABLE_CONTENT_SANDBOX: "1", MOZ_DISABLE_RDD_SANDBOX: "1", MOZ_DISABLE_GMP_SANDBOX: "1" };
	if (zone) env.TZ = zone; // Windows doesn't look at it
	const child = spawn(program, [...args, url], { stdio: "ignore", detached: true, env });
	const gone = new Promise((done) => child.on("exit", done).on("error", done));
	const kill = () => child.exitCode == null && child.pid && process.kill(-child.pid, "SIGKILL");
	running.set(child, kill);
	gone.then(() => running.delete(child));
	return async () => {
		kill();
		await gone;
		own?.kill();
		await rm(profile, { recursive: true, force: true, maxRetries: 20, retryDelay: 100 });
	};
};

/** Returns a browser that starts the program once for every profile. */
export async function launchAlone(program, name, options) {
	// None of them stays when this program is stopped.
	process.once("exit", () => running.forEach((kill) => kill()));
	for (const signal of ["SIGINT", "SIGTERM"]) process.once(signal, () => process.exit(1));
	const browser = {
		version: () => browser.agent.match(/(?:Chrome|Firefox|Version)\/(\S+)/)?.[1] ?? browser.agent,
		browserType: () => ({ name: () => name }),
		async newContext({ viewport = {}, isMobile, hasTouch, javaScriptEnabled = true, timezoneId, deviceScaleFactor } = {}) {
			if (isMobile || hasTouch) throw new NotHere("a browser without a driver can't act as a phone");
			if (!javaScriptEnabled) throw new NotHere("without JavaScript, nobody can tell this browser what to do");
			const context = new Context(viewport, timezoneId, deviceScaleFactor);
			await context.start(program, options);
			if (browser.agent && context.agent != browser.agent) {
				await context.close();
				throw Error(`the browser is another one now: ${context.agent} instead of ${browser.agent}`);
			}
			return context;
		},
		async close() {},
	};
	const first = await browser.newContext();
	browser.agent = first.agent;
	await first.close();
	return browser;
}

let count = 0;

class Context {
	id = String(++count);
	scripts = [];
	windows = new Map();
	commands = [];
	constructor({ width = 1100, height = 900 }, zone, scale = 1) {
		this.size = { width, height, zone, scale };
	}
	async start(program, options) {
		desks.set(this.id, this);
		this.stop = await start(program, options, this.size, `${await serveDesks()}${this.id}/`);
		for (const end = performance.now() + 60000; !this.agent; await sleep(5)) {
			if (performance.now() < end) continue;
			await this.close();
			throw Error("the browser didn't open its first page in 60 seconds");
		}
	}
	/** Asks the desk to do something. */
	ask(command) {
		this.commands.push(command);
		this.answer();
	}
	/** Keeps the desk's request open until there is something to do. */
	waits(response) {
		this.open = response;
		this.answer();
	}
	answer() {
		if (!this.open || !this.commands.length) return;
		this.open.end(JSON.stringify(this.commands.splice(0)));
		this.open = undefined;
	}
	hear({ agent, window, ...news }) {
		if (agent) this.agent = agent;
		else this.windows.get(window)?.hear(news);
	}
	setDefaultTimeout() {}
	setDefaultNavigationTimeout() {}
	setOffline() {
		throw new NotHere("nobody can take the network away from a browser without a driver");
	}
	addInitScript(script) {
		this.scripts.push(typeof script == "function" ? `(${script})();` : script);
	}
	async newPage() {
		const name = String(this.windows.size + 1);
		const page = new Window(this, name);
		this.windows.set(name, page);
		this.ask({ act: "open", window: name, features: `width=${this.size.width},height=${this.size.height}` });
		return page;
	}
	async close() {
		desks.delete(this.id);
		for (const page of this.windows.values()) page.left("the browser was closed");
		await this.stop();
	}
}

class Window extends Page {
	calls = new Map(); // what the page hasn't answered yet
	visits = []; // the pages that were here, with their state
	constructor(context, name) {
		super(context);
		this.name = name;
	}
	ask(command) {
		this.context().ask({ window: this.name, ...command });
	}
	hear({ page, state, call, value, error, blocked }) {
		if (blocked) this.blocked = true;
		if (state == "here") this.left("the page was left");
		if (state) this.state = { page, state };
		if (!this.calls.has(call)) return;
		const [done, fail] = this.calls.get(call);
		this.calls.delete(call);
		if (error == undefined) done(value);
		else fail(Error(error));
	}
	/** Ends all calls that nobody will answer any more. */
	left(why) {
		for (const [, fail] of this.calls.values()) fail(Error(why));
		this.calls.clear();
	}
	async evaluate(f, arg = null) {
		if (!this.state) throw Error("nothing has been opened in this window that could answer");
		const call = String(++count);
		const answer = new Promise((done, fail) => this.calls.set(call, [done, fail]));
		this.ask({ act: "run", text: JSON.stringify({ call, f: String(f), arg }) });
		return answer;
	}
	/** Does something that leads to another page, and waits for it. */
	async leads(act, until = "loaded") {
		const before = this.state?.page;
		act();
		for (const end = performance.now() + 60000; ; await sleep(5)) {
			const { page, state } = this.state ?? {};
			if (page != before && (state == "loaded" || state == until)) return;
			if (this.blocked) throw Error("the browser didn't let the desk open a window");
			if (performance.now() > end) throw Error("Timeout: the page didn't open in 60 seconds");
		}
	}
	async goto(url, { waitUntil } = {}) {
		const { origin, pathname } = new URL(url);
		const site = sites.get(origin);
		site.inject = [`(${byHand})();(${inPage})();`, ...this.context().scripts];
		site.evaluates = true;
		await this.leads(() => this.ask({ act: "go", url }), waitUntil == "commit" ? "here" : "loaded");
		return { status: () => site.log.findLast((e) => e.path == pathname)?.status };
	}
	reload() {
		return this.leads(() => this.evaluate(() => location.reload()).catch(() => {}));
	}
	goBack() {
		return this.leads(() => this.evaluate(() => history.back()).catch(() => {}));
	}
	url() {
		return this.evaluate(() => location.href);
	}
	title() {
		return this.evaluate(() => document.title);
	}
	focus(selector) {
		return this.evaluate((selector) => byHand.focus(selector), selector);
	}
	async fill(selector, text) {
		this.can(await this.evaluate(([selector, text]) => byHand.fill(selector, text), [selector, text]));
	}
	async selectOption(selector, value) {
		await this.focus(selector);
		return super.selectOption(selector, value);
	}
	/** Clicks as soon as that is possible. */
	async click(selector) {
		for (const end = performance.now() + 60000; ; await sleep(40)) {
			try {
				if (await this.evaluate((selector) => byHand.click(selector), selector)) return;
			} catch (e) {
				if (e.message == "the page was left") return; // that is what the click did
				throw e;
			}
			if (performance.now() > end) throw Error("Timeout: nobody could click " + selector);
		}
	}
	async press(key) {
		if (/Tab$/.test(key)) throw new NotHere("without a driver, nobody can press Tab");
		this.can(await this.evaluate((key) => byHand.press(key), key));
	}
	async type(selector, text) {
		await this.evaluate((selector) => byHand.end(selector), selector);
		for (const letter of text) await this.press(letter);
	}
	can(why) {
		if (why) throw new NotHere(why);
	}
	async bringToFront() {}
	async close() {
		this.ask({ act: "close" });
		this.left("the page was closed");
	}
}
