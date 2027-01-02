// How the site works for the person who uses it.
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { beganAt, clock, healthy, is, launch, lesson, match, ok, opening, pause, playwright, plays, ready, requests, says, shown, sleep, stored, text, time, until } from "../lib.mjs";

/** Opens a lesson, plays it, loads the page again and goes on from there. */
const journey = async (t, context, site) => {
	const page = await t.page(context, site.url + "course/1/");
	is(await text(page, "play"), "Play", "the button");
	await page.click("#play");
	await plays(page, 2.3);
	await pause(page);
	const place = await time(page);
	await page.reload();
	await says(page, "play", RegExp(`^Continue from ${clock(place)}$`));
	is(Math.round(place * 1000), (await stored(page)).progress.position, "the stored place");
	await page.click("#play");
	await plays(page, place + 0.3);
	await beganAt(page, place);
	return page;
};

const model = async (page) => {
	await page.click("#open-scene");
	await until(page, "the model", () => document.getElementById("phase").textContent);
};

// moon presses a key in the model, and says how much of the Moon's disc is
// bright, on the left and on the right.
const moon = (page, key) =>
	page.evaluate((key) => {
		document.getElementById("view").dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
		const canvas = document.querySelector("#view canvas");
		const gl = canvas.getContext("webgl2");
		const { width, height } = canvas;
		const data = new Uint8Array(width * height * 4);
		gl.readPixels(0, 0, width, height, gl.RGBA, gl.UNSIGNED_BYTE, data);
		const count = [0, 0, 0, 0]; // bright and all, left and right
		const radius = 0.43 * Math.min(width, height);
		for (let y = 0; y < height; y++) {
			for (let x = 0; x < width; x++) {
				if (Math.hypot(x + 0.5 - width / 2, y + 0.5 - height / 2) > radius) continue;
				const side = x < width / 2 ? 0 : 2;
				count[side + 1]++;
				if (data[4 * (y * width + x)] > 40) count[side]++;
			}
		}
		return { left: Math.round((100 * count[0]) / count[1]), right: Math.round((100 * count[2]) / count[3]), day: +document.getElementById("day").value, text: document.getElementById("phase").textContent, width, height };
	}, key);

const drawing = (page) => page.evaluate(() => !!document.querySelector("#view canvas"));

