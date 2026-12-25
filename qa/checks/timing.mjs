// How long things take. The network is simulated by the test server: every
// answer starts after a delay, and all answers share one line.
import { ok, sleep } from "../lib.mjs";

const lines = {
	none: { name: "no network in between", delay: 0, rate: 0 },
	fast: { name: "165 ms and 9 Mbit/s", delay: 165, rate: 9e6 / 8 },
	slow: { name: "560 ms and 1.6 Mbit/s", delay: 560, rate: 1.6e6 / 8 },
};
const middle = (list) => list.sort((a, b) => a - b)[list.length >> 1];

export default Object.entries(lines).flatMap(([line, { name, delay, rate }]) =>
	["auto", "bundle"].map((mode) => ({
		id: `time-${line}-${mode}`,
		area: "Experience",
		alone: true,
		sites: [mode + "-1"],
		name: `Time with ${name}, ${mode == "auto" ? "automatic loading" : "one bundle"}`,
		run: async (t) => {
			const runs = [];
			for (let i = 0; i < 5; i++) {
				const site = await t.site(mode + "-1"); // an address that no cache knows
				Object.assign(site, { delay, rate });
				const context = await t.profile();
				const page = await t.page(context, site.url + "course/1/");
				await sleep(300);
				await page.click("#play");
				await page.waitForFunction(() => globalThis.qa.marks.frame, undefined, { timeout: 30000 });
				runs.push(
					await page.evaluate(() => {
						const { marks, ready } = globalThis.qa;
						const load = (pattern) => performance.getEntriesByType("resource").find((e) => pattern.test(e.name));
						const paint = performance.getEntriesByName("first-contentful-paint")[0];
						const [code, data] = [load(/lesson-player/), load(/data\/course-1/)];
						return {
							text: paint?.startTime,
							usable: ready,
							click: marks.shown - marks.click,
							picture: marks.frame - marks.click,
							code: code && code.responseEnd - code.startTime,
							data: data.responseEnd - data.startTime,
						};
					}),
				);
				await context.close();
			}
			const result = {};
			for (const key of Object.keys(runs[0])) {
				const list = runs.map((r) => r[key]).filter((x) => x != null);
				if (list.length) result[key] = Math.round(middle(list));
			}
			t.notes = { milliseconds: result, runs: runs.length };
			ok(result.click < 100, `the answer to a click took ${result.click} ms`);
		},
	})),
);
