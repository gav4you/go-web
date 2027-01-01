// Drives Chrome with Node.js alone, over the protocol of its developer tools. Presses of the mouse and
// of keys are real ones for the page, and tabs go to the background as they do for a visitor.
import { spawn } from "node:child_process";
import { existsSync, mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

export const sleep = (ms) => new Promise((yes) => setTimeout(yes, ms));

/** Says why something can't be tried in this browser. */
export class NotHere extends Error {}

/** Says that this computer doesn't have the browser. */
export class Missing extends Error {}

/** A test ends with this number when the browser doesn't answer any more. */
export const noAnswer = 4;

/** The browser gets a clock that is 5 hours and 30 minutes before UTC. Safari only takes the computer's. */
export const zone = { TZ: "Asia/Kolkata" };

const programs = {
	darwin: ["/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"],
	win32: ["C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe", "C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe"],
	linux: ["/usr/bin/google-chrome", "/usr/bin/chromium", "/usr/bin/chromium-browser", "/opt/pw-browsers/chromium"],
}[process.platform];

// Keys that aren't letters or digits: their number, and the text that they type.
const keys = { Enter: [13, "\r"], Escape: [27], Tab: [9], ArrowLeft: [37], ArrowUp: [38], ArrowRight: [39], ArrowDown: [40] };

/**
 * Starts Chrome. Without memory, a page starts again after Back. With apart, what this program runs in a page
 * has functions of its own, so that it doesn't meet those that the page's scripts have changed.
 */
export const chrome = async (path, { memory = true, apart = false } = {}) => {
	path ||= programs.find((p) => existsSync(p));
	if (!path) throw new Missing("Chrome isn't installed where it usually is. Name it with -program");
	const profile = mkdtempSync(join(tmpdir(), "WEB-002-"));
	const flags = ["--headless=new", "--no-sandbox", "--no-first-run", "--no-default-browser-check", "--no-proxy-server", "--window-size=1000,800", "--remote-debugging-port=0", "--user-data-dir=" + profile];
	if (!memory) flags.push("--disable-features=BackForwardCache");
	const process_ = spawn(path, [...flags, "about:blank"], { stdio: "ignore", env: { ...process.env, ...zone } });
	process.on("exit", () => process_.kill()); // also when this program fails
	const file = join(profile, "DevToolsActivePort");
	let port, address;
	for (let i = 0; !address; i++) {
		if (i == 300) throw Error("Chrome doesn't start");
		await sleep(100);
		if (existsSync(file)) [port, address] = readFileSync(file, "utf8").split("\n");
	}
	const socket = new WebSocket(`ws://127.0.0.1:${port}${address}`);
	await new Promise((yes, no) => { socket.onopen = yes; socket.onerror = no; });
	let last = 0;
	const replies = new Map();
	const tabs = new Map();
	socket.onmessage = ({ data }) => {
		const m = JSON.parse(data);
		if (m.id) replies.get(m.id)(m);
		else tabs.get(m.sessionId)?.(m);
	};
	const command = (sessionId, method, params = {}) =>
		new Promise((yes) => {
			replies.set(++last, (m) => yes(m.result || { failed: m.error.message }));
			socket.send(JSON.stringify({ id: last, method, params, sessionId }));
		});

	const tab = async (url) => {
		const { targetId } = await command(undefined, "Target.createTarget", { url: "about:blank" });
		const { sessionId } = await command(undefined, "Target.attachToTarget", { targetId, flatten: true });
		const send = (method, params) => command(sessionId, method, params);
		const events = [];
		tabs.set(sessionId, (m) => {
			events.push(m);
			if (m.method == "Page.javascriptDialogOpening") send("Page.handleJavaScriptDialog", { accept: true });
		});
		await send("Page.enable");
		if (apart) {
			await send("Runtime.enable");
			await send("Page.addScriptToEvaluateOnNewDocument", { source: "", worldName: "apart" });
		}
		const world = () => events.findLast(({ method, params: p }) => method == "Runtime.executionContextCreated" && p.context.name == "apart" && p.context.auxData.frameId == targetId)?.params.context.uniqueId;
		const mouse = (type, at, more) => send("Input.dispatchMouseEvent", { type, ...at, button: "left", buttons: type == "mouseReleased" ? 0 : 1, clickCount: 1, ...more });

		// inside is what can be done in the page, and in a frame of it. from says where the frame starts.
		const inside = (session, from = async () => [0, 0]) => {
			const t = {
				// run gives what a line of JavaScript is in the page. With apart, it waits for the next page itself when
				// that is on its way. Without, the browser does.
				run: async (expression) => {
					let answer;
					for (const end = Date.now() + 10000; ; await sleep(20)) {
						answer = await command(session, "Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true, userGesture: true, uniqueContextId: session == sessionId ? world() : undefined });
						if (answer.failed != "uniqueContextId not found" || Date.now() > end) break;
					}
					const { result, exceptionDetails } = answer;
					return exceptionDetails ? "error: " + exceptionDetails.exception?.description?.split("\n")[0] : result?.value;
				},
				now: (expression) => t.run(expression), // the same as in webdriver.mjs
				// until waits for something to be true, and says if that happened.
				until: async (expression, ms = 3000) => {
					for (const end = Date.now() + ms; Date.now() < end; await sleep(20)) if ((await t.run(expression)) === true) return true;
					return false;
				},
				text: (id) => t.run(`document.getElementById(${JSON.stringify(id)})?.textContent`),
				place: async (id, x, y) => {
					const [left, top] = await from();
					const r = await t.run(`(() => { const e = document.getElementById(${JSON.stringify(id)}); e.scrollIntoView({ block: "nearest" }); const r = e.getBoundingClientRect(); return [r.x, r.y, r.width, r.height]; })()`);
					return { x: left + r[0] + (x ?? r[2] / 2), y: top + r[1] + (y ?? r[3] / 2) };
				},
				click: async (id, { x, y, button = "left", count = 1 } = {}) => {
					const at = await t.place(id, x, y);
					for (let i = 1; i <= count; i++) for (const type of ["mousePressed", "mouseReleased"]) await mouse(type, at, { button, clickCount: i });
					await sleep(20);
				},
			};
			return t;
		};
		const node = async (id) => {
			const { root } = await send("DOM.getDocument");
			return (await send("DOM.querySelector", { nodeId: root.nodeId, selector: "#" + id })).nodeId;
		};
		const t = Object.assign(inside(sessionId), {
			start: (address) => send("Page.navigate", { url: address }),
			go: async (address) => {
				await t.start(address);
				await t.until("document.readyState == 'complete' && location.href != 'about:blank'", 10000);
				await sleep(50); // modules run just after that
			},
			front: () => send("Page.bringToFront"),
			far: 1, // how many pages later one starts again after Back, without memory
			drag: async (from, to) => {
				await send("Input.setInterceptDrags", { enabled: true });
				const a = await t.place(from), b = await t.place(to);
				await mouse("mousePressed", a);
				for (const x of [5, 15, 30]) await mouse("mouseMoved", { x: a.x + x, y: a.y + x / 3 });
				let drag;
				for (const end = Date.now() + 2000; !drag && Date.now() < end; await sleep(20)) drag = events.find((e) => e.method == "Input.dragIntercepted");
				if (drag) for (const type of ["dragEnter", "dragOver", "drop"]) await send("Input.dispatchDragEvent", { type, ...b, data: drag.params.data });
				await mouse("mouseReleased", b);
				await sleep(100);
			},
			press: async (key) => {
				if (!keys[key] && !/^\w$/.test(key)) throw Error("no key " + key);
				const [number, text] = keys[key] || [key.toUpperCase().charCodeAt(0), key];
				const what = { key, code: keys[key] ? key : "Key" + key.toUpperCase(), windowsVirtualKeyCode: number };
				await send("Input.dispatchKeyEvent", { type: text ? "keyDown" : "rawKeyDown", text, ...what });
				await send("Input.dispatchKeyEvent", { type: "keyUp", ...what });
				await sleep(20);
			},
			// chord presses a letter together with Ctrl.
			chord: async (key) => {
				const what = { modifiers: 2, key, code: "Key" + key.toUpperCase(), windowsVirtualKeyCode: key.toUpperCase().charCodeAt(0) };
				for (const type of ["rawKeyDown", "keyUp"]) await send("Input.dispatchKeyEvent", { type, ...what });
				await sleep(20);
			},
			type: async (text) => { for (const letter of text) await t.press(letter); },
			// fill replaces the text of a field.
			fill: async (id, text) => {
				await t.run(`(() => { const f = document.getElementById(${JSON.stringify(id)}); f.focus(); f.select(); })()`);
				await (text ? send("Input.insertText", { text }) : t.run("document.execCommand('delete')"));
				await sleep(20);
			},
			// choose picks a file.
			choose: async (id, file) => send("DOM.setFileInputFiles", { nodeId: await node(id), files: [file] }),
			resize: (width, height) => send("Emulation.setDeviceMetricsOverride", { width, height, deviceScaleFactor: 1, mobile: false }),
			// leave opens another page, and says whether the browser asked first.
			leave: async (address) => {
				t.run(`location.href = ${JSON.stringify(address)}`);
				await t.until(`location.href == ${JSON.stringify(address)}`);
				return events.some((e) => e.method == "Page.javascriptDialogOpening");
			},
			// inFrame does something in the first frame of the page.
			inFrame: async (f) => {
				await send("Target.setAutoAttach", { autoAttach: true, waitForDebuggerOnStart: false, flatten: true });
				let frame;
				for (const end = Date.now() + 2000; !frame && Date.now() < end; await sleep(20)) frame = events.findLast((e) => e.method == "Target.attachedToTarget")?.params.sessionId;
				const corner = () => t.run("(() => { const f = document.querySelector('iframe'); f.scrollIntoView(); const r = f.getBoundingClientRect(); return [r.x + f.clientLeft, r.y + f.clientTop]; })()");
				const inner = inside(frame, corner);
				// The frame hears of the mouse only once Chrome has drawn it.
				await inner.run("addEventListener('mousemove', () => { window.hears = true; }, true)");
				const [x, y] = await corner();
				for (let i = 0; i < 100 && !(await inner.run("window.hears")); i++) await mouse("mouseMoved", { x: x + 5 + (i % 2), y: y + 5 }, { button: "none", buttons: 0 });
				return f(inner);
			},
			// compose types a text as a program for Japanese does, and then presses a key.
			compose: async (text, key) => {
				await send("Input.imeSetComposition", { text, selectionStart: text.length, selectionEnd: text.length });
				await t.press(key);
			},
			// autofill fills in an address, starting from one of its fields.
			autofill: async (id, address) => {
				await sleep(500); // Chrome looks for forms
				await send("Autofill.enable");
				const { node: field } = await send("DOM.describeNode", { nodeId: await node(id) });
				await send("Autofill.trigger", { fieldId: field.backendNodeId, address: { fields: Object.entries(address).map(([name, value]) => ({ name, value })) } });
			},
			// memory says how many bytes the page's code uses.
			memory: async () => {
				await send("HeapProfiler.collectGarbage");
				return (await send("Runtime.getHeapUsage")).usedSize;
			},
			// console listens to what stands in the browser's console from now on, and gives a function that says it.
			console: async () => {
				await send("Runtime.enable");
				await send("Log.enable");
				return () => events.flatMap(({ method, params: p }) => {
					switch (method) {
						case "Runtime.exceptionThrown": return p.exceptionDetails.exception?.description?.split("\n")[0] || p.exceptionDetails.text;
						case "Runtime.consoleAPICalled": return p.args.map((a) => a.value ?? a.description).join(" ");
						case "Log.entryAdded": return p.entry.text + (p.entry.url ? " " + p.entry.url : "");
						default: return [];
					}
				});
			},
			close: () => command(undefined, "Target.closeTarget", { targetId }),
		});
		await t.front();
		if (url) await t.go(url);
		return t;
	};
	return {
		tab,
		// open opens an address in a tab that this program doesn't watch, because Chrome prepares pages only there.
		open: (url) => command(undefined, "Target.createTarget", { url }),
		name: (await command(undefined, "Browser.getVersion")).product.replace("/", " "),
		close: async () => {
			command(undefined, "Browser.close");
			await new Promise((yes) => { process_.on("exit", yes); setTimeout(yes, 5000); });
			process_.kill();
			rmSync(profile, { recursive: true, force: true, maxRetries: 10 });
		},
	};
};
