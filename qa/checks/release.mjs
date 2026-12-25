// New releases, and going back to an old one, while pages are open.
import { rmSync } from "node:fs";
import { join } from "node:path";
import { healthy, is, plays, requests, run, says, shown, text } from "../lib.mjs";

/** An export that later releases go to. Each release has other code. */
const releases = async (t, id) => {
	const dir = join(t.world.out, "sites", id + "-" + t.world.name);
	rmSync(dir, { recursive: true, force: true });
	rmSync(dir + ".manifest.json", { force: true });
	const write = (...args) => run(t.world.goweb, "export", "--base", "/repo/", ...args, "--out", dir);
	await write();
	const site = await t.site(id + "-" + t.world.name);
	return { dir, site, write };
};
const code = (site) => site.log.filter((e) => /lesson-player-/.test(e.path)).map((e) => /player-([0-9a-f]+)/.exec(e.path)[1]);

export default [
	{
		id: "release",
		area: "Release",
		name: "A page of the old release that is still open works after the new release, and after going back, a page of the new one works, too",
		run: async (t) => {
			const { dir, site, write } = await releases(t, "release");
			const old = await t.page({}, site.url + "course/1/");
			await write("--readable"); // the same site with other files
			const young = await t.page({}, site.url + "course/1/");
			requests(site);
			await old.click("#play");
			await plays(old, 0.3);
			await healthy(old);
			await run(t.world.goweb, "rollback", "--out", dir);
			await young.click("#play");
			await plays(young, 0.3);
			await healthy(young);
			const back = await t.page({}, site.url + "course/1/");
			await back.click("#play");
			await plays(back, 0.3);
			await healthy(back);
			const [a, b, ...last] = code(site); // the last page may have it already
			is([a != b, last.every((c) => c == a)], [true, true], "each page uses the code of its own release");
			t.notes.code = [a, b, ...last];
		},
	},
	{
		id: "release-gone",
		area: "Release",
		name: "A page that stayed open longer than its files are kept says that there is a newer version, and loading it again helps",
		run: async (t) => {
			const { site, write } = await releases(t, "gone");
			const page = await t.page({}, site.url + "course/1/");
			for (const args of [["--readable"], ["--delivery", "bundle"], ["--readable", "--delivery", "bundle"]]) await write(...args);
			await page.click("#play");
			await says(page, "status", /^There is a newer version of this page\./);
			is(await shown(page, "goweb-stopped"), false, "the page stopped");
			site.maxAge = 0;
			await page.goto(site.url + "?again");
			const again = await t.page({}, site.url + "course/1/");
			is(await text(again, "play"), "Play", "the button");
			await again.click("#play");
			await plays(again, 0.3);
			await healthy(again);
		},
	},
];