export default [
	...["root", "repo"].map((name) => ({
		id: "static-" + name,
		area: "Native and static",
		name: `Plain files under ${name == "root" ? "/" : "/repo/"}: open a nested address, play, load it again and go on, with no other server and no WebAssembly`,
		run: async (t) => {
			const site = await t.site(name);
			const page = await journey(t, {}, site);
			await healthy(page);
			is(site.log.filter((e) => /api|wasm/.test(e.path) || e.method != "GET").length, 0, "requests that need more than files");
		},
	})),
	{
		id: "static-links",
		area: "Native and static",
		name: "Links between pages, an address without its last slash, and one that doesn't exist",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url);
			await page.click('a[href="/repo/course/3/"]');
			await until(page, "the lesson", () => /sound/.test(document.title));
			await page.click("header a");
			await until(page, "the home page", () => document.title == "Small courses");
			await page.goto(site.url + "course/2");
			is(await page.url(), site.url + "course/2/", "the address");
			const answer = await page.goto(site.url + "course/99/");
			is([answer.status(), await page.title()], [404, "Page not found"], "the missing page");
			await page.click("main a");
			await until(page, "the home page", () => document.title == "Small courses");
		},
	},
	{
		id: "static-leave",
		area: "Experience",
		name: "Leaving a lesson while it plays keeps the exact place: with a link, by loading the page again, and by going back",
		run: async (t) => {
			const site = await t.site("repo");
			const look = (name) => addEventListener("pagehide", () => (sessionStorage[name] = document.getElementById("video")?.currentTime), true);
			const context = await t.profile({ scripts: [`(${look})("left")`] });
			const page = await t.page(context, site.url);
			let place = 0;
			for (const leave of [() => page.click("header a"), () => page.reload(), () => page.goBack()]) {
				await page.goto(site.url + "course/1/");
				await ready(page);
				const key = await page.evaluate(() => JSON.parse(document.getElementById("goweb").textContent).key);
				await page.click("#play");
				await plays(page, place + 0.6);
				await page.evaluate(() => (sessionStorage.left = ""));
				// The video goes on between the first listener for the event and the last one,
				// and a slow phone takes a while for that.
				await page.evaluate(look, "gone");
				await leave();
				await until(page, "the next page", () => sessionStorage.left);
				const [left, gone, kept] = await page.evaluate((key) => [+sessionStorage.left, +sessionStorage.gone, JSON.parse(localStorage[key]).progress.position / 1000], key);
				ok(left >= place + 0.6 && kept > left - 0.05 && kept < gone + 0.05, `left at ${left} s, gone at ${gone} s, and ${kept} s are kept`);
				place = kept;
			}
		},
	},
	{
		id: "wasm-off",
		alone: true, // this starts a second browser
		area: "Native and static",
		name: "Everything works in a browser whose WebAssembly is switched off, and a page that needs it does not (control)",
		run: async (t) => {
			const browser = await launch(t.world.name, { ...t.world, wasm: false });
			t.open.push(browser);
			const site = await t.site("repo");
			// Where the browser has no switch, WebAssembly is taken away before the
			// page's code runs.
			let context = await t.profile({ browser });
			const probe = await context.newPage();
			await probe.goto(site.url);
			const off = await probe.evaluate(() => typeof WebAssembly == "undefined");
			t.notes.how = off ? "switched off in the browser" : "taken away before the page's code";
			if (!off) {
				await context.close(); // a phone has one browser
				context = await t.profile({ browser, scripts: [() => delete globalThis.WebAssembly] });
			}

			const page = await journey(t, context, site);
			is(await page.evaluate(() => typeof WebAssembly), "undefined", "WebAssembly");
			await model(page);
			await healthy(page);
			const home = await t.page(context, site.url);
			await home.locator("#query").pressSequentially("sound");
			await says(home, "count", /^1 course$/);
			await healthy(home);

			site.extra["/repo/control.html"] = '<script type="module">WebAssembly.instantiate(Uint8Array.of(0, 97, 115, 109, 1, 0, 0, 0)).then(() => (document.title = "works"));</script>';
			const control = await context.newPage();
			await control.goto(site.url + "control.html");
			await sleep(300);
			is(await control.title(), "", "the control page without WebAssembly");
		},
	},
	{
		id: "look",
		area: "Experience",
		name: "Each page has its colours, its columns and its pictures in the right shape, and nothing lies on top of a link",
		run: async (t) => {
			const site = await t.site("repo");
			const look = (page, ...selectors) =>
				page.evaluate((selectors) => {
					const { backgroundColor, color } = getComputedStyle(document.body);
					const boxes = selectors.map((selector) => {
						const { left, top, width, height } = document.querySelector(selector).getBoundingClientRect();
						return { left, top, width, height, right: document.documentElement.clientWidth - left - width };
					});
					return { backgroundColor, color, boxes, focused: document.hasFocus() };
				}, selectors);
			const even = (a, b, by, what) => ok(Math.abs(a - b) <= by, `${what}: ${a} and ${b}`);
			const page = await t.page({}, site.url + "course/1/");
			const lesson = await look(page, "main", ".screen", ".skip", "header a[href]:not(.skip)");
			const [main, screen, skip, back] = lesson.boxes;
			ok(!/, 0\)$|transparent/.test(lesson.backgroundColor) && lesson.color != "rgb(0, 0, 0)", `the colours: ${lesson.backgroundColor} and ${lesson.color}`);
			even(main.left, main.right, 1, "the space on both sides");
			even(screen.width / screen.height, 16 / 9, 0.01, "the shape of the video");
			ok(skip.top + skip.height < 0, `the link that is only for the keyboard: ${skip.top}`);
			await page.focus(".skip");
			// Both at once, because a window can get the focus at any time.
			const { boxes: [{ top, left, right }], focused } = await look(page, ".skip");
			if (focused) ok(top > 0 && left > 0 && right > 0, `the same link with the focus: ${top}, ${left}, ${right}`);
			else t.leaves("the look of a link with the focus, because no window of this browser has it");
			ok(back.top > 0, "the link to all courses");

			await page.goto(site.url);
			const [first, second, picture] = (await look(page, ".cards li", ".cards li:nth-child(2)", ".cards img")).boxes;
			const narrow = t.world.browser.phone; // one column
			if (narrow) ok(second.top > first.top + first.height, "the second course lies on the first");
			else even(first.top, second.top, 1, "the first two courses");
			even(picture.width / picture.height, 16 / 9, 0.01, "the shape of a picture");
			const on = await page.evaluate(([x, y]) => document.elementFromPoint(x, y).localName, [picture.left + 40, picture.top + 40]);
			is(on, "a", "what is under the picture of a course");

			const shop = await t.program("/", t.world.landing, "--addr", "127.0.0.1:0");
			await page.goto(shop.url);
			const landing = await look(page, "#order", "#name", "#mail", ".book");
			const [order, name, mail, book] = landing.boxes;
			ok(!/, 0\)$|transparent/.test(landing.backgroundColor), "the colour of the landing page: " + landing.backgroundColor);
			even(order.left, order.right, 1, "the space on both sides of the form");
			ok(narrow ? mail.top > name.top + name.height : mail.left > name.left + name.width && Math.abs(mail.top - name.top) < 1, `the fields don't stand in ${narrow ? "one column" : "two columns"}`);
			even(book.width / book.height, 5 / 7, 0.02, "the shape of the book");
		},
	},
	{
		id: "wasm-control",
		area: "Native and static",
		name: "Control: the count of WebAssembly uses notices a page that uses it",
		run: async (t) => {
			const site = await t.site("repo");
			site.extra["/repo/control.html"] = '<script type="module">WebAssembly.instantiate(Uint8Array.of(0, 97, 115, 109, 1, 0, 0, 0)).then(() => (document.title = "works"));</script>';
			const page = await (await t.profile()).newPage();
			await page.goto(site.url + "control.html");
			await until(page, "WebAssembly", () => document.title == "works");
			is(await page.evaluate(() => globalThis.qa.wasm), ["instantiate"], "uses of WebAssembly");
		},
	},
	{
		id: "keyboard",
		area: "Experience",
		name: "Everything with the keyboard: reach Play, see the focus, skip in the video, open, turn and close the 3D model",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			// Safari on a Mac only moves between links and buttons with Option.
			const tab = /webkit|safari/.test(t.world.name) && process.platform == "darwin" ? "Alt+Tab" : "Tab";
			const go = async (id, back) => {
				const path = [];
				for (let i = 0; i < 25; i++) {
					await page.keyboard.press(back ? tab.replace("Tab", "Shift+Tab") : tab);
					const at = await page.evaluate(() => {
						const e = document.activeElement;
						const s = getComputedStyle(e);
						// The buttons inside the video belong to the browser, which marks them.
						const own = e.id == "video" && !e.matches(":focus-visible");
						const clipped = getComputedStyle(e.parentElement).overflow == "clip" && parseFloat(s.outlineOffset) >= 0;
						return { id: e.id || e.className || e.tagName, seen: own || (!clipped && s.outlineStyle != "none" && parseFloat(s.outlineWidth) >= 2), inside: e.getBoundingClientRect().top >= 0 };
					});
					path.push(at.id);
					if (at.id != "BODY") ok(at.seen && at.inside, `the focus on ${at.id} can't be seen`);
					if (at.id == id) return path;
				}
				throw Error(`the Tab key never gets to ${id}: ${path}`);
			};
			is((await go("play"))[0], "skip", "the first stop is the link that skips the header");
			await page.keyboard.press("Enter");
			await plays(page, 0.5);
			// Rounded, because newer browsers fit it to the pixels of the screen.
			is(await page.evaluate(() => [document.activeElement.id, Math.round(parseFloat(getComputedStyle(document.activeElement).outlineOffset))]), ["video", -3], "the focus after Play, and its frame inside the picture");
			for (const [key, way] of [["ArrowRight", 1], ["ArrowLeft", -1]]) {
				await page.keyboard.press(key);
				await until(page, "skipping with " + key, (way) => qa.skips.slice(-1)[0] * way > 3, way);
				await plays(page, (await page.evaluate(() => qa.began)) + 0.2);
			}
			await pause(page);

			await go("open-scene");
			await page.keyboard.press("Enter");
			await until(page, "the model", () => document.getElementById("phase").textContent);
			for (let i = 0; i < 7; i++) await page.keyboard.press("ArrowRight");
			match(await text(page, "phase"), /^First quarter\. Day 7: 46% /, "the text");
			await page.keyboard.press("Escape");
			is([await shown(page, "scene"), await page.evaluate(() => document.activeElement.id)], [false, "open-scene"], "after Escape");
			await healthy(page);
		},
	},
	{
		id: "captions",
		area: "Experience",
		name: "Captions: choose a language, change it and switch them off, also with the browser's own controls. Only the chosen language is downloaded",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			is(await page.isDisabled("#captions"), true, "captions are off before Play");
			await page.click("#play");
			await plays(page, 0.3);
			// A phone may switch captions on by itself. Then the page has to say so.
			const chosen = (lang) => until(page, `the list showing "${lang}"`, (lang) => document.getElementById("captions").value == lang, lang);
			const showing = () =>
				page.evaluate(() => {
					const video = document.getElementById("video");
					const showing = [...video.textTracks].filter((x) => x.mode == "showing");
					return showing.map(({ language, activeCues: [cue] = [] }) => [language, cue && { text: cue.text, early: cue.startTime - video.currentTime, late: video.currentTime - cue.endTime }]);
				});
			// Which line it is depends on how fast the computer is.
			const media = join(t.world.out, "sites", "repo", "media");
			const right = async (lang) => {
				const [[language, cue], ...more] = await showing();
				is([language, more], [lang, []], "the languages that show");
				ok(cue.early < 0.5 && cue.late < 0.5, `a line shows ${cue.early} s early or ${cue.late} s late`);
				const file = readdirSync(media).find((name) => name.startsWith(`moon-${lang}-`));
				ok(readFileSync(join(media, file), "utf8").includes("\n" + cue.text + "\n"), "another caption: " + cue.text);
			};
			const cue = (lang) => until(page, "a caption in " + lang, (lang) => [...document.getElementById("video").textTracks].some((x) => x.language == lang && x.mode == "showing" && x.activeCues?.length), lang);
			const [[own] = [""]] = await showing();
			await chosen(own);
			t.notes.own = own ? `the browser switched ${own} on by itself` : undefined;
			if (own) {
				await page.selectOption("#captions", "");
				is(await showing(), [], "captions after switching off what the browser switched on");
			}
			requests(site);
			await page.selectOption("#captions", "en");
			await cue("en");
			await right("en");
			is(requests(site).names, ["media/moon-en.vtt"], "requests");
			await page.selectOption("#captions", "he");
			await cue("he");
			await right("he");
			is(requests(site).names, ["media/moon-he.vtt"], "requests");
			await page.selectOption("#captions", "");
			is(await showing(), [], "captions after switching them off");
			// This is what the button for captions in the browser's own controls does.
			await page.evaluate(() => ([...document.getElementById("video").textTracks].find((x) => x.language == "he").mode = "showing"));
			await chosen("he");
			await page.selectOption("#captions", "");
			is(await showing(), [], "captions after switching them off again");
			await healthy(page);
		},
	},
	{
		id: "transcript",
		area: "Experience",
		name: "A line of the transcript starts the video there, and the current line is marked",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/3/");
			await page.click("#line-2 button");
			const marked = (id) => until(page, `marking only ${id}`, (id) => [...document.querySelectorAll("#transcript [aria-current]")].map((x) => x.id).join() == id, id);
			await marked("line-2");
			await plays(page, 10.1);
			await beganAt(page, 10);
			await page.click("#line-0 button");
			await marked("line-0");
			await plays(page);
			await beganAt(page, 0);
			await healthy(page);
		},
	},
	{
		id: "rtl",
		area: "Experience",
		name: "The Hebrew course runs from right to left, plays, and goes on after the page is loaded again",
		run: async (t) => {
			const site = await t.site("repo");
			const context = await t.profile();
			const page = await t.page(context, site.url + "course/2/");
			const look = await page.evaluate(() => {
				const box = (q) => document.querySelector(q).getBoundingClientRect();
				return {
					lang: document.documentElement.lang,
					dir: getComputedStyle(document.body).direction,
					button: box("#line-1 button").left > box("#line-1 span").right,
					play: box("#play").left > box("#captions").right,
					title: box("h1").right > innerWidth / 2,
					wide: document.documentElement.scrollWidth - document.documentElement.clientWidth,
				};
			});
			is(look, { lang: "he", dir: "rtl", button: true, play: true, title: true, wide: 0 }, "the page");
			await page.click("#play");
			await plays(page, 2.3);
			await page.selectOption("#captions", "he");
			await until(page, "a caption", () => [...document.getElementById("video").textTracks].some((x) => x.mode == "showing" && /^כשמשאית/.test(x.activeCues?.[0]?.text)));
			await pause(page);
			await page.reload();
			await says(page, "play", /^להמשיך מ- 0:0[2-9]$/);
			await healthy(page);
		},
	},
	{
		id: "scene",
		area: "Experience",
		name: "The 3D model draws the right phase of the Moon, and frees the graphics card when it is closed",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({ viewport: { width: 640, height: 800 } }, site.url + "course/1/");
			await opening(site, lesson);
			const { renderer, why } = await page.evaluate(() => {
				let why = "";
				const canvas = document.createElement("canvas");
				canvas.addEventListener("webglcontextcreationerror", (e) => (why = e.statusMessage));
				const gl = canvas.getContext("webgl2");
				const more = gl?.getExtension("WEBGL_debug_renderer_info");
				return { renderer: gl && gl.getParameter(more ? more.UNMASKED_RENDERER_WEBGL : gl.RENDERER), why };
			});
			if (!renderer) return "this browser has no WebGL 2 here. " + why;
			t.notes.renderer = renderer;
			await model(page);
			if (/the graphics card stopped/.test(await text(page, "scene-status"))) {
				// Virtual machines do that. The page has to work without it, and to try again.
				t.notes.stopped = true;
				await page.click("#close-scene");
				await model(page);
			}
			ok(await drawing(page), "there is no drawing: " + (await text(page, "scene-status")));
			is(requests(site).names, ["assets/lesson-scene.js"], "requests");
			// How much of the disc is bright on each day, by the angle of the Sun.
			await page.keyboard.press("Home");
			let at = await moon(page, "Home");
			const seen = [];
			for (let day = 0; day <= 29; day++) {
				if ([0, 4, 7, 11, 15, 19, 22, 26].includes(day)) {
					const want = 50 * (1 - Math.cos((2 * Math.PI * day * 100) / 2953));
					seen.push({ day: at.day, left: at.left, right: at.right, want: Math.round(want) });
					is(at.day, day, "the day");
					ok(Math.abs((at.left + at.right) / 2 - want) < 9, `day ${day}: ${JSON.stringify(at)}, want ${want.toFixed(0)}%`);
					if (day > 2 && day < 13) ok(at.right >= at.left, `day ${day}: the wrong side is bright`);
					if (day > 17 && day < 27) ok(at.left >= at.right, `day ${day}: the wrong side is bright`);
				}
				at = await moon(page, "ArrowRight");
			}
			// Half a turn around the Moon on the day of the full Moon shows its dark side.
			await moon(page, "Home");
			for (let i = 0; i < 15; i++) at = await moon(page, "ArrowRight");
			for (let i = 0; i < 12; i++) at = await moon(page, "ArrowUp");
			ok(at.left + at.right < 10, "the far side of a full Moon is bright: " + JSON.stringify(at));
			match(at.text, /You are looking from 180 degrees/, "the text");
			t.notes.pixels = `${at.width} x ${at.height}`;
			t.notes.days = seen;

			await page.click("#close-scene");
			is(await drawing(page), false, "the drawing is still there");
			// Opening it many times must not use the graphics card up.
			for (let i = 0; i < 20; i++) {
				await page.click("#open-scene");
				await page.click("#close-scene");
			}
			await model(page);
			await sleep(300);
			ok(await drawing(page), "the model doesn't open any more: " + (await text(page, "scene-status")));
			is(requests(site).names, [], "requests after the first time");
			await healthy(page);
		},
	},
	{
		id: "scene-picture",
		area: "Experience",
		name: "Without WebGL 2 a picture takes the place of the 3D model, and the text still follows the day",
		run: async (t) => {
			const browser = await launch(t.world.name, { ...t.world, gpu: false });
			t.open.push(browser);
			const site = await t.site("repo");
			let context = await t.profile({ browser });
			const probe = await context.newPage();
			await probe.goto(site.url);
			const real = await probe.evaluate(() => !document.createElement("canvas").getContext("webgl2"));
			t.notes.how = real ? "the browser has no WebGL here" : "taken away before the page's code";
			if (!real) {
				await context.close(); // a phone has one browser
				context = await t.profile({ browser, scripts: [() => {
					const get = HTMLCanvasElement.prototype.getContext;
					HTMLCanvasElement.prototype.getContext = function (kind, ...more) { return /webgl/.test(kind) ? null : get.call(this, kind, ...more); };
				}] });
			}
			const page = await t.page(context, site.url + "course/1/");
			await opening(site, lesson);
			await model(page);
			match(await text(page, "scene-status"), /^Your browser can't draw the 3D model/, "the message");
			await until(page, "the picture", () => document.getElementById("picture").naturalWidth > 0);
			is([await shown(page, "picture"), await shown(page, "view")], [true, false], "picture and model are shown");
			is(requests(site).names, ["assets/lesson-scene.js", "media/moon-phases.webp"], "requests");
			for (let i = 0; i < 15; i++) await page.click("#later");
			match(await text(page, "phase"), /^Full Moon\. Day 15: 100% /, "the text");
			await page.click("#close-scene");
			await page.click("#play");
			await plays(page, 0.3);
			is(await shown(page, "goweb-stopped"), false, "the page stopped");
		},
	},
	{
		id: "scene-lost",
		area: "Experience",
		name: "The graphics card stops while the 3D model is open: the picture takes over, and the model can be opened again",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			await model(page);
			if (!(await drawing(page))) return "this browser has no WebGL 2 here";
			await page.evaluate(() => document.querySelector("#view canvas").getContext("webgl2").getExtension("WEBGL_lose_context").loseContext());
			await says(page, "scene-status", /the graphics card stopped/);
			await until(page, "the picture", () => document.getElementById("picture").naturalWidth > 0);
			await page.click("#close-scene");
			await model(page);
			is([await drawing(page), await text(page, "scene-status")], [true, ""], "the model after opening it again");
			is(await shown(page, "goweb-stopped"), false, "the page stopped");
		},
	},
	{
		id: "mobile",
		area: "Portability",
		name: "Simulated phones and a tablet, or a phone: nothing is wider than the screen, buttons are large enough, and a tap plays inside the page",
		run: async (t) => {
			const site = await t.site("repo");
			const landing = await t.program("/", t.world.landing, "--addr", "127.0.0.1:0");
			const engine = t.world.browser.browserType().name();
			const device = playwright.devices[engine == "webkit" ? "iPhone 15" : "Pixel 7"];
			const phone = t.world.browser.phone ? {} : engine == "firefox" ? { viewport: { width: 390, height: 844 }, hasTouch: true } : device;
			const alone = t.world.program; // without a driver, it can't act as a phone
			const small = { viewport: { width: 320, height: 640 } };
			for (const options of t.world.browser.phone ? [phone] : [small, alone ? { viewport: phone.viewport } : phone, { viewport: { width: 820, height: 1180 } }]) {
				const context = await t.profile(options);
				for (const [what, url] of Object.entries({ "home page": site.url, "course 1": site.url + "course/1/", "course 2": site.url + "course/2/", "landing page": landing.url })) {
					const page = await t.page(context, url);
					if (what == "course 1") await model(page);
					const look = await page.evaluate(() => ({
						wide: document.documentElement.scrollWidth - document.documentElement.clientWidth,
						// A tap on the label counts, too.
						small: [...document.querySelectorAll("button, select, input")].filter((e) => e.offsetHeight && Math.max(...[e, ...(e.labels ?? [])].map((x) => x.getBoundingClientRect().height)) < 43.9).map((e) => e.id || e.name),
						text: parseFloat(getComputedStyle(document.body).fontSize) >= 16,
					}));
					is(look, { wide: 0, small: [], text: true }, `${what} at ${await page.evaluate(() => innerWidth)} pixels`);
				}
				await context.close();
			}
			if (alone) return t.leaves("a tap that plays the video");
			const page = await t.page(phone, site.url + "course/1/");
			await page.tap("#play");
			await plays(page, 0.5);
			is(await page.evaluate(() => [!!document.fullscreenElement, document.getElementById("video").hasAttribute("playsinline")]), [false, true], "full screen, inside the page");
			await healthy(page);
			t.notes.phone = await page.evaluate(() => `${innerWidth} x ${innerHeight} pixels, ${navigator.userAgent}`);
		},
	},
];
