// Functions of a page can wait: for each other, for the clock, for a lock or for a reply.
// Meanwhile the page does everything else, and what comes first is the same as in native Go.
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { eventually, is, match, platform, run, sleep, until } from "../lib.mjs";
import { compare, opens } from "./parts.mjs";

const clicks = (...ids) => async (page) => {
	for (const id of ids) await page.click("#" + id);
};
/** Waits until the last thing that the page says is this. */
const last = (page, text) => until(page, `the page saying ${text}`, (text) => document.getElementById("out").textContent.split("|").pop() == text, text);

const pages = {
	Answered: {
		// Nobody asks at first, and at the end two answers wait for their questions.
		act: clicks("counted", "button", "press", "button", "counted", "press", "press", "button", "button"),
		shows: "open|nobody asks|delete item 1?|yes|item 1 deleted|delete item 2?|no|item 2 kept|delete item 3?|item 3 deleted|yes|delete item 4?|item 4 deleted|yes",
	},
	Guarded: {
		act: clicks("counted", "button", "counted", "counted", "counted", "press"),
		shows: "open|turn 1|locked|yes|unlocked|turn 2|turn 3|turn 4",
	},
	Ticked: {
		act: async (page) => {
			await last(page, "tick 3");
			await page.click("#button");
		},
		shows: "open|tick 1|tick 2|tick 3|stop|stopped",
	},
	Typed: {
		act: async (page) => {
			await page.evaluate(() => {
				for (const text of ["a", "ab", "abc"]) {
					field.value = text;
					field.dispatchEvent(new Event("input", { bubbles: true }));
				}
			});
			await last(page, "saved abc");
			await page.fill("#field", "x");
		},
		shows: "open|not 1|not 2|saved abc|saved x",
	},
	Timed: { shows: "open|context deadline exceeded false true|context deadline exceeded false true|true|false" },
	Served: {
		act: async (page) => {
			await page.fill("#field", "a b a");
			await page.fill("#field", "b c");
			await page.click("#button");
		},
		shows: "open|a 1|b 1|a 2|b 2|c 1|3 words",
	},
	Loaded: {
		serve: (site) => Object.assign(site.extra, { "/parts/Loaded/one.json": "two.json", "/parts/Loaded/two.json": "three.json", "/parts/Loaded/three.json": "end" }),
		act: clicks("button"),
		shows: "open|one.json|two.json|three.json|two.json,three.json,end,status 404",
	},
	Delayed: { act: clicks("counted", "press"), shows: "open|no|yes|one more|ready" },
	Apart: {
		act: async (page) => {
			await page.click("#button");
			await page.click("#button"); // its question has to wait for the end of the first one
			await last(page, "question 1");
			await page.click("#press");
			await last(page, "question 2");
			await page.click("#counted");
			await last(page, "end of 2");
			await page.fill("#field", "3");
		},
		shows: "open|question 1|yes|yes to 1|end of 1|question 2|said no|no to 2|end of 2|sum done 299999",
	},
	Crowded: { shows: "10001|4500" },
	Pooled: {
		shows: [
			...["3 task 0", "2 task 4", "2 task 5", "2 task 6", "2 task 7", "2 task 8", "2 task 9", "3 task 1", "0 task 2", "1 task 3", "2 ends", "1 ends", "0 ends", "3 ends"].map((text) => "share says worker " + text),
			"share done 285|sleep says x0|sleep says x1|sleep done slept|first says goroutine 0|first done first was 0|sum done 1399990",
		].join("|"),
	},
};

const source = readFileSync(join(platform, "internal", "conform", "waits", "waits.go"), "utf8").split("\n");
/** The function and the line in waits.go that end with this comment. */
const at = (name) => {
	const line = source.findIndex((l) => l.endsWith("// " + name));
	const f = source.slice(0, line).findLast((l) => l.startsWith("func ")).match(/^func (\w+)/)[1];
	return new RegExp(`^waits\\.${f} \\(\\S*/waits\\.go:${line + 1}\\)$`);
};

