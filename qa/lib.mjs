// What the checks share: browsers, a server for each check, and ways to look at
// a page.
import { spawn, execFile } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";
import { launchAndroid } from "./android.mjs";
import { launchAlone } from "./alone.mjs";
import { NotHere } from "./page.mjs";
import { launchSafari } from "./safari.mjs";
import { serve, sleep } from "./server.mjs";

export { NotHere, sleep };
export const playwright = createRequire(import.meta.url)("playwright");
export const platform = join(dirname(fileURLToPath(import.meta.url)), "..", "platform");
const recorder = readFileSync(join(platform, "web", "webtest", "record.js"), "utf8");
const execute = promisify(execFile);

/** Runs a program and returns what it printed. */
export async function run(program, ...args) {
	const { stdout } = await execute(program, args, { cwd: platform, maxBuffer: 1 << 26 });
	return stdout;
}

const engines = { chromium: "chromium", chrome: "chromium", msedge: "chromium", firefox: "firefox", webkit: "webkit", safari: "safari", android: "chromium" };

/** Starts a browser, if wanted without WebAssembly or without graphics card.
 * With a program, it is this one, which nobody drives. */
export function launch(name, { wasm = true, gpu = true, program } = {}) {
	const engine = engines[name];
	if (!engine) throw Error("unknown browser " + name + ", choose one of " + Object.keys(engines).join(", "));
	if (engine == "safari") return launchSafari();
	const options = {};
	if (name != engine) options.channel = name;
	if (engine == "chromium") {
		// Without a graphics card, Chromium draws in software only when asked to.
		options.args = [gpu ? "--enable-unsafe-swiftshader" : name == "android" ? "--disable-3d-apis" : "--disable-gpu"];
		if (!wasm) options.args.push("--js-flags=--noexpose-wasm");
		if (name == "android") return launchAndroid(playwright._android, options.args);
	} else if (engine == "firefox") {
		// Firefox draws in software only when told to.
		options.firefoxUserPrefs = { "javascript.options.wasm": wasm, "webgl.disabled": !gpu, "webgl.force-enabled": gpu };
	} else if (!wasm) {
		options.env = { ...process.env, JSC_useWebAssembly: "0", __XPC_JSC_useWebAssembly: "0" };
	}
	if (program) return launchAlone(program, engine, options);
	return playwright[engine].launch(options);
}

export function ok(value, what) {
	if (!value) throw Error(what);
}

export function is(got, want, what) {
	const sorted = (_, v) => (v && typeof v == "object" && !Array.isArray(v) ? Object.fromEntries(Object.entries(v).sort()) : v);
	const [a, b] = [JSON.stringify(got, sorted), JSON.stringify(want, sorted)];
	if (a !== b) throw Error(`${what}: got ${a}, want ${b}`);
}

export function match(got, pattern, what) {
	if (!pattern.test(got)) throw Error(`${what}: got ${JSON.stringify(got)}, want ${pattern}`);
}

// On Windows, all pages of a Firefox that Playwright drives share one mouse: a press in one
// page can arrive where the mouse of another one is. So only one page has it at a time.
let mouse = Promise.resolve();
const takes = () => {
	let back;
	const before = mouse;
	mouse = new Promise((done) => (back = done));
	return before.then(() => back);
};
const takesTurns = (page) => {
	for (const name of ["click", "dblclick", "hover", "dragAndDrop"]) {
		const act = page[name].bind(page);
		page[name] = async (...x) => {
			const back = await takes();
			try {
				return await act(...x);
			} finally {
				back();
			}
		};
	}
	// Whoever moves it has it until the button is up, or until nothing comes for a while.
	let back;
	let timer;
	const leave = () => {
		clearTimeout(timer);
		back?.();
		back = undefined;
	};
	page.on("close", leave);
	for (const name of ["move", "down", "wheel", "up"]) {
		const act = page.mouse[name].bind(page.mouse);
		page.mouse[name] = async (...x) => {
			clearTimeout(timer);
			back ??= await takes();
			await act(...x);
			if (name == "up") leave();
			else timer = setTimeout(leave, 5000);
		};
	}
};

