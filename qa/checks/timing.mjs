// How long things take. The network is simulated by the test server: every
// answer starts after a delay, and all answers share one line.
import os from "node:os";
import { ok, sleep } from "../lib.mjs";

const lines = {
	none: { name: "no network in between", delay: 0, rate: 0 },
	fast: { name: "165 ms and 9 Mbit/s", delay: 165, rate: 9e6 / 8 },
	slow: { name: "560 ms and 1.6 Mbit/s", delay: 560, rate: 1.6e6 / 8 },
};
const middle = (list) => list.sort((a, b) => a - b)[list.length >> 1];

/** Waits until the computer has little else to do, for at most a minute.
 * It returns how busy the processor still is, in percent. */
async function calm() {
	const used = () => os.cpus().reduce(([idle, all], { times }) => [idle + times.idle, all + Object.values(times).reduce((a, b) => a + b)], [0, 0]);
	for (let tries = 0, before = used(); ; tries++) {
		await sleep(1000);
		const now = used();
		const busy = Math.round(100 - (100 * (now[0] - before[0])) / (now[1] - before[1]));
		if (busy < 15 || tries == 60) return busy;
		before = now;
	}
}

export default Object.entries(lines).flatMap(([line, { name, delay, rate }]) =>
	["auto", "bundle"].map((mode) => ({
		id: `time-${line}-${mode}`,
		area: "Experience",
		alone: true,
		sites: [mode + "-1"],
		name: `Time with ${name}, ${mode == "auto" ? "automatic loading" : "one bundle"}`,
		run: async (t) => {
			if (t.world.browser.emulated) return "an emulated phone doesn't show how long things take";
			// Safari shows a new video up to 1.7 seconds late when a page that played
			// another one was closed just before. That is not what this measures.
			const rest = ["safari", "webkit"].includes(t.world.name) ? 2500 : 0;
			const runs = [];
			const busy = await calm();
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
							asked: performance.getEntriesByType("navigation")[0].requestStart,
							style: load(/style-/).responseEnd,
							text: paint?.startTime,
							opening: load(/\/lesson-[0-9a-f]+\.js/).startTime,
							usable: ready,
							click: marks.shown - marks.click,
							picture: marks.frame - marks.click,
							code: code && code.responseEnd - code.startTime,
							data: data.responseEnd - data.startTime,
						};
					}),
				);
				await context.close();
				await sleep(rest);
			}
			const result = {};
			for (const key of Object.keys(runs[0])) {
				const list = runs.map((r) => r[key]).filter((x) => x != null);
				if (list.length) result[key] = Math.round(middle(list));
			}
			t.notes = { milliseconds: result, runs: runs.length, busy };
			ok(result.click < 100, `the answer to a click took ${result.click} ms`);
			if (delay) ok(result.opening < result.style - delay / 2, `the browser asked for the page's code after ${result.opening} ms, when the style sheet was there after ${result.style} ms`);
		},
	})),
);
