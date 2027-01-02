// Things that go wrong between the browser and the server, and in the browser.
import { cpSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { beganAt, clock, eventually, healthy, is, match, ok, pause, plays, requests, saidAt, says, shown, sleep, stored, text, time, until } from "../lib.mjs";

const player = /lesson-player-/;
const data = /\/data\/course-1-/;
const film = /\.(webm|mp4)/;

/** Makes the requests for some address fail, the first one or all. */
const fail = (site, pattern, fault, times = 1) => {
	site.fault = (entry) => (pattern.test(entry.path) && times-- > 0 ? fault : undefined);
};

/** Plays again after a failure that the page has shown. */
const recovers = async (page) => {
	is(await text(page, "play"), "Try again", "the button");
	ok(!(await shown(page, "cancel")), "Cancel is still there");
	await page.click("#play");
	await plays(page, 0.3);
	ok(!(await shown(page, "goweb-stopped")), "the page stopped");
};

/** Notes in the page how many seconds after its first picture the message about
 * missing code can be seen. */
const message = () => {
	// Nobody can read a style sheet that is still on its way.
	const there = ({ sheet }) => {
		try {
			return sheet.cssRules;
		} catch (e) {}
	};
	const timer = setInterval(() => {
		// Until then nobody sees the page, except for a script. For that everything is visible.
		if (document.readyState != "complete" && ![...document.querySelectorAll("link[rel=stylesheet]")].every(there)) return;
		const e = document.getElementById("goweb-waiting");
		if (!e || getComputedStyle(e).visibility != "visible" || e.offsetHeight < 10) return;
		clearInterval(timer);
		qa.open = performance.now() / 1000;
		// Until the page shows something, the message can't show, either.
		qa.told = qa.open - (performance.getEntriesByName("first-contentful-paint")[0]?.startTime ?? 0) / 1000;
	}, 50);
};
const missing = async (page) => {
	await until(page, "the message", () => qa.told);
	const { open, told } = await page.evaluate(() => qa);
	ok(open > 3 && told < 5, `the page said ${told} s after its first picture, and ${open} s after it was opened, that its code is late`);
	return +told.toFixed(1);
};

/** A promise that someone else keeps. */
const later = () => {
	let done;
	const promise = new Promise((yes) => (done = yes));
	return { promise, done };
};

/** The WebM file is rubbish after some number of bytes. 80,000 are about 4 seconds. */
const damaged = (from) => (entry) => /\.webm/.test(entry.path) && { change: (body) => Buffer.concat([body.subarray(0, from), Buffer.alloc(body.length - from, 0x55)]) };

/** After a damaged video, Play goes on at a time in seconds with the other format. */
const other = async (t, page, from) => {
	t.notes.errors = await page.evaluate(() => qa.video);
	const { position = 0, done = false } = (await stored(page))?.progress ?? {};
	t.notes.stoppedAt = position / 1000;
	ok(!done, "the lesson counts as finished");
	// A browser may name a place that is a millisecond off.
	if (from != undefined) ok(Math.abs(position / 1000 - from) < 0.01, `the place is ${position / 1000}, not ${from}`);
	if (!(await page.evaluate(() => document.createElement("video").canPlayType('video/mp4; codecs="avc1.64001f, mp4a.40.2"')))) return "this browser can't play the other format";
	await page.click("#play");
	await plays(page, position / 1000 + 1);
	await beganAt(page, position / 1000);
	match(await page.evaluate(() => document.getElementById("video").currentSrc), /\.mp4/, "the file that plays");
	ok(!(await shown(page, "goweb-stopped")), "the page stopped");
};

/** Waits until the clock of the video stands still, or the video is gone. */
const stands = (page) =>
	until(page, "the video standing still", () => {
		const v = document.getElementById("video");
		const now = performance.now();
		if (v.currentTime != qa.at) Object.assign(qa, { at: v.currentTime, since: now });
		return v.hidden || now - qa.since > 1500;
	});

/** While the video stands still, the page says within five seconds that it waits. */
const waits = async (t, page) => {
	const told = await saidAt(page, "status", /^The video is waiting for data$/);
	const seconds = told - (await page.evaluate(() => qa.since / 1000));
	t.notes.toldAfter = +seconds.toFixed(1);
	ok(seconds < 5, `the page said after ${seconds} s that the video waits`);
};

/** The data was asked for at most once. A browser may finish a canceled request
 * for its cache, and then it doesn't ask again. */
const once = (t, names) => {
	t.notes.requests = names;
	ok(names.length == 0 || (names.length == 1 && names[0] == "data/course-1.json"), "requests on the next Play: " + names);
};

const broken = [
	["module-500", "The player's code gets an error 500", player, { status: 500 }],
	["module-404", "The player's code is gone, because there is a new version of the website", player, { status: 404 }, /^There is a newer version of this page\. Please load it again\.$/],
	["module-page", "The player's code is gone, and the server sends its first page instead", player, { page: "<!doctype html><title>Home</title>" }, /^There is a newer version of this page\. Please load it again\.$/],
	["module-lost", "The connection breaks before the player's code arrives", player, { lose: "request" }],
	["module-cut", "The connection breaks in the middle of the player's code", player, { cut: 700 }],
	["module-changed", "The player's code was changed on the way, twice", player, { change: (body) => Buffer.concat([body, Buffer.from("\nglobalThis.changed = true;\n")]) }, undefined, 2],
	["data-500", "The lesson's data gets an error 500", data, { status: 500 }],
	["data-lost", "The connection breaks before the lesson's data arrives", data, { lose: "request" }],
	["data-changed", "The lesson's data is not what it should be", data, { change: () => Buffer.from("<!doctype html><title>Sign in</title>") }],
	["data-slow", "The lesson's data doesn't arrive in 8 seconds", data, { wait: new Promise(() => {}) }],
	["module-slow", "The player's code doesn't arrive in 20 seconds", player, { wait: new Promise(() => {}) }],
];

export default [
	...broken.map(([id, name, pattern, fault, message = /^The lesson did not load: ./, times = 1]) => ({
		id: "fail-" + id,
		area: "Delivery",
		name: `${name}: the page says so, and pressing again works`,
		run: async (t) => {
			const site = await t.site("repo");
			// Some browsers ask again by themselves when a connection breaks.
			let first = 0;
			site.fault = (entry) => {
				if (!pattern.test(entry.path) || (times == 1 && /retry/.test(entry.path))) return;
				first ||= performance.now();
				return !page || entry.at < (page.pressed ?? Infinity) ? fault : undefined;
			};
			const page = await t.page({}, site.url + "course/1/");
			for (let n = 0; n < times; n++) {
				first = 0;
				await page.click("#play");
				await says(page, "status", message);
				ok(first, "the page asked for nothing");
				t.notes.seconds = +((performance.now() - first) / 1000).toFixed(1);
				t.notes.says = await text(page, "status");
				ok(!(await page.evaluate(() => globalThis.changed)), "changed code ran");
			}
			const before = site.log.length;
			await sleep(1500);
			is(site.log.length, before, "requests without a press");
			page.pressed = performance.now();
			await recovers(page);
			const names = requests(site).names.filter((n) => pattern.test("/repo/" + n) || /player|data/.test(n));
			t.notes.requests = names;
		},
	})),
	{
		id: "cancel-module",
		area: "Delivery",
		name: "Cancel while the player's code is on its way: nothing happens when it arrives, and the next Play uses it",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			const arrive = later();
			fail(site, player, { wait: arrive.promise });
			requests(site);
			await page.click("#play");
			await says(page, "status", /Getting the lesson ready/);
			await page.click("#cancel");
			is([await text(page, "status"), await text(page, "play")], ["Canceled", "Play"], "after Cancel");
			is(await page.evaluate(() => document.activeElement.id), "play", "the focus");
			arrive.done();
			await sleep(1500);
			is(requests(site).names, ["assets/lesson-player.js", "data/course-1.json"], "requests of the canceled Play");
			is([await text(page, "status"), await shown(page, "video")], ["Canceled", false], "after the code arrived");
			await page.click("#play");
			await plays(page, 0.3);
			once(t, requests(site).names);
			await healthy(page);
		},
	},
	{
		id: "cancel-data",
		area: "Delivery",
		name: "Cancel while the lesson's data is on its way, then Play twice in a row",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			const arrive = later();
			fail(site, data, { wait: arrive.promise });
			await page.click("#play");
			await until(page, "asking for the data", () => performance.getEntriesByType("resource").some((e) => /lesson-player/.test(e.name)));
			await sleep(200);
			await page.click("#cancel");
			arrive.done();
			await sleep(1000);
			is([await text(page, "status"), await shown(page, "video")], ["Canceled", false], "after Cancel");
			requests(site);
			// A press on a line while the lesson is on its way changes where it starts.
			await page.evaluate(() => {
				document.getElementById("play").click();
				document.querySelector("#line-2 button").click();
			});
			await plays(page, 10.6);
			once(t, requests(site).names);
			await healthy(page);
		},
	},
	{
		id: "fail-video",
		area: "Experience",
		name: "The video's files are missing: the page says so, and pressing again works",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			fail(site, film, { status: 404 }, Infinity);
			await page.click("#play");
			await says(page, "status", /^The lesson did not load: /);
			is([await shown(page, "video"), await shown(page, "poster")], [false, true], "video and picture are shown");
			site.fault = undefined;
			await recovers(page);
		},
	},
	{
		id: "fail-video-later",
		area: "Experience",
		name: "The connection breaks for good in the middle of the video: the place is kept, and a new visit goes on",
		run: async (t) => {
			const site = await t.site("repo");
			const context = await t.profile();
			const page = await t.page(context, site.url + "course/1/");
			const breaks = later();
			let cut = false;
			site.fault = (entry) => {
				if (!film.test(entry.path)) return;
				if (cut) return { lose: "request" };
				cut = true;
				return { cut: 120000, hold: breaks.promise };
			};
			await page.click("#play");
			await plays(page, 2.5);
			breaks.done();
			// The browser plays what it has and waits for more, or it gives up.
			await stands(page);
			t.notes.says = await text(page, "status");
			match(t.notes.says, /^(Playing|Paused|The video stopped loading\. Your place is kept\.)$/, "the text");
			const place = (await stored(page)).progress.position;
			ok(place >= 2000 && place < 15000, "the place is kept: " + place);
			ok(!(await shown(page, "goweb-stopped")), "the page stopped");
			t.notes.stoppedAt = place / 1000;
			site.fault = undefined;
			const again = await t.page(context, site.url + "course/1/");
			await again.click("#play");
			await plays(again, place / 1000 + 0.5);
		},
	},
	...[false, true].map((moved) => ({
		id: "fail-video-late" + (moved ? "-moved" : ""),
		area: "Experience",
		name: `The rest of the video comes 5 seconds late${moved ? ", after someone skipped in it" : ""}: the video waits for it and leaves nothing out`,
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			const rest = later();
			site.fault = (entry) => (film.test(entry.path) ? { stop: 120000, hold: rest.promise } : undefined);
			await page.click("#play");
			if (moved) {
				await plays(page, 1.5);
				await page.click("#line-0 button");
			}
			await plays(page, 2.5);
			await stands(page);
			await waits(t, page);
			await sleep(500);
			const at = await time(page);
			t.notes.waitedAt = +at.toFixed(1);
			ok(at < 8, "the video went on without its data to " + at);
			const since = performance.now();
			rest.done();
			await plays(page, at + 1);
			const left = (await time(page)) - at - (performance.now() - since) / 1000;
			ok(left < 0.5, `it left out ${left.toFixed(1)} s`);
			is(await text(page, "status"), "Playing", "the text");
			await healthy(page);
		},
	})),
	{
		id: "fail-video-ahead",
		area: "Experience",
		name: "Skipping to a part of the video that hasn't arrived yet: the video goes on there when it comes",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			const rest = later();
			site.fault = (entry) => (film.test(entry.path) ? { stop: 120000, hold: rest.promise } : undefined);
			await page.click("#play");
			await plays(page, 2.5);
			await page.click("#line-3 button");
			await says(page, "status", /^The video is waiting for data$/);
			rest.done();
			await plays(page, 17);
			is(await text(page, "status"), "Playing", "the text");
			await healthy(page);
		},
	},
	{
		id: "fail-video-stalled",
		area: "Correctness",
		name: "The server stops sending in the middle of the video, but keeps the connection: the page says so, and the next Play goes on from there",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			site.fault = (entry) => (film.test(entry.path) ? { stop: 120000, hold: new Promise(() => {}) } : undefined);
			await page.click("#play");
			await plays(page, 2.5);
			// Nothing arrives for 15 seconds after the last picture.
			await says(page, "status", /^The video stopped loading\. Your place is kept\.$/);
			const { position, done } = (await stored(page)).progress;
			t.notes.stoppedAt = position / 1000;
			ok(!done && position >= 2000 && position < 15000, "the place is kept: " + position);
			is([await shown(page, "video"), await shown(page, "poster")], [false, true], "video and picture are shown");
			site.fault = undefined;
			await page.click("#play");
			await plays(page, position / 1000 + 1);
			await beganAt(page, position / 1000);
			await healthy(page);
		},
	},
	{
		id: "fail-video-silent",
		area: "Correctness",
		name: "The server never answers for the video: the page says so, and pressing again works",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			fail(site, film, { wait: new Promise(() => {}) }, Infinity);
			await page.click("#play");
			await says(page, "status", "The lesson did not load: the video can't be played");
			site.fault = undefined;
			await recovers(page);
		},
	},
	{
		id: "fail-video-damaged",
		area: "Experience",
		name: "The video is damaged from some place on: the page says that it stopped, and the next Play goes on with the other format",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			site.fault = damaged(80000);
			await page.click("#play");
			// Safari looks at the whole file first, and then doesn't start it, without
			// a word. The page notices that after 15 seconds.
			const stopped = /^The video stopped loading|the video can't be played$/;
			await until(page, "a message, or the other format", (stopped) => {
				const v = document.getElementById("video");
				return RegExp(stopped).test(document.getElementById("status").textContent) || (/mp4/.test(v?.currentSrc) && !v.paused && v.currentTime > 0.1);
			}, stopped.source);
			// A browser that notices the damage before the first picture takes the other
			// file by itself, and the page has nothing to say.
			if (!stopped.test(await text(page, "status"))) {
				t.notes.how = "the browser took the other format before it started";
				await plays(page, 1);
				return beganAt(page, 0);
			}
			return other(t, page);
		},
	},
	{
		id: "fail-video-skip",
		area: "Experience",
		name: "Skipping to where the video is damaged: the lesson isn't called finished, and the next Play starts there with the other format",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			site.fault = damaged(200000);
			await page.click("#play");
			await until(page, "the video", () => document.getElementById("video")?.currentTime > 0.5 || /played$/.test(document.getElementById("status").textContent));
			if (!(await shown(page, "video"))) return "this browser doesn't start a file that is damaged later on";
			await page.click("#line-4 button");
			await says(page, "status", /^The video stopped loading/);
			return other(t, page, await page.evaluate(() => document.querySelector("#line-4 button").value / 1000));
		},
	},
	{
		id: "fail-video-again",
		area: "Experience",
		name: "The lesson plays again after its end: with the page's button, with the browser's controls, from a line of the transcript, and when the browser says wrong things about the end, or nothing",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			await page.evaluate(() => {
				// The browser's clock says that the video is at its end, until it is moved.
				globalThis.atEnd = (v) => {
					const back = () => delete v.ended && delete v.currentTime;
					Object.defineProperty(v, "ended", { get: () => true, configurable: true });
					Object.defineProperty(v, "currentTime", { get: () => v.duration, set: (at) => back() && (v.currentTime = at), configurable: true });
					return back;
				};
				// The browser stops the video and says that it is over.
				globalThis.stops = (v) => {
					v.addEventListener("pause", () => v.dispatchEvent(new Event("ended")), { once: true });
					v.pause();
				};
				// The browser's own controls start the video, and then something happens.
				globalThis.play = (then) => {
					const v = document.getElementById("video");
					v.addEventListener("playing", () => then(v), { once: true });
					v.play();
				};
			});
			await page.click("#play");
			await plays(page, 0.5);
			const ways = {
				button: () => page.click("#play"),
				controls: () => page.evaluate(() => void document.getElementById("video").play()),
				line: () => page.click("#line-2 button"),
				// What Safari does: it starts, and says at once that it is at the end.
				over: () => page.evaluate(() => play((v) => atEnd(v) && stops(v))),
				// What WebKit does on Linux: for a moment after it went back, its clock still
				// says that it is at the end. Or it stops at the beginning, and says that it is
				// over.
				late: () =>
					page.evaluate(() => {
						const again = ({ target: v }) => {
							setTimeout(atEnd(v), 100);
							v.dispatchEvent(new Event("timeupdate"));
						};
						document.getElementById("video").addEventListener("seeked", again, { once: true });
						document.getElementById("play").click();
					}),
				stops: () => page.evaluate(() => play(stops)),
			};
			t.notes.seconds = {};
			const finish = async () => {
				await page.evaluate(() => (document.getElementById("video").currentTime = 23.6));
				await says(page, "status", /finished/);
			};
			for (const [way, again] of Object.entries(ways)) {
				await finish();
				const start = performance.now();
				await again();
				const from = way == "line" ? await page.evaluate(() => document.querySelector("#line-2 button").value / 1000) : 0;
				await until(page, "playing again with " + way, (from) => {
					const v = document.getElementById("video");
					return !v.paused && v.currentTime > from + 0.5 && v.currentTime < 20 && document.getElementById("status").textContent == "Playing";
				}, from);
				t.notes.seconds[way] = +((performance.now() - start) / 1000).toFixed(1);
				ok((await stored(page)).progress.done, "the lesson no longer counts as finished");
			}
			// Safari may also stand still at the end, and say nothing.
			await page.evaluate(() => {
				const v = document.getElementById("video");
				const events = ["pause", "ended"];
				const stop = (e) => e.stopImmediatePropagation();
				for (const type of events) document.addEventListener(type, stop, true);
				Object.defineProperty(v, "paused", { get: () => false, configurable: true });
				v.pause = () => {
					for (const type of events) document.removeEventListener(type, stop, true);
					delete v.paused;
					delete v.pause;
					if (v.paused) v.dispatchEvent(new Event("pause"));
					else v.pause(); // this browser really does it
				};
			});
			await finish();
			// Someone who pauses it right after it started wants just that, also when the
			// browser is still on its way back to the beginning.
			await page.evaluate(() =>
				play((v) => {
					v.pause();
					setTimeout(() => v.dispatchEvent(new Event("seeked")), 30);
				}),
			);
			await says(page, "status", /^Paused$/);
			await sleep(1500);
			ok(await page.evaluate(() => document.getElementById("video").paused), "it went on after a pause");
			await page.click("#play");
			await plays(page, 1.5);
			await healthy(page);
		},
	},
	{
		id: "fail-offline",
		area: "Correctness",
		name: "Play without a connection: the page says so, and pressing again works once it is back",
		run: async (t) => {
			const site = await t.site("repo");
			const context = await t.profile();
			const page = await t.page(context, site.url + "course/1/");
			await context.setOffline(true);
			await page.click("#play");
			await says(page, "status", /^The lesson did not load: ./);
			t.notes.says = await text(page, "status");
			await context.setOffline(false);
			await recovers(page);
		},
	},
	{
		id: "fail-opening",
		area: "Delivery",
		name: "The page's own code doesn't load: the page asks for it again by itself, and says that something is missing if that doesn't help. Without JavaScript the text can be read, and there is a link to the video",
		run: async (t) => {
			const site = await t.site("repo");
			const code = /assets\/lesson-[0-9a-f]{16}\.js/;
			const changed = { change: (body) => Buffer.concat([Buffer.from("globalThis.changed = 1;"), body]) };
			const context = await t.profile();
			for (const fault of [changed, { status: 503 }, { lose: "request" }]) {
				fail(site, code, fault);
				const page = await t.page(context, site.url + "course/1/");
				// When a connection breaks, some browsers ask again before the page does.
				ok(site.log.filter((e) => code.test(e.path)).length > 1, "the page didn't ask again");
				await page.click("#play");
				await plays(page, 0.1);
				is(await page.evaluate(() => [globalThis.changed ?? 0, document.getElementById("goweb-waiting")]), [0, null], "changed code, and the message");
				await page.close();
				site.log.length = 0;
			}
			fail(site, code, changed, Infinity);
			const page = await (await t.profile({ scripts: [message] })).newPage();
			await page.goto(site.url + "course/1/");
			t.notes.toldAfter = await missing(page);
			is(await page.evaluate(() => [globalThis.changed ?? 0, document.getElementById("play").disabled, document.querySelectorAll("#transcript li").length]), [0, true, 5], "changed code, Play is off, lines of the transcript");
			// The message comes after four seconds, on a slow computer before the last attempt.
<<<<<<< HEAD
			await eventually("the last attempt", () => site.log.filter((e) => code.test(e.path) && e.status).length > 2).catch(async (e) => {
				throw Error(e.message + JSON.stringify(site.log.map((e) => [e.at, e.path, e.status, e.left, e.cut])) + (await page.evaluate(() => JSON.stringify([performance.now(), globalThis.errs, document.getElementById("goweb-code")?.outerHTML, document.getElementById("goweb-code")?.tries, document.readyState, performance.getEntriesByType("resource").map((x) => [x.name.slice(-40), Math.round(x.startTime), Math.round(x.responseEnd)])]))));
			});
=======
			await eventually("the last attempt", () => site.log.some((e) => /\?retry=\d+&retry=/.test(e.path) && e.status));
>>>>>>> fix
			site.fault = undefined;
			await page.click("#goweb-waiting a");
			await until(page, "opening the page again", () => document.getElementById("play")?.disabled == false);
			ok(!(await page.evaluate(() => document.getElementById("goweb-waiting"))), "the message is still there");
			// The server hears of it, once.
			const conform = await t.site("conform", { base: "/" });
			fail(conform, /\/page-/, { status: 404 }, Infinity);
			const other = await (await t.profile()).newPage();
			await other.goto(conform.url + "auto/");
			await eventually("the server hearing of the missing code", () => conform.log.some((e) => e.path == "/mistakes" && e.sent));
			match(conform.log.find((e) => e.path == "/mistakes").sent, /^The code of the page didn't come: http\S+\/auto\/page-[0-9a-f]{16}\.js\?retry=\d+&retry=\d+\n$/, "what the server heard");
			await sleep(2500);
			is(conform.log.filter((e) => /\/page-/.test(e.path)).length, 3, "requests for the missing code");
			const plain = await (await t.profile({ javaScriptEnabled: false })).newPage();
			await plain.goto(site.url + "course/1/");
			match(await plain.locator("noscript a").getAttribute("href"), /^\/repo\/media\/moon-[0-9a-f]{16}\.mp4$/, "the link to the video");
			ok(await plain.locator("#line-4").isVisible(), "the transcript is missing");
		},
	},
	{
		id: "fail-hanging",
		area: "Delivery",
		name: "The server takes the request for the page's code and never answers: it hears of that after 20 seconds, once, also for a page that another script puts into the document. The page still opens when the code comes",
		run: async (t) => {
			if (t.world.name == "safari") return "Safari's driver waits for the page's code before it does anything";
			const site = await t.site("conform", { base: "/" });
			let go;
			const hold = (name) => {
				const wait = new Promise((done) => (go = done));
				site.fault = ({ path }) => path.startsWith(`/parts/${name}/page-`) && { wait };
			};
			// The test says when 20 seconds are over.
			const clock = () => {
				const real = setTimeout;
				globalThis.late = [];
				globalThis.setTimeout = (f, ms, ...more) => (ms == 20000 ? late.push(f) : real(f, ms, ...more));
			};
			const page = await (await t.profile({ scripts: [clock] })).newPage();
			const told = () => site.log.filter((e) => e.path == "/mistakes").map((e) => e.sent);
			const over = async (n, times) => {
				await until(page, "waiting for 20 seconds", (n) => globalThis.late?.length > n, n);
				await page.evaluate((n) => late[n](), n);
				await sleep(200);
				await eventually("the server hearing of it", () => told().length >= times);
				is(told().length, times, "how often the server has heard of it");
			};
			const opens = async () => {
				await until(page, "the page's start", () => document.getElementById("goweb")?.dataset.run);
				await page.click("#button");
				await until(page, "what page code writes", () => document.getElementById("out").textContent);
			};
			const reported = (name) => match(told().at(-1), new RegExp(`^The code of the page didn't come within 20 seconds: /parts/${name}/page-[0-9a-f]{16}\\.js\n$`), "what the server heard");
			hold("Click");
			await page.goto(site.url + "parts/Click/", { waitUntil: "commit" });
			await over(0, 1);
			reported("Click");
			go();
			await opens();
			// Nobody hears of a page whose code is there.
			await page.goto(site.url + "parts/Click/");
			await opens();
			await over(0, 1);
			// The next page has 20 seconds of its own.
			hold("Early");
			await page.evaluate(async () => {
				const next = new DOMParser().parseFromString(await (await fetch("/parts/Early/")).text(), "text/html");
				const code = document.createElement("script"); // one that comes from a text doesn't run
				for (const { name, value } of next.getElementById("goweb-code").attributes) code.setAttribute(name, value);
				history.pushState("", "", "/parts/Early/");
				document.body.innerHTML = "";
				document.body.append(...next.body.childNodes);
				document.head.append(code);
			});
			await until(page, "the next page", () => late.length == 2);
			await over(0, 1);
			await over(1, 2);
			reported("Early");
			go();
			await opens();
		},
	},
	{
		id: "fail-old",
		area: "Experience",
		name: "A browser that is too old for the page's code: the page says so within five seconds, the server still gets the form that it understands, and what only page code understands isn't sent",
		run: async (t) => {
			const version = parseInt(t.world.browser.version());
			const old = version < { chromium: 85, firefox: 79 }[t.world.browser.browserType().name()];
			// Newer browsers get a word that none of them knows, and pages without digests,
			// because those would find first that the code is another one.
			const spoil = (site, more = "") => {
				site.fault = ({ path }) => {
					if (path == "/slow.png") return { wait: 2500 };
					if (!old && /\.js/.test(path)) return { change: (body) => Buffer.concat([Buffer.from("let a = #b;"), body]) };
					if (/\/$/.test(path)) return { change: (body) => Buffer.from(body.toString().replace(old ? "" : / integrity="[^"]*"/, "").replace("</html>", more + "</html>")) };
				};
			};
			const context = await t.profile({ scripts: [message] });
			const page = await context.newPage();
			const site = await t.site("repo");
			spoil(site);
			await page.goto(site.url + "course/1/");
			t.notes.toldAfter = await missing(page);
			is(await page.evaluate(() => [document.getElementById("play").disabled, document.querySelectorAll("#transcript li").length]), [true, 5], "Play is off, lines of the transcript");
			ok(!(await shown(page, "goweb-stopped")), "the page says that it stopped");

			const landing = await t.program("/", t.world.landing, "--addr", "127.0.0.1:0");
			spoil(landing);
			await page.goto(landing.url);
			await missing(page);
			// Without page code, the browser itself asks for what is missing.
			for (const [id, value] of Object.entries({ name: "A reader", mail: "reader@example.org", pages: "48", copies: "20" })) await page.fill("#" + id, value);
			await page.click("input[value=other]");
			await page.click("#send");
			await page.waitForURL(/\/orders/);
			match(await text(page, "wish-wrong"), /what kind of book it is/, "what the server says");

			// A picture that takes its time holds up the end of this page, and nobody has to hear
			// of the same mistake again until then.
			const conform = await t.site("conform", { base: "/" });
			spoil(conform, '<img src="/slow.png">');
			const count = () => {
				globalThis.mistakes = 0;
				addEventListener("error", (e) => (mistakes += e.message ? 1 : 0));
			};
			const last = await (await t.profile({ scripts: [count] })).newPage();
			await last.goto(conform.url + "parts/Pressed/");
			ok(conform.log.some((e) => e.path == "/slow.png"), "the picture is missing");
			is(await last.evaluate(() => [document.readyState, mistakes]), ["complete", 1], "the page, and how often it heard of the mistake");
			await last.fill("#text", "typed");
			await last.click("#second");
			const mistake = () => conform.log.find((e) => e.path == "/mistakes")?.sent;
			await eventually("the server hearing of it", mistake);
			match(mistake(), /SyntaxError/, "what the server heard");
			await sleep(500);
			is(await last.evaluate(() => [location.pathname, document.getElementById("text").value]), ["/parts/Pressed/", "typed"], "the address and the field");
		},
	},
	{
		id: "fail-disk",
		area: "Experience",
		name: "A page that is opened from the disk, where most browsers don't run its code: it says so within five seconds, and the console says what it needs",
		run: async (t) => {
			const { program, out, browser } = t.world;
			// Safari shows its driver "outside the sandbox" in place of the file.
			if (program || browser.phone || browser.browserType().name() == "safari") return "only a person can open a file of the disk in this browser";
			const note = `<script>globalThis.qa = { said: [] }; console.error = (x) => qa.said.push(x); (${message})();</script>`;
			const folder = mkdtempSync(join(out, "disk-"));
			cpSync(join(out, "sites", "repo", "assets"), join(folder, "assets"), { recursive: true });
			const context = await t.profile();
			const page = await context.newPage();
			// The addresses of an export start with its base, and its style sheet has a
			// digest, so there isn't even a style sheet then. Other pages can have one.
			for (const [name, base] of [["page.html", "/repo/"], ["beside.html", "./"]]) {
				let html = readFileSync(join(out, "sites", "repo", "course", "1", "index.html"), "utf8").replace("<head>", "<head>" + note);
				if (base == "./") html = html.replaceAll('"/repo/', '"./').replace(/(<link rel="stylesheet" [^>]*) integrity="[^"]*"/, "$1");
				writeFileSync(join(folder, name), html);
				await page.goto(pathToFileURL(join(folder, name)).href);
				await until(page, "the message or the code", () => qa.told || !document.getElementById("goweb-waiting"));
				const runs = await page.evaluate(() => !document.getElementById("goweb-waiting"));
				is(await page.evaluate(() => document.getElementById("play").disabled), !runs, "Play is off");
				if (runs) {
					is(base, "./", "the addresses of a page that finds its code");
					t.notes.beside = "this browser runs code that lies beside the page";
					continue;
				}
				if (base == "./") t.notes.toldAfter = await missing(page);
				else await until(page, "the message", () => qa.told < 5);
				match((await page.evaluate(() => qa.said)).join(), /^[^,]* only when it comes from a web server\.$/, "what the console says");
			}
		},
	},
	{
		id: "trusted",
		area: "Delivery",
		name: "A page that only takes the addresses of scripts from policies with a name (Trusted Types) opens at the second attempt, and gets the code that comes later",
		run: async (t) => {
			if (t.world.program) return "such a page also refuses the scripts that lead a browser without a driver";
			const site = await t.site("repo");
			const demand = `<meta http-equiv="Content-Security-Policy" content="require-trusted-types-for 'script'; trusted-types goweb goweb-first">`;
			let first = true;
			site.fault = ({ path }) => {
				if (/\/$/.test(path)) return { change: (body) => Buffer.from(body.toString().replace("<head>", "<head>" + demand)) };
				if (!/assets\/lesson-[0-9a-f]{16}\.js/.test(path) || !first) return;
				first = false;
				return { status: 503 };
			};
			const page = await t.page({}, site.url + "course/1/");
			await page.click("#play");
			await plays(page, 0.1);
			t.notes.demands = await page.evaluate(() => {
				if (!globalThis.trustedTypes) return "this browser doesn't know Trusted Types";
				try {
					document.createElement("script").src = "x";
				} catch {
					return "policies";
				}
				return "nothing";
			});
			ok(t.notes.demands != "nothing", "the browser didn't demand a policy");
		},
	},
	{
		id: "nonce",
		area: "Delivery",
		name: "A page whose server only trusts scripts with a nonce opens at the second attempt, and gets the code that comes later",
		run: async (t) => {
			const site = await t.site("conform", { base: "/" });
			site.nonce = "b25jZQ==";
			let first = true;
			site.fault = ({ path }) => {
				if (!/\/page-[0-9a-f]{16}\.js/.test(path) || !first) return;
				first = false;
				return { status: 503 };
			};
			const page = await t.page({}, site.url + "parts/Nonce/");
			await until(page, "the page's start", () => document.getElementById("goweb-code").src.includes("retry="));
			await page.click("#button");
			await until(page, "the code that comes later", () => /one: the first twin/.test(document.getElementById("out").textContent));
			ok(!first, "the first attempt has to fail");
			const ran = await page.evaluate(() => {
				document.head.append(Object.assign(document.createElement("script"), { textContent: "globalThis.ran = true" }));
				return Boolean(globalThis.ran);
			});
			ok(!ran, "a script without the nonce ran");
		},
	},
	{
		id: "told",
		area: "Experience",
		name: "Whatever is late, the page says so within five seconds, and works when it comes: its own code, the code of the player, the search and the 3D model, the lesson's data, the list of courses, and the video",
		run: async (t) => {
			const play = [(page) => page.click("#play"), "status", (page) => plays(page, 0.3)];
			const search = [(page) => page.locator("#query").pressSequentially("moon"), "count", (page) => says(page, "count", /^1 course$/)];
			const cases = {
				"the player's code": ["course/1/", player, ...play],
				"the lesson's data": ["course/1/", data, ...play],
				"the video": ["course/1/", film, ...play],
				"the 3D model": ["course/1/", /lesson-scene-/, (page) => page.click("#open-scene"), "scene-status", (page) => until(page, "the model or its picture", () => document.getElementById("phase").textContent)],
				"the search": ["", /home-search-/, ...search],
				"the list of courses": ["", /catalog-/, ...search],
				// The time counts from the click or the letter, and not from one file to the next.
				"the player's code and then the video": ["course/1/", film, ...play, player],
				"the search and then the list of courses": ["", /catalog-/, ...search, /home-search-/],
			};
			t.notes.seconds = {};
			for (const [what, [path, pattern, act, id, works, before]] of Object.entries(cases)) {
				// In Safari, all profiles have the same files, except from another address.
				const site = await t.site("repo");
				const context = await t.profile();
				const page = await t.page(context, site.url + path);
				const arrive = later();
				// What is late comes as soon as the page has said so. The page tells the
				// server that, because it soon gives up, and this program can look too late.
				site.fault = (entry) => {
					if (/\?told$/.test(entry.path)) arrive.done();
					if (before?.test(entry.path)) return { wait: sleep(3000) };
					return pattern.test(entry.path) ? { wait: arrive.promise } : undefined;
				};
				await page.evaluate((id) => {
					for (const on of ["click", "input"]) addEventListener(on, () => (qa.asked ??= performance.now()), true);
					const e = document.getElementById(id);
					new MutationObserver(() => {
						if (qa.told || !/longer than usual/.test(e.textContent)) return;
						qa.told = (performance.now() - qa.asked) / 1000;
						fetch("?told");
					}).observe(e, { childList: true, characterData: true, subtree: true });
				}, id);
				await act(page);
				await until(page, "saying that something is late: " + what, () => qa.told);
				const seconds = await page.evaluate(() => qa.told);
				t.notes.seconds[what] = +seconds.toFixed(1);
				ok(seconds < 5, `the page said after ${seconds} s that ${what} is late`);
				await works(page);
				site.fault = undefined;
				ok(!/longer than usual/.test(await text(page, id)), `the page still says that ${what} is late`);
				await healthy(page);
				await context.close();
			}
			// After a failure the five seconds begin again.
			const other = await t.site("conform", { base: "/" });
			const late = [{ status: 503 }, undefined, { wait: new Promise(() => {}) }]; // the second only asks whether the file is there
			other.fault = (entry) => (/\/page-late-/.test(entry.path) ? late.shift() : undefined);
			const again = await (await t.profile({ record: true })).newPage();
			await again.goto(other.url + "auto/");
			const news = (what) =>
				again.evaluate(async (what) => {
					const from = performance.now();
					dispatchEvent(new Event("both"));
					while (!gowebSteps.some(([name, load]) => name == "loading" && load[what])) await new Promise((done) => setTimeout(done, 20));
					return (performance.now() - from) / 1000;
				}, what);
			await until(again, "opening the page", () => globalThis.gowebSteps?.length > 0);
			await news("Failed");
			await sleep(2000);
			t.notes.seconds["the second attempt"] = +(await news("Slow")).toFixed(1);
			ok(Math.abs(t.notes.seconds["the second attempt"] - 4.3) < 0.7, `the page said after ${t.notes.seconds["the second attempt"]} s that the second attempt is late`);

			// Safari's driver waits for the page's code before it does anything.
			if (t.world.name == "safari") return;
			const arrive = later();
			const site = await t.site("repo");
			site.fault = (entry) => (/assets\/lesson-[0-9a-f]{16}\.js/.test(entry.path) ? { wait: arrive.promise } : undefined);
			const page = await (await t.profile({ scripts: [message] })).newPage();
			await page.goto(site.url + "course/1/", { waitUntil: "commit" });
			t.notes.seconds["the page's code"] = await missing(page);
			arrive.done();
			await until(page, "opening the page", () => document.getElementById("play").disabled == false);
			ok(!(await page.evaluate(() => document.getElementById("goweb-waiting"))), "the message is still there");
		},
	},
	{
		id: "fail-search",
		area: "Delivery",
		name: "The search or the list of courses doesn't load: the page says so, and typing again works",
		run: async (t) => {
			for (const [pattern, status, message] of [
				[/home-search-/, 500, /^The search did not load: /],
				[/catalog-/, 503, /^The list of courses did not load: HTTP 503/],
			]) {
				const site = await t.site("repo");
				const page = await t.page({}, site.url);
				fail(site, pattern, { status });
				await page.locator("#query").pressSequentially("m");
				await says(page, "count", message);
				await page.locator("#query").pressSequentially("oon");
				await says(page, "count", /^1 course$/);
				ok(!(await shown(page, "goweb-stopped")), "the page stopped");
			}
		},
	},
	{
		id: "fail-scene",
		area: "Experience",
		name: "The 3D model doesn't load: the lesson still plays, and the model can be opened again",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			fail(site, /lesson-scene-/, { lose: "request" }, Infinity);
			await page.click("#open-scene");
			await says(page, "scene-status", /^The lesson did not load: ./);
			await page.click("#play");
			await plays(page, 0.3);
			site.fault = undefined;
			await page.click("#open-scene");
			await until(page, "the model or its picture", () => document.getElementById("phase").textContent || document.getElementById("picture").naturalWidth);
			ok(!(await shown(page, "goweb-stopped")), "the page stopped");
		},
	},
	{
		id: "storage-damaged",
		area: "Correctness",
		name: "What the browser stored is damaged, old or changed by hand: the lesson starts from the beginning",
		run: async (t) => {
			const site = await t.site("repo");
			const page = await t.page({}, site.url + "course/1/");
			const good = { course: 1, position: 9000, done: false, version: 3, key: "k" };
			const texts = [
				[JSON.stringify({ progress: good }), "Continue from 0:09"],
				...["", "null", "[]", "{", "\u0000", "\ud800", '{"progress":5}', "x".repeat(100000), "[".repeat(20000)].map((x) => [x, "Play"]),
				...[{ course: 2 }, { position: -1 }, { position: 24001 }, { position: 1.5 }, { position: 1e300 }, { position: "9000" }, { version: 0 }, { key: "" }, { key: "k".repeat(65) }].map((x) => [JSON.stringify({ progress: { ...good, ...x } }), "Play"]),
				// Numbers that Go can hold, but no browser.
				...["position", "version"].flatMap((x) => ["9007199254740993", "9007199254740991", "-9223372036854775808"].map((n) => [JSON.stringify({ progress: good }).replace(RegExp(`"${x}":\\d+`), `"${x}":${n}`), "Play"])),
			];
			// The page makes the long texts itself: Safari's driver seems to cut them off sometimes.
			const short = (value) => (value.length > 1000 ? [value[0], value.length] : [value, 1]);
			for (const [value, want] of texts) {
				await page.evaluate(([part, times]) => localStorage.setItem("goweb /repo/course/1/", part.repeat(times)), short(value));
				await page.reload();
				await until(page, "opening the page", () => !document.getElementById("play").disabled);
				is(await text(page, "play"), want, "the button after " + value.slice(0, 80));
			}
			// Another tab can also write anything.
			for (const [value] of texts) {
				await page.evaluate(([part, times]) => dispatchEvent(new StorageEvent("storage", { key: "goweb /repo/course/1/", newValue: part.repeat(times) })), short(value));
			}
			await page.click("#play");
			await plays(page, 0.3);
			await healthy(page);
			t.notes.cases = texts.length;
		},
	},
	{
		id: "storage-blocked",
		area: "Correctness",
		name: "The browser stores nothing, or its storage is full: the page says so, and the lesson plays",
		run: async (t) => {
			const site = await t.site("repo");
			const block = () => Object.defineProperty(globalThis, "localStorage", { get: () => { throw new DOMException("denied", "SecurityError"); } });
			let page = await t.page({ scripts: [block] }, site.url + "course/1/");
			is(await text(page, "status"), "Your browser does not let this page remember your place", "the message");
			await page.click("#play");
			await plays(page, 2.5);
			await pause(page);
			is(await text(page, "play"), "Continue from " + clock(await time(page)), "the button");
			await healthy(page);

			page = await t.page({}, site.url + "course/1/");
			await page.evaluate(() => {
				for (let size = 1 << 22; size >= 1; ) {
					try {
						localStorage.setItem("fill" + size + Math.random(), "x".repeat(size));
					} catch {
						size = size >> 1;
					}
				}
			});
			await page.click("#play");
			await says(page, "status", /does not let this page remember/);
			await plays(page, 2.5);
			await healthy(page);
		},
	},
	{
		id: "tabs",
		area: "Correctness",
		name: "The same lesson in two tabs: a tab that waits follows, and a tab that plays keeps its own place",
		run: async (t) => {
			const site = await t.site("repo");
			const context = await t.profile();
			const a = await t.page(context, site.url + "course/1/");
			const b = await t.page(context, site.url + "course/1/");
			await a.bringToFront();
			await a.click("#play");
			await plays(a, 2.5);
			await says(b, "status", /in another tab/);
			await pause(a);
			await says(b, "play", RegExp(`^Continue from ${clock(await time(a))}$`));
			await b.bringToFront();
			await b.click("#line-3 button");
			await plays(b, 16.2);
			await says(a, "play", /Continue from 0:16/);
			// The paused video of the first tab moved, too.
			await until(a, "moving the paused video", () => document.getElementById("video").currentTime >= 16);
			ok((await time(b)) > 16, "the second tab lost its place");
			await healthy(a);
			await healthy(b);
		},
	},
];