// watch runs before the page's own code. It counts every use of WebAssembly and
// every worker, and notes what the page said when, and when a click showed its
// first result and the first picture of the video. Browsers that are too old for
// Go Web can run it, too.
const watch = () => {
	const traced = (globalThis.traced = []);
	const say = (x) => traced.push(Math.round(performance.now()) + ":" + x + "@" + Math.round(scrollY) + "/" + location.search + location.hash);
	for (const on of ["scroll", "popstate", "hashchange"]) addEventListener(on, () => say(on), true);
	for (const on of ["turbo:visit", "turbo:render", "turbo:load", "turbo:before-render"]) document.addEventListener(on, () => say(on));
	try {
		new BroadcastChannel("trace").onmessage = ({ data }) => traced.push(data);
	} catch (e) {}
	const to = scrollTo;
	globalThis.scrollTo = (...x) => (to(...x), say("to" + JSON.stringify(x)));
	const into = Element.prototype.scrollIntoView;
	Element.prototype.scrollIntoView = function (...x) {
		into.apply(this, x);
		say("into" + this.id);
	};
	const seen = (globalThis.qa = { wasm: [], workers: [], marks: {}, problems: [], video: [], events: [], skips: [], said: [], lines: [] });
	addEventListener("error", (e) => seen.problems.push(String(e.message)));
	addEventListener("unhandledrejection", (e) => seen.problems.push(String(e.reason)));
	addEventListener("securitypolicyviolation", (e) => {
		// Safari 27 sets a style inside its own list box, and blames the page for it.
		if (e.violatedDirective == "style-src-attr" && e.target.localName == "select" && !e.target.hasAttribute("style")) return;
		seen.problems.push(`${e.violatedDirective} forbids ${e.blockedURI} in ${e.target.outerHTML?.slice(0, 200)} from ${e.sourceFile}:${e.lineNumber}`);
	});
	const { error, warn, log } = console;
	console.error = (...args) => (seen.problems.push(args.join(" ")), error.apply(console, args));
	// Hints about usual mistakes, see hints.js.
	console.warn = (...args) => (/^goweb: /.test(args[0]) && seen.problems.push(args[0]), warn.apply(console, args));
	console.log = (...args) => (seen.lines.push(args), log.apply(console, args));
	const count = (object, name, list) => {
		const real = object?.[name];
		if (typeof real != "function") return;
		object[name] = new Proxy(real, {
			apply: (f, self, args) => (list.push(name), Reflect.apply(f, self, args)),
			construct: (f, args, target) => (list.push(name), Reflect.construct(f, args, target)),
		});
	};
	for (const name of ["compile", "compileStreaming", "instantiate", "instantiateStreaming", "validate", "Module", "Instance", "Memory", "Table"]) count(globalThis.WebAssembly, name, seen.wasm);
	for (const name of ["Worker", "SharedWorker", "AudioWorkletNode"]) count(globalThis, name, seen.workers);
	count(globalThis.ServiceWorkerContainer?.prototype, "register", seen.workers);
	addEventListener("click", () => (seen.marks = { click: performance.now() }), true);
	new MutationObserver(() => (seen.ready = seen.ready || performance.now())).observe(document, { subtree: true, attributeFilter: ["disabled"] });
	new MutationObserver((list) => {
		for (const e of new Set(list.map(({ target: t }) => (t.nodeType == 3 ? t.parentNode : t)))) {
			if (/^(status|server|count|scene-status)$/.test(e?.id)) seen.said.push([performance.now(), e.id, e.textContent]);
		}
	}).observe(document, { subtree: true, childList: true, characterData: true });
	document.addEventListener("DOMContentLoaded", () => {
		const screen = document.getElementById("screen");
		if (!screen) return;
		new MutationObserver(() => requestAnimationFrame(() => setTimeout(() => (seen.marks.shown = seen.marks.shown || performance.now())))).observe(document.getElementById("status"), { childList: true });
		// The first Play adds the video.
		new MutationObserver(([{ addedNodes: [video] }]) => {
			video.addEventListener("error", (e) => seen.video.push(`error ${video.error?.code} at ${video.currentTime} in ${(e.target.src || video.currentSrc).split("/").pop()}: ${video.error?.message}`), true);
			// The last things that happened, for a check that fails.
			for (const type of ["loadedmetadata", "play", "playing", "waiting", "stalled", "seeking", "seeked", "pause", "ended", "emptied"]) {
				video.addEventListener(type, () => (seen.events = [...seen.events.slice(-24), `${Math.round(performance.now())} ${type} ${video.currentTime.toFixed(2)} ${video.readyState}`]));
			}
			// Where it was moved to, and where it began to play, however late a check looks.
			let at = 0;
			let starts = false;
			const begins = () => ((seen.began = video.currentTime), (starts = false));
			video.addEventListener("timeupdate", () => (at = video.currentTime));
			video.addEventListener("seeking", () => (seen.skips.push(video.currentTime - at), begins()));
			video.addEventListener("play", () => (starts = true));
			video.addEventListener("playing", () => starts && begins());
			const frame = () => (seen.marks.frame = seen.marks.frame || performance.now());
			const next = () => (video.requestVideoFrameCallback ? video.requestVideoFrameCallback(() => (frame(), next())) : video.addEventListener("playing", frame));
			next();
		}).observe(screen, { childList: true });
	});
};

