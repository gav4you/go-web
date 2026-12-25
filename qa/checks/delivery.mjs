// What a page downloads, and when.
import { cpSync, rmSync } from "node:fs";
import { join } from "node:path";
import { healthy, is, ok, pause, plays, requests, run, says, sleep, until } from "../lib.mjs";

const modules = { auto: ["assets/lesson-player.js"], bundle: [] };
const opening = ["assets/lesson.js", "assets/style.css", "course/1/", "media/moon.webp"];

// The browser asks for a video in parts, and its size is up to the browser. So
// the video is counted on its own.
const film = (list) => ({ requests: list.length, bytes: list.reduce((sum, x) => sum + x.bytes, 0), ranges: list.map((x) => x.range ?? "all"), files: [...new Set(list.map((x) => x.file))] });

export default [
	...["auto", "bundle"].flatMap((mode) =>
		[1, 100, 10000].map((courses) => ({
			id: `delivery-${mode}-${courses}`,
			area: "Delivery",
			sites: [`${mode}-${courses}`],
			name: `${mode == "auto" ? "Automatic loading" : "One bundle"}, ${courses.toLocaleString("en")} course${courses > 1 ? "s" : ""}: opening, 30 s idle, first and second Play, second visit`,
			run: async (t) => {
				const site = await t.site(`${mode}-${courses}`);
				const context = await t.profile({ keeps: true });
				const page = await t.page(context, site.url + "course/1/");
				const n = (t.notes = { log: site.log });
				await sleep(500);
				const cold = requests(site);
				is(cold.names, opening, "requests on opening");
				is(cold.video, [], "video before Play");
				n.opening = { requests: cold.names.length, bytes: cold.bytes, script: cold.script };

				await sleep(30000);
				is(requests(site), { names: [], bytes: 0, script: 0, video: [] }, "requests in 30 s without doing anything");

				await page.click("#play");
				await plays(page, 1);
				const first = requests(site);
				is(first.names, [...modules[mode], "data/course-1.json"], "requests on the first Play");
				is(film(first.video).files.length, 1, "video files");
				n.firstPlay = { requests: first.names.length, bytes: first.bytes, script: first.script };
				n.video = film(first.video);

				await pause(page);
				await page.click("#play");
				await plays(page, 1.5);
				await page.evaluate(() => (document.getElementById("video").currentTime = 23.6));
				await says(page, "status", /finished/, 20000);
				await page.click("#play");
				await plays(page, 0.5);
				const second = requests(site);
				is(second.names, [], "requests on playing again");
				n.videoAgain = film(second.video);
				await healthy(page);
				await page.close();

				const again = await t.page(context, site.url + "course/1/");
				await again.click("#play");
				await plays(again, 0.5);
				const warm = requests(site);
				is(warm.bytes, 0, `bytes on a second visit (${warm.names})`);
				n.secondVisit = { requests: warm.names.length, bytes: warm.bytes };
			},
		})),
	),
	{
		id: "delivery-search",
		area: "Delivery",
		sites: ["auto-10000"],
		name: "The home page of 10,000 courses fetches their list on the first search, and once",
		run: async (t) => {
			const site = await t.site("auto-10000");
			const page = await t.page({}, site.url);
			await sleep(500);
			const cold = requests(site);
			is(cold.names, ["assets/home.js", "assets/style.css", "home page", "media/bridge.webp", "media/moon.webp", "media/sound.webp"], "requests on opening");
			await page.locator("#query").pressSequentially("practice 999", { delay: 40 });
			await says(page, "count", /^13 courses$/);
			const search = requests(site);
			is(search.names, ["assets/catalog.json", "assets/home-search.js"], "requests on the first search");
			await page.fill("#query", "10000");
			await says(page, "count", /^1 course$/);
			is(await page.getAttribute("#link-0", "href"), "/repo/course/10000/", "the result");
			is(requests(site).names, [], "requests on the next search");
			await healthy(page);
			await page.click("#link-0");
			await until(page, "opening the course", () => /Practice course 10000/.test(document.title));
			t.notes = { opening: cold.bytes, script: cold.script, search: search.bytes };
		},
	},
	{
		id: "delivery-change",
		area: "Delivery",
		name: "A new release that adds a course: someone who visits another course downloads nothing again",
		run: async (t) => {
			const dir = join(t.world.out, "sites", "change-" + t.world.name);
			rmSync(dir, { recursive: true, force: true });
			cpSync(join(t.world.out, "sites", "repo"), dir, { recursive: true });
			cpSync(join(t.world.out, "sites", "repo.manifest.json"), dir + ".manifest.json");
			const site = await t.site("change-" + t.world.name);
			site.maxAge = 0; // as if the ten minutes of GitHub Pages were over
			const context = await t.profile({ keeps: true });
			const visit = async () => {
				const page = await t.page(context, site.url + "course/1/");
				await page.click("#play");
				await plays(page, 0.5);
				await page.close();
				return requests(site);
			};
			const before = await visit();
			ok(before.bytes > 10000, "the first visit downloads the page");
			await run(t.world.goweb, "export", "--base", "/repo/", "--courses", "4", "--out", dir);
			const after = await visit();
			is(after.bytes, 0, `bytes after the release (${after.names})`);
			t.notes = { before: before.bytes, after: after.bytes, asked: after.names };
			const page = await t.page(context, site.url + "course/4/");
			is(await page.title(), "Practice course 4: Why the Moon changes shape", "the new course");
		},
	},
];
