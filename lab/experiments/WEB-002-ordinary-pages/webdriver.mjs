// Drives Firefox and Safari with Node.js alone, over the protocol that the W3C made for it. Each has a
// driver of its own: geckodriver, and safaridriver on a Mac. Presses are real ones for the page. A browser
// has one session, and its tabs take turns at the front.
import { spawn, spawnSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import http from "node:http";
import { createServer } from "node:net";
import { basename, delimiter, join } from "node:path";
import { Missing, noAnswer, NotHere, sleep, zone } from "./chrome.mjs";

const keys = { Tab: "\uE004", Enter: "\uE007", Escape: "\uE00C", ArrowLeft: "\uE012", ArrowUp: "\uE013", ArrowRight: "\uE014", ArrowDown: "\uE015" };
const buttons = { left: 0, middle: 1, right: 2 };
const element = "element-6066-11e4-a52e-4f735466cecf";

const freePort = () =>
	new Promise((done) => {
		const server = createServer().listen(0, "127.0.0.1", () => {
			const { port } = server.address();
			server.close(() => done(port));
		});
	});

const browsers = {
	firefox: {
		driver: () => {
			const file = process.platform == "win32" ? "geckodriver.exe" : "geckodriver";
			const folder = [process.env.GECKOWEBDRIVER, ...(process.env.PATH || "").split(delimiter)].find((f) => f && existsSync(join(f, file)));
			if (!folder) throw new Missing("Firefox needs geckodriver in one of the folders of PATH");
			return [join(folder, file), "--log", "fatal", "--port"];
		},
		wants: (path, memory, prefs) => ({
			browserName: "firefox",
			pageLoadStrategy: "none", // otherwise nothing can look at a page that never ends
			"moz:firefoxOptions": {
				...(path ? { binary: path } : {}),
				args: ["-headless"],
				// The driver switches off some of what Firefox does for a visitor.
				prefs: { "dom.disable_beforeunload": false, "security.fileuri.strict_origin_policy": true, "network.proxy.type": 0, ...(memory ? {} : { "browser.sessionhistory.max_total_viewers": 0 }), ...prefs },
			},
		}),
	},
	safari: {
		driver: () => {
			if (process.platform != "darwin") throw new Missing("Safari needs a Mac");
			if (process.env.CI) spawnSync("sudo", ["-n", "safaridriver", "--enable"]); // elsewhere, a person decides that
			return ["safaridriver", "-p"];
		},
		wants: () => ({ browserName: "safari", pageLoadStrategy: "none" }),
	},
};

/** Starts Firefox or Safari. Without memory, a page in Firefox starts again after Back. prefs are settings of Firefox. */
export const webdriver = async (name, path, { memory = true, prefs = {} } = {}) => {
	const { driver, wants } = browsers[name];
	const [program, ...args] = driver();
	const port = await freePort();
	const process_ = spawn(program, [...args, String(port)], { stdio: "ignore", env: { ...process.env, ...zone } });
	let last = "nothing";
	process.on("exit", (code) => { // also when this program fails
		process_.kill();
		if (code == noAnswer) console.error("The last command to the browser's driver was " + last);
	});
	// Every command has a connection of its own, because Safari's driver closes those that wait.
	const call = (method, path, body) =>
		new Promise((done, fail) => {
			last = `${method} ${path} ${JSON.stringify(body)?.slice(0, 300) ?? ""}`;
			const request = http.request({ host: "127.0.0.1", port, method, path: "/session" + path, agent: false, headers: { "Content-Type": "application/json" } }, async (answer) => {
				try {
					const parts = [];
					for await (const part of answer) parts.push(part);
					const { value } = JSON.parse(Buffer.concat(parts));
					if (value?.error) throw Error(`${value.error}: ${value.message}`);
					done(value);
				} catch (e) {
					fail(e);
				}
			});
			request.on("error", fail);
			request.end(body && JSON.stringify(body));
		});
	let session;
	for (let i = 0; !session; i++) {
		session = await call("POST", "", { capabilities: { alwaysMatch: wants(path, memory, prefs) } }).catch((e) => {
			if (/binary/i.test(e.message)) throw new Missing("geckodriver doesn't find Firefox. Name it with -program");
			if (i == 20) throw e;
			return sleep(500);
		});
	}
	const id = "/" + session.sessionId;
	const send = (method, path, body) => call(method, id + path, body);
	await send("POST", "/timeouts", { script: 20000 });
	const first = await send("GET", "/window"); // stays open, so that the session does
	let front = first;
	const use = async (handle) => {
		if (front != handle) await send("POST", "/window", { handle });
		front = handle;
	};

	const tab = async (url) => {
		await use(first);
		const { handle } = await send("POST", "/window/new", { type: "tab" });
		const command = async (method, path, body) => (await use(handle), send(method, path, body));
		const act = (type, id, list, more) => command("POST", "/actions", { actions: [{ type, id, ...more, actions: list }] });
		const find = (id) => command("POST", "/element", { using: "css selector", value: "#" + id });
		let seen; // the address when somebody asked for something the last time
		// These do the same as the functions in chrome.mjs.
		const t = {
			run: async (expression) => {
				const said = await command("POST", "/execute/async", {
					script: `const done = arguments[0];
						(async () => (${expression}))().then((value) => done({ value: JSON.stringify(value) }), (e) => done({ error: String(e) }));`,
					args: [],
				});
				if (!said) throw Error("the page went away meanwhile");
				const { value, error } = said;
				return error ? "error: " + error : value === undefined || value === null ? undefined : JSON.parse(value);
			},
			// now gives a value that is there at once. The page can go away right after that, and Safari's driver would
			// wait forever for a promise of a page that is gone. While a page returns from Safari's memory, its driver
			// doesn't answer a script either, and nothing that comes later. But it knows when the address changes.
			now: async (expression) => {
				if (name == "safari") {
					const address = await command("GET", "/url");
					if (address != seen) await sleep(200);
					seen = address;
				}
				const value = await command("POST", "/execute/sync", { script: `return JSON.stringify(${expression});`, args: [] });
				return typeof value == "string" ? JSON.parse(value) : undefined;
			},
			until: async (expression, ms = 3000) => {
				for (const end = Date.now() + ms; Date.now() < end; await sleep(20)) if ((await t.now(expression).catch(() => {})) === true) return true;
				return false;
			},
			text: (id) => t.run(`document.getElementById(${JSON.stringify(id)})?.textContent`),
			start: (address) => t.run(`setTimeout(() => { location.href = ${JSON.stringify(address)}; }, 0)`),
			go: async (address) => {
				await t.run("window.before = true").catch(() => {});
				await command("POST", "/url", { url: address });
				await t.until("!window.before && document.readyState == 'complete' && location.href != 'about:blank'", 10000);
				if (await t.run("location.protocol == 'safari-resource:'")) throw new NotHere("Safari's driver can't open a file");
				await sleep(50); // modules run just after that
			},
			front: () => use(handle),
			far: name == "safari" ? 3 : 1, // it keeps the last two pages in its memory
			place: async (id, x, y) => {
				const r = await t.run(`(() => { const e = document.getElementById(${JSON.stringify(id)}); e.scrollIntoView({ block: "nearest" }); const r = e.getBoundingClientRect(); return [r.x, r.y, r.width, r.height]; })()`);
				return { x: Math.round(r[0] + (x ?? r[2] / 2)), y: Math.round(r[1] + (y ?? r[3] / 2)) };
			},
			click: async (id, { x, y, button = "left", count = 1 } = {}) => {
				// In a frame, Safari's driver counts from the corner of the window, but it finds the middle of an element.
				const at = await t.place(id, x, y), middle = x === undefined && { x: 0, y: 0, origin: await find(id) };
				const list = [{ type: "pointerMove", duration: 0, ...(middle || at) }];
				for (let i = 0; i < count; i++) list.push({ type: "pointerDown", button: buttons[button] }, { type: "pointerUp", button: buttons[button] });
				await act("pointer", "mouse", list, { parameters: { pointerType: "mouse" } });
				await sleep(20);
			},
			// These drivers can't drag, so this only imitates it: the browser lets a card go where the page has
			// said no to what the browser does by itself.
			drag: (from, to) =>
				t.run(`(() => {
					const from = document.getElementById(${JSON.stringify(from)}), to = document.getElementById(${JSON.stringify(to)}), dataTransfer = new DataTransfer();
					const say = (e, type) => !e.dispatchEvent(new DragEvent(type, { bubbles: true, cancelable: true, dataTransfer }));
					say(from, "dragstart"); say(to, "dragenter"); if (say(to, "dragover")) say(to, "drop"); say(from, "dragend");
				})()`),
			press: async (key) => {
				const value = keys[key] || key;
				await act("key", "keyboard", [{ type: "keyDown", value }, { type: "keyUp", value }]);
				await sleep(20);
			},
			chord: async (key) => {
				await act("key", "keyboard", [{ type: "keyDown", value: "\uE009" }, { type: "keyDown", value: key }, { type: "keyUp", value: key }, { type: "keyUp", value: "\uE009" }]);
				await sleep(20);
			},
			// Safari can lose the first letters when they come right after the click on a field.
			type: async (text) => {
				if (name == "safari" && (await t.until("document.activeElement != document.body", 1000))) await sleep(100);
				for (const letter of text) await t.press(letter);
			},
			fill: async (id, text) => {
				await t.run(`(() => { const f = document.getElementById(${JSON.stringify(id)}); f.focus(); f.select(); })()`);
				await (text ? t.type(text) : t.run("document.execCommand('delete')"));
			},
			// Safari doesn't let a page read a file that its driver has chosen, so there the page gets a copy.
			choose: async (id, file) => {
				if (name != "safari") return command("POST", `/element/${(await find(id))[element]}/value`, { text: file });
				await t.run(`(() => {
					const field = document.getElementById(${JSON.stringify(id)}), all = new DataTransfer();
					all.items.add(new File([${JSON.stringify(readFileSync(file, "utf8"))}], ${JSON.stringify(basename(file))}, { type: "text/plain" }));
					field.files = all.files;
					for (const type of ["input", "change"]) field.dispatchEvent(new Event(type, { bubbles: true }));
				})()`);
			},
			resize: (width, height) => command("POST", "/window/rect", { width, height }),
			// These drivers answer the browser's question themselves, so the page notes whether it was asked.
			leave: async (address) => {
				await t.run(`addEventListener("beforeunload", (e) => { sessionStorage.asks = e.defaultPrevented || !!e.returnValue; })`);
				await t.start(address);
				await sleep(200);
				await command("POST", "/alert/accept", {}).catch(() => {});
				await t.until(`location.href == ${JSON.stringify(address)}`);
				return (await t.run("sessionStorage.asks")) === "true";
			},
			inFrame: async (f) => {
				await command("POST", "/frame", { id: 0 });
				try {
					return await f(t);
				} finally {
					await command("POST", "/frame/parent", {});
				}
			},
			// These drivers can't type Japanese, so this only imitates it. In Safari the key comes after the
			// word has ended, and only its number 229 shows that it belongs to the word.
			compose: (text, key) =>
				t.run(`(() => {
					const field = document.activeElement, safari = ${name == "safari"};
					const say = (Kind, type, more) => field.dispatchEvent(new Kind(type, { bubbles: true, cancelable: true, ...more }));
					const press = () => say(KeyboardEvent, "keydown", { key: ${JSON.stringify(key)}, keyCode: 229, isComposing: !safari });
					say(CompositionEvent, "compositionstart");
					field.value += ${JSON.stringify(text)};
					say(InputEvent, "input", { inputType: "insertCompositionText", isComposing: true });
					if (!safari) press();
					say(CompositionEvent, "compositionend", { data: ${JSON.stringify(text)} });
					if (safari) press();
				})()`),
			autofill: () => { throw new NotHere("its driver can't fill in an address"); },
			memory: () => { throw new NotHere("it doesn't say how much memory a page uses"); },
			close: async () => {
				await use(handle);
				await send("DELETE", "/window");
				front = undefined;
				await use(first);
			},
		};
		await t.resize(1000, 900);
		if (url) await t.go(url);
		return t;
	};
	return {
		tab,
		// install adds an extension to Firefox, from its file.
		install: (path) => send("POST", "/moz/addon/install", { path, temporary: true }),
		name: `${name[0].toUpperCase()}${name.slice(1)} ${session.capabilities.browserVersion}`,
		close: async () => {
			await call("DELETE", id).catch(() => {});
			process_.kill();
		},
	};
};