/** One check: what it opened gets closed at the end, and what it noted is kept. */
export class Test {
	constructor(world) {
		this.world = world;
		this.notes = {};
		this.open = [];
	}

	/** Serves one of the built sites. */
	async site(name, options = {}) {
		const site = await serve({ dir: join(this.world.out, "sites", name), base: this.world.bases[name] ?? "/repo/", ...options });
		this.open.push(site);
		await this.world.browser.reach?.(site);
		return site;
	}

	/** Starts the native Go server of the courses. */
	native(...args) {
		return this.program("/repo/", this.world.goweb, "serve", "--addr", "127.0.0.1:0", "--base", "/repo/", ...args);
	}

	/** Starts a program that is a server, with a server in front that can lose things. */
	async program(base, file, ...args) {
		const child = spawn(file, args, { cwd: platform });
		this.open.push({ close: () => child.kill() });
		const to = await new Promise((done, fail) => {
			let text = "";
			child.stdout.on("data", (data) => {
				text += data;
				const found = /open (http:\S+)/.exec(text);
				if (found) done(found[1]);
			});
			child.on("exit", () => fail(Error("the server stopped: " + text)));
		});
		const site = await serve({ to, base });
		this.open.push(site);
		await this.world.browser.reach?.(site);
		return site;
	}

	/** Opens a browser profile of its own. With keeps, it has a cache on disk like
	 * the profile of a person, which WebKit otherwise goes without. */
	async profile({ browser = this.world.browser, record = false, scripts = [], keeps = false, ...options } = {}) {
		options = { viewport: { width: 1100, height: 900 }, ...options };
		const onDisk = keeps && this.world.name == "webkit";
		const context = onDisk ? await playwright.webkit.launchPersistentContext("", options) : await browser.newContext(options);
		this.open.push(context);
		if (this.world.name == "firefox" && process.platform == "win32" && context.on) context.on("page", takesTurns);
		context.setDefaultTimeout(60000);
		// The first page of a browser that just started can take long on a busy
		// computer. The notes say so then.
		context.setDefaultNavigationTimeout(60000);
		await context.addInitScript(watch);
		if (record) await context.addInitScript(recorder);
		for (const script of scripts) await context.addInitScript(script);
		return context;
	}

	/** Opens a page and waits until its code has run. */
	async page(where, url) {
		const context = where?.newPage ? where : await this.profile(where);
		this.step = "opening a window";
		const page = await context.newPage();
		page.test = this;
		page.problems = [];
		page.on("pageerror", (e) => page.problems.push(e.message));
		// WebKit on a Mac reports missing pictures of its own video controls, and that
		// a virtual Mac can't draw in 3D. The page shows pictures then.
		page.on("console", (m) => m.type() == "error" && !/^(Button failed to load, iconName|WebGL: context lost)/.test(m.text()) && page.problems.push(m.text()));
		this.step = "opening " + url;
		const start = performance.now();
		await page.goto(url);
		await ready(page);
		const seconds = Math.round((performance.now() - start) / 1000);
		if (seconds > 5) (this.notes.slow ??= []).push(`${seconds} s for ${url.replace(/^\w+:\/\/[^/]+/, "")}`);
		return page;
	}