/** What goes wrong in the page Crashed: the message, and the lines in Go that lead there. */
const crashes = {
	goroutine: [/index out of range \[5\] with length 1/, "inner", "outer"],
	waited: [/index out of range \[6\] with length 1/, "waited"],
	timer: [/index out of range \[7\] with length 1/, "inner", "outer"],
	closed: [/send on closed channel/, "closed"],
	deferred: [/odd 2, after: odd 1/, "deferred"],
	opened: [/close of closed channel/],
	deep: [/stack|recursion/, "deep", "deep"],
	asleep: [/all goroutines are asleep - deadlock!/],
	falls: [/index out of range \[1\] with length 0/, "inner", "outer"],
};

export default [
	{
		id: "turns",
		area: "Correctness",
		name: `${Object.keys(pages).length} small pages whose functions wait for each other, for the clock, a lock or a reply do the same as in native Go, also in jobs and with 10,000 goroutines`,
		run: (t) => compare(t, pages),
	},
	{
		id: "turns-busy",
		area: "Correctness",
		name: "While goroutines calculate without an end, the page hears clicks and draws",
		run: async (t) => {
			const context = await t.profile();
			const page = await opens(context, await t.site("conform", { base: "/" }), "Busy");
			await until(page, "opening the page", () => document.getElementById("out").textContent == "open");
			for (let n = 1; n <= 3; n++) {
				if (n == 2) {
					// The browser draws and does other things of its own meanwhile.
					const [pictures, ms] = await page.evaluate(async () => {
						const begin = performance.now();
						let n = 0;
						for (; n < 10; n++) await new Promise((yes) => requestAnimationFrame(yes));
						return [n, performance.now() - begin];
					});
					t.notes.pictures = `${pictures} pictures took ${Math.round(ms)} ms`;
				}
				await page.click("#button");
				await until(page, "click " + n, (n) => document.getElementById("out").textContent.split("|")[n] == "click " + n, n);
			}
			await until(page, "the end", () => document.getElementById("out").textContent == "open|click 1|click 2|click 3|done true");
			is(page.problems, [], "problems in the page");
		},
	},
	{
		id: "turns-stop",
		area: "Reliability",
		name: `When a goroutine fails, the whole page stops, also in a job, and the server hears where in the Go code that was, in ${Object.keys(crashes).length} ways`,
		run: async (t) => {
			const context = await t.profile({ record: true });
			const site = await t.site("conform", { base: "/" });
			const told = [];
			for (const [what, [message]] of Object.entries(crashes)) {
				site.log.length = 0;
				const page = await opens(context, site, "Crashed");
				await until(page, "opening the page", () => document.getElementById("out").textContent.startsWith("open"));
				await page.evaluate((what) => {
					field.value = what;
					field.dispatchEvent(new Event("input", { bubbles: true }));
				}, what);
				await until(page, "the message of " + what, () => !document.getElementById("goweb-stopped").hidden && qa.problems.length);
				match((await page.evaluate(() => qa.problems)).join("; "), message, "the error of " + what);
				await eventually("the server hearing of " + what, () => site.log.some((e) => e.path == "/mistakes" && e.sent));
				const [{ sent }] = site.log.filter((e) => e.path == "/mistakes");
				match(sent, message, "what the server heard of " + what);
				told.push(sent);
				// The clock of the page, which is another goroutine, stops, too.
				const before = await page.evaluate(() => out.textContent);
				await sleep(100);
				is(await page.evaluate(() => out.textContent), before, "what the page says after " + what);
				await page.close();
			}
			const file = join(t.world.out, "mistakes-turns.txt");
			writeFileSync(file, told.map((text, i) => `mistake ${i}\n${text}\n`).join(""));
			const lines = (await run(t.world.goweb, "where", "--out", join(t.world.out, "sites", "conform", "parts", "Crashed"), file)).split(/^mistake \d+\n/m).slice(1);
			t.notes.lines = lines;
			for (const [i, [what, [, ...places]]] of Object.entries(crashes).entries()) {
				const found = [...lines[i].matchAll(/^    at (\S+ \(\S+\/waits\.go:\d+\))$/gm)].map(([, place]) => place);
				// Calls without an end stop anywhere in the last one, or in a function of the browser.
				if (what == "deep") found.shift();
				// Chrome 124 on a phone only says in which function these calls are.
				const old = what == "deep" && parseInt(t.world.browser.version()) < 130 && t.world.browser.phone;
				for (const [k, name] of places.entries()) match(found[k] ?? "", old ? /^waits\.deep \(/ : at(name), `line ${k + 1} of ${what}: ${lines[i].slice(0, 500)}`);
			}
		},
	},
];
