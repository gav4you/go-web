// The same lesson with the native Go server, which keeps the place.
import { clock, eventually, healthy, is, match, ok, pause, plays, requests, says, shown, sleep, text, time, until } from "../lib.mjs";

const saves = (site) => site.log.filter((e) => e.method == "PUT").map((e) => ({ status: e.status, ...JSON.parse(e.sent) }));

/** What the server has, from the page that it writes. */
const kept = async (site) => {
	const page = await (await fetch(site.url + "course/1/")).text();
	return JSON.parse(/id="goweb-data">(.*?)<\/script>/s.exec(page)[1]).stored;
};

/** Waits until the server has the place where a video stands. */
const arrives = async (site, page) => {
	const place = Math.round((await time(page)) * 1000);
	await eventually(() => `having the place ${place} on the server after ${JSON.stringify(saves(site))}`, async () => (await kept(site)).position == place);
	return place;
};

const lost = [
	["request", "Saving the place gets lost on the way to the server", { lose: "request" }, 0],
	["answer", "The server saves the place, but its answer gets lost", { lose: "answer" }, 1],
	["error", "Saving the place gets an error 500", { status: 500 }, 1],
	["slow", "The server doesn't answer in 8 seconds", { wait: new Promise(() => {}) }, 0],
];

export default [
	{
		id: "native-resume",
		apart: true,
		area: "Native and static",
		name: "With the Go server another browser goes on from the same place, and the place is kept when the page is left while the video plays",
		run: async (t) => {
			const site = await t.native();
			// Nothing was saved for a while when the code for that arrives.
			site.fault = (e) => (/lesson-sync-/.test(e.path) ? { wait: 1500 } : undefined);
			const page = await t.page({}, site.url + "course/1/");
			await page.click("#play");
			await plays(page, 3);
			await page.goto(site.url); // leaves while it plays
			await eventually(() => "storing the last moment after " + JSON.stringify(saves(site)), () => saves(site).at(-1)?.position >= 3000);
			await sleep(500);
			const list = saves(site);
			ok(list.every((s, i) => s.status == 200 && s.version == i + 1), "saves: " + JSON.stringify(list));
			const place = (await kept(site)).position;
			is(place, list.at(-1).position, "the place on the server");

			const other = await t.page({}, site.url + "course/1/");
			await says(other, "play", RegExp(`^Continue from ${clock(place / 1000)}$`));
			await other.click("#play");
			await plays(other, place / 1000 + 0.2);
			await pause(other);
			await arrives(site, other);
			await says(other, "server", /^Your place is saved on the server$/);
			await healthy(other);
			t.notes.saves = saves(site).length;
		},
	},
	{
		id: "native-same",
		area: "Native and static",
		name: "The Go server and the plain files give the same page code and the same lesson",
		run: async (t) => {
			const [files, server] = [await t.site("repo"), await t.native()];
			const get = async (url) => (await fetch(url)).text();
			const [a, b] = [await get(files.url + "course/1/"), await get(server.url + "course/1/")];
			const script = (page) => /<script type="module" [^>]*src="([^"]+)"/.exec(page)[1];
			is(script(b), script(a), "the opening module");
			const data = JSON.parse(/id="goweb-data">(.*?)<\/script>/s.exec(a)[1]);
			is(JSON.parse(await get(server.url + "api/courses/1")), JSON.parse(await get(files.origin + data.lesson)), "the lesson's data");
		},
	},
	...lost.map(([id, name, fault, before]) => ({
		id: "native-" + id,
		area: "Correctness",
		name: `${name}: the page says so and doesn't try again by itself, and "Send again" saves it once`,
		run: async (t) => {
			const site = await t.native();
			const page = await t.page({}, site.url + "course/1/");
			let broken = true;
			site.fault = (e) => (e.method == "PUT" && broken ? fault : undefined);
			await page.click("#play");
			await plays(page, 2.4);
			await pause(page);
			await says(page, "server", /^Your place is saved in this browser, but not on the server yet\. ./);
			t.notes.says = await text(page, "server");
			const first = saves(site);
			// A browser may repeat a request by itself when the connection breaks. It
			// is the same change then, so the server counts it once.
			ok(first.every((s) => s.key == first[0].key), "different changes were sent: " + JSON.stringify(first));
			is((await kept(site)).version, before, "changes on the server");
			await sleep(1500);
			is(saves(site).length, first.length, "saves without a press");
			broken = false;
			const place = await time(page);
			await page.click("#send");
			await says(page, "server", /^Your place is saved on the server$/);
			const now = await kept(site);
			is(now.position, Math.round(place * 1000), "the place on the server");
			t.notes.sent = saves(site).map((s) => [s.key.replace(/^.*-/, "change "), s.version, s.status]);
			await sleep(300);
			is(await shown(page, "send"), false, "the button is shown");
			ok(!(await shown(page, "goweb-stopped")), "the page stopped");
		},
	})),
	{
		id: "native-twice",
		area: "Correctness",
		name: "Pressing \"Send again\" several times before the answer comes sends one change",
		run: async (t) => {
			const site = await t.native();
			const page = await t.page({}, site.url + "course/1/");
			let fault = { lose: "answer" };
			site.fault = (e) => (e.method == "PUT" ? fault : undefined);
			await page.click("#play");
			await plays(page, 2.2);
			await pause(page);
			await says(page, "server", /not on the server yet/);
			const before = saves(site).length;
			fault = { wait: 300 };
			await page.evaluate(() => {
				for (let i = 0; i < 5; i++) document.getElementById("send").click();
			});
			await says(page, "server", /^Your place is saved on the server$/);
			// The first change is known to the server already, so the newest follows it.
			ok(saves(site).length - before <= 2, "saves: " + JSON.stringify(saves(site)));
			const versions = saves(site).filter((s) => s.status == 200).map((s) => s.version);
			is(versions, [...new Set(versions)], "versions that were taken");
		},
	},
	...["mine", "theirs"].map((choice) => ({
		id: "native-conflict-" + choice,
		apart: true,
		area: "Correctness",
		name: `Two browsers save different places: the second is asked, and chooses ${choice == "mine" ? "its own" : "the other one"}`,
		run: async (t) => {
			const site = await t.native();
			const a = await t.page({}, site.url + "course/1/");
			const b = await t.page({}, site.url + "course/1/");
			await a.click("#line-1 button");
			await plays(a, 5.2);
			await pause(a);
			const theirs = await arrives(site, a);
			await b.click("#line-3 button");
			await plays(b, 16.2);
			await says(b, "server", `^The server has another place for this lesson: ${clock(theirs / 1000)}$`);
			await plays(b, 18.5);
			is((await kept(site)).position, theirs, "the place on the server while the person is asked");
			await b.click("#" + choice);
			if (choice == "mine") {
				await says(b, "server", /^Your place is saved on the server$/);
				await pause(b);
				await arrives(site, b);
			} else {
				// The video that plays goes there, too.
				await until(b, "going to the other place", (at) => Math.abs(qa.began - at) < 1, theirs / 1000);
				await plays(b, theirs / 1000 + 0.3);
			}
			is([await shown(b, "mine"), await shown(b, "theirs")], [false, false], "the buttons are shown");
			ok(!(await shown(b, "goweb-stopped")), "the page stopped");
		},
	})),
	{
		id: "native-module",
		area: "Delivery",
		name: "The code that saves the place on the server doesn't load: the page says so, and \"Send again\" gets it",
		run: async (t) => {
			const site = await t.native();
			const page = await t.page({}, site.url + "course/1/");
			let broken = true;
			site.fault = (e) => (/lesson-sync-/.test(e.path) && broken ? { status: 503 } : undefined);
			await page.click("#play");
			await plays(page, 2.3);
			await pause(page);
			await says(page, "server", /not on the server yet\. ./);
			is(await text(page, "play"), "Continue from " + clock(await time(page)), "the button");
			broken = false;
			await page.click("#send");
			await says(page, "server", /^Your place is saved on the server$/);
			t.notes.requests = requests(site).names.filter((n) => /sync/.test(n));
		},
	},
];