	/** Notes which part of a check this browser can't be led through. */
	leaves(what) {
		(this.notes.untested ??= []).push(what);
	}

	/** Keeps something that a browser recorded next to the results. */
	save(name, data) {
		const file = join(this.world.out, "traces", this.world.name, name + ".json");
		mkdirSync(dirname(file), { recursive: true });
		writeFileSync(file, (typeof data == "string" ? data : JSON.stringify(data)) + "\n");
		return file;
	}

	/** Keeps the steps that a page recorded. They come as one text, because it takes
	 * seconds to take many of them apart, and the servers of all other checks would
	 * stand still for that time. */
	async record(page, name, what) {
		return this.save(name, await page.evaluate((page) => {
			delete Array.prototype.toJSON; // see library.mjs
			return JSON.stringify({ page, zone: Intl.DateTimeFormat().resolvedOptions().timeZone, steps: globalThis.gowebSteps });
		}, what));
	}

	/** Runs recorded steps again in Go. Returns the lines that the steps of the last file wrote,
	 * without those of start-up code, since the program has all pages in it. */
	async replay(...files) {
		if (!files.length) return []; // this browser could open none of the pages
		const { stderr } = await execute(this.world.replay, ["check", ...files], { cwd: platform, maxBuffer: 1 << 26 });
		return stderr.split(/^replay begins\r?\n/m).at(-1).split("\n").slice(0, -1);
	}

	async end() {
		// A page that a check closed itself, or a browser that crashed, is no news.
		for (const x of this.open.reverse()) await Promise.resolve(x.close()).catch(() => {});
		await this.world.browser.reset?.();
	}
}

/** Waits for something in the page, and says what was missing if it never comes.
 * It looks by the clock, because a browser on a busy computer may not draw for a
 * while, and Playwright would look only when it does. Such a computer can also
 * take long. What has to be quick is measured in the page. */
export async function until(page, what, f, arg, timeout = 60000) {
	if (page.test) page.test.step = what;
	try {
		await page.waitForFunction(f, arg, { timeout, polling: 50 });
	} catch (e) {
		if (!/Timeout/.test(e.message)) throw e;
		const state = page.evaluate(() => {
			const video = document.getElementById("video");
			const text = ["play", "status", "server", "count", "scene-status", "out"].map((id) => document.getElementById(id)?.textContent).filter(Boolean);
			return JSON.stringify({ page: document.readyState, scripts: performance.getEntriesByType("resource").filter((e) => /js$/.test(e.name)).map((e) => `${e.name.split("/").pop()} ${Math.round(e.startTime)}-${Math.round(e.responseEnd)}`), now: Math.round(performance.now()), at: location.pathname.slice(-40) + location.search + location.hash, top: Math.round(scrollY), steps: globalThis.gowebSteps?.length, text, time: video?.currentTime, paused: video?.paused, state: video?.readyState, file: video?.currentSrc.split("/").pop(), errors: globalThis.qa?.video, events: globalThis.qa?.events, problems: globalThis.qa?.problems.slice(-5), traced: globalThis.traced?.slice(-45).join(" ") });
		});
		const now = await Promise.race([state, sleep(5000).then(() => "the page doesn't answer")]);
		if (await Promise.race([page.evaluate(f, arg), sleep(5000)]).catch(() => false)) throw Error(`${what} took longer than ${timeout / 1000} s: ${now}`);
		throw Error(`${what} did not happen in ${timeout / 1000} s: ${now}${page.problems?.length ? " " + page.problems.join("; ") : ""}`);
	}
}

/** Waits for something that happens outside of the page. */
export async function eventually(what, f, timeout = 60000) {
	for (const end = performance.now() + timeout; !(await f()); await sleep(50)) {
		if (performance.now() > end) throw Error(`${typeof what == "function" ? what() : what} did not happen in ${timeout / 1000} s`);
	}
}

/** The requests that open a lesson. */
export const lesson = ["assets/lesson.js", "assets/style.css", "course/1/", "media/moon.webp"];

/** Waits for the requests that open a page, and then for a moment longer, for others
 * that shouldn't be there. Returns all of them. */
export async function opening(site, names) {
	const { read } = site;
	let came;
	await eventually(
		() => `the requests ${names} on opening, after ${came}`,
		() => {
			site.read = read;
			came = requests(site).names;
			return names.every((name) => came.includes(name));
		},
	);
	await sleep(500);
	site.read = read;
	return requests(site);
}

/** Waits until the opening code of a page has run. */
export const ready = (page) =>
	until(page, "opening the page", () => {
		const first = document.getElementById("play") ?? document.getElementById("query");
		return !first || !first.disabled;
	});

export const text = (page, id) => page.evaluate((id) => document.getElementById(id).textContent, id);
export const says = (page, id, pattern, timeout) => until(page, `#${id} saying ${pattern}`, ([id, pattern]) => RegExp(pattern).test(document.getElementById(id).textContent), [id, pattern.source ?? pattern], timeout);
/** Waits until the page says something, and returns when that was, in seconds on
 * the page's own clock. */
export const saidAt = async (page, id, pattern) => {
	await says(page, id, pattern);
	return page.evaluate(([id, pattern]) => qa.said.filter((s) => s[1] == id && RegExp(pattern).test(s[2])).pop()[0] / 1000, [id, pattern.source]);
};
export const shown = (page, id) => page.evaluate((id) => document.getElementById(id)?.getClientRects().length > 0, id);

/** Waits until the video plays and has reached a time in seconds. */
export const plays = (page, seconds = 0.1) =>
	until(
		page,
		`playing up to ${seconds} s`,
		(seconds) => {
			const v = document.getElementById("video");
			return v && !v.hidden && !v.paused && v.currentTime >= seconds;
		},
		seconds,
	);

export const time = (page) => page.evaluate(() => document.getElementById("video").currentTime);
/** Checks where the video began to play, or was moved to since. */
export const beganAt = async (page, seconds) => {
	const began = await page.evaluate(() => qa.began);
	ok(began > seconds - 0.5 && began < seconds + 1, `the video began at ${began} s, and not at ${seconds} s`);
};
/** Writes a time in seconds as the pages do. */
export const clock = (seconds) => `${Math.floor(seconds / 60)}:${String(Math.floor(seconds % 60)).padStart(2, "0")}`;
export const pause = async (page) => {
	await page.evaluate(() => document.getElementById("video").pause());
	await says(page, "status", /Paused|בהשהיה/);
};

/** What the browser stores for a course. */
export const stored = (page) =>
	page.evaluate(() => {
		const { key } = JSON.parse(document.getElementById("goweb").textContent);
		return JSON.parse(localStorage.getItem(key));
	});

/** The page works and nothing went wrong on the way. */
export async function healthy(page) {
	is(page.problems, [], "problems in the console");
	ok(!(await shown(page, "goweb-stopped")), "the page stopped");
	const { wasm, workers, problems } = await page.evaluate(() => globalThis.qa);
	// Nobody waits for an emulated phone, which can take long for everything.
	is(page.phone ? problems.filter((x) => !/^goweb: opening this page took/.test(x)) : problems, [], "problems in the page");
	is(wasm, [], "uses of WebAssembly");
	is(workers, [], "workers");
}

const film = (entry) => /\.(webm|mp4)$/.test(entry.path);
const plain = (path, base) => path.slice(base.length).replace(/-[0-9a-f]{16}(?=\.)/, "") || "home page";

/** The requests since the last time this was called, without video. Visitors don't
 * download the hints, see the check with this name. */
export function requests(site) {
	const list = site.log.slice(site.read ?? 0);
	site.read = site.log.length;
	const rest = list.filter((entry) => !film(entry) && !/icon|\/hints-[0-9a-f]{16}\.js/.test(entry.path));
	return {
		names: rest.map((entry) => plain(entry.path, site.base) + (entry.status == 304 ? " (not changed)" : "")).sort(),
		bytes: rest.reduce((sum, entry) => sum + entry.bytes, 0),
		script: rest.filter((entry) => /\.js/.test(entry.path)).reduce((sum, entry) => sum + entry.bytes, 0),
		video: list.filter(film).map(({ path, range, status, bytes, left }) => ({ file: plain(path, site.base), range, status, bytes, left })),
	};
}
