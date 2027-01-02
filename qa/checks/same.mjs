// The page code does the same in the browser as in native Go.
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { eventually, is, match, ok, pause, platform, plays, run, says, sleep, until } from "../lib.mjs";
import { library } from "../library.mjs";

const checks = "integers small bits floats texts library order slices arrays maps keyed structs pointers embedded closures loops choices several reading writing started names kinds nested variadic copies pairs targets rounds results room empties odds digits lists long older counters places renewed cycles methods once files prints shapes calculations values switches errors meanings leaves takes gives takes returns tables printing addresses wraps console orders writers changes turns fails changes turns generic stores kits rules typenames chosen another newer sequences exits links found windows sides holds moves moves sides counting queues streams words locks waves settings parsing cleaning failing halfway promoted tooearly hooks words counting kits rules echo both late again both started".split(" ");
const stops = 85;

/** The actions of the test page that this list leaves out on purpose. Other checks ask for them,
 * and echo asks for echoed. */
const others = ["echoed", "drop", "month", "count", "stop", "fail"];
const actions = [...readFileSync(join(platform, "internal", "conform", "page", "page.go"), "utf8").matchAll(/\{Name: "(\w+)"/g)].map(([, name]) => name);

const fire = (page, name, times = 1) =>
	page.evaluate(([name, times]) => {
		while (times--) dispatchEvent(new CustomEvent(name));
	}, [name, times]);
const count = (page) => page.evaluate(() => globalThis.gowebSteps.length);
const stopped = (page) => page.evaluate(() => !document.getElementById("goweb-stopped").hidden);

/** Returns the lines in the console. Each call has to write one text only, because browsers
 * put values in place of %s in the first one of several. */
const lines = async (page) => {
	const calls = await page.evaluate(() => globalThis.qa.lines);
	is(calls.filter((texts) => texts.length != 1 || typeof texts[0] != "string"), [], "calls with something else than one text");
	return calls.join("\n").split("\n");
};

/** Finds the lines of Go in what the server heard about mistakes, as someone does
 * who looks for one. Returns for each the calls in the test page's own packages. */
const places = async (t, build, mistakes) => {
	const file = join(t.world.out, `mistakes-${build}.txt`);
	writeFileSync(file, mistakes.map((text, i) => `mistake ${i}\n${text}\n`).join(""));
	const told = await run(t.world.goweb, "where", "--out", join(t.world.out, "sites", "conform", build), file);
	return told.split(/^mistake \d+\n/m).slice(1).map((text) => [...text.matchAll(/^    at (\S+ \(\S+\/internal\/conform\/\S+\))$/gm)].map(([, place]) => place));
};

const conform = async (t, build, ...scripts) => {
	const site = await t.site("conform", { base: "/" });
	const page = await (await t.profile({ record: true, scripts })).newPage();
	page.problems = [];
	page.on("pageerror", (e) => page.problems.push(e.message));
	page.on("console", (m) => m.type() == "error" && page.problems.push(m.text()));
	page.mistakes = () => site.log.filter((e) => e.path == "/mistakes" && e.sent).map((e) => e.sent); // without it, the rest is on its way
	await page.goto(site.url + build + "/");
	await until(page, "opening the page", () => globalThis.gowebSteps.length > 0);
	return page;
};

export default [
	...[
		["auto", "auto", "divided into modules"],
		["bundle", "bundle", "in one module"],
		["readable", "readable", "with readable names"],
		["library", "auto", "beside an old library that changes the browser's own functions", library],
	].map(([id, build, how, ...scripts]) => ({
		id: "same-" + id,
		area: "Correctness",
		name: "Translated code gives the same results as native Go, " + how,
		run: async (t) => {
			is(actions.filter((name) => ![...checks, ...others].includes(name)), [], "actions of the test page that nobody asks for");
			const page = await conform(t, build, ...scripts);
			for (const name of checks) {
				const before = await count(page);
				await fire(page, name);
				// The first use of a module adds the step "loading".
				await until(page, "the check " + name, ([n, name]) => globalThis.gowebSteps.slice(n).some((s) => s[0] == name) || !document.getElementById("goweb-stopped").hidden, [before, name]);
				ok(!(await stopped(page)), `the page stopped at the check ${name}: ${page.problems}`);
			}
			is(page.problems, [], "problems in the console");
			t.notes.steps = await count(page);
			t.notes.values = await page.evaluate(() => JSON.stringify(globalThis.gowebSteps.slice(-1)[0][3]).split(",").length);
			is(await lines(page), await t.replay(await t.record(page, "conform-" + id, "conform")), "what println and fmt write");
		},
	})),
	...[
		["grid", "", "Every operation that page code can use, with every type and the values that are most likely to go wrong, gives the same as native Go, or stops at a limit that the guide names"],
		["interfaces", "interfaces/", "Values of every kind of type do the same in interfaces as in native Go: they are kept, compared, asked for their type and methods, and changed, and what Go stops with stops the page with the same words"],
		["printing", "printing/", "Package fmt prints the same as in native Go: every verb with every flag, width and precision, for values of every kind, also when a verb doesn't fit, and numbers and texts turned into each other in every way that package strconv has"],
		["generic", "generic/", "Generic functions and types do the same as in native Go with every kind of type: every operation on a T, values of generic types, their methods, and their names"],
		["pointers", "pointers/", "Pointers to values of every type do the same as in native Go, wherever these have their place, and so do slices of arrays and lists, up to the end of their room, and what Go stops with stops the page with the same words"],
		["packages", "packages/", "Every function, method and variable of Go's own packages for texts, bytes, letters, lists, maps, sorting, queues, bits, readers and writers does the same as in native Go, with values of every kind, and so does what page code gives them to call"],
		["ends", "ends/", "Deferred calls and recover do the same as in native Go, for results of every type, every kind of call that can be deferred and every way to leave a function, also with a panic, and a panic that nobody recovers stops the page with the same words"],
		["order", "order/", "Statements do their parts in the same order as in native Go, which shows when one part fails or changes another: assignments, calls, operators, literals, loops, deferred calls and results with every kind of type, in functions, function literals and loops over functions"],
		["reads", "reads/", "Every value is read at the same moment as in native Go when a function in the same line changes it, in every kind of statement and with every kind of type, also when methods are called through interfaces"],
		["keys", "keys/", "Maps with keys of every kind of type do the same as in native Go in random steps, also with NaN, 0 and -0, and with keys in interfaces that can't be compared"],
		["copies", "copies/", "A struct that comes to a second place does the same as in native Go when one of the two changes, with every way to get there and every way to change it, also through pointers and through what is embedded, and a nil pointer stops the page where Go copies what it leads to"],
		["busy", "busy/", "Code that runs often does the same as in native Go with the form that it gets there: formulas next to every limit, elements of lists and arrays that are read and changed, also with a wrong index or a nil pointer, numbers with 32 bits, and functions that are called there"],
		["loops", "loops/", "Loops inside of each other over functions, numbers, lists, texts and maps do the same as in native Go, with every way out of them, with new variables and with variables that are there already, and a function that goes on after its loop stops the page with the same words. So do functions whose statements jump to each other with goto, break and continue by chance"],
		["turns", "turns/", "Goroutines do the same as in native Go with one processor, in the same order: everything that a statement can do with a channel or select, also when a part of it fails or waits for good, and programs that share work, locks, timers and contexts, some of them made by chance"],
		["paused-ends", "ends/paused/", "Deferred calls and recover do the same as in native Go when other goroutines go on in the middle of a third of all functions"],
		["paused-interfaces", "interfaces/paused/", "Methods called through interfaces do the same as in native Go when other goroutines go on in the middle of a third of all functions"],
		["paused-loops", "loops/paused/", "Loops over functions do the same as in native Go when other goroutines go on in the middle of a third of all functions"],
		["paused-order", "order/paused/", "Statements do their parts in the same order as in native Go when other goroutines go on in the middle of a third of all functions"],
		["times", "times/", "Every function and method of package time does the same as in native Go, with times, layouts and durations by chance, in time zones that change their clocks in different ways"],
		["numbers", "numbers/", "Every function of package math gives the same digits as in Go as WebAssembly, with the numbers at which it takes another way and with others, and so do the packages for numbers by chance after the same seed"],
		["json", "json/", "Package encoding/json reads and writes the same as in native Go, with types of every kind, names and texts by chance, broken ones and those that come in parts, and its errors have the same words and places"],
		["patterns", "patterns/", "Package regexp does the same as in native Go: every method for texts and bytes with patterns of every kind, also with those that the page only gets to know while it runs, and with wrong ones"],
		["big", "big/", "Package math/big calculates and prints the same as native Go: whole numbers, fractions and floats next to every limit and by chance, also when a number is its own result"],
		["library", "library/", "Packages that page code uses as Go has them do the same as in native Go: checksums, compressed data, pictures, tables of texts, addresses, letters, logs and file paths, also with broken data and in small parts"],
		["letters", "letters/", "Texts without a byte that is no letter do the same as in native Go, in every function and operation for texts. A page that has no others gets shorter code for them"],
	].map(([id, folder, name]) => ({
		id: "same-" + id,
		area: "Correctness",
		name,
		sites: ["grid"],
		run: async (t) => {
			const site = await t.site("grid", { base: "/" });
			const page = await (await t.profile()).newPage();
			await page.goto(site.url + folder);
			// The run of a check ends after that many minutes, see run.mjs. The largest table takes
			// 2 of them in a Firefox from 2020, 4 or 5 in Safari on GitHub, and 1 in new browsers.
			await until(page, "running all cases", () => globalThis.grid, undefined, t.world.minutes * 60000 - 30000);
			const { differences, different, ...counts } = await page.evaluate(() => globalThis.grid);
			Object.assign(t.notes, counts);
			ok(!different && !differences.length, `${different} cases differ: ${differences.slice(0, 5).join("; ")}`);
		},
	})),
	{
		id: "same-printed",
		area: "Correctness",
		name: "Code that comes later prints values that the page made before, although nothing else on the page prints any",
		run: async (t) => {
			const page = await conform(t, "printed");
			for (const name of ["say", "more", "say", "more"]) {
				const before = await count(page);
				await fire(page, name);
				await until(page, "the action " + name, ([n, name]) => globalThis.gowebSteps.slice(n).some((s) => s[0] == name) || !document.getElementById("goweb-stopped").hidden, [before, name]);
				ok(!(await stopped(page)), `the page stopped at ${name}: ${page.problems}`);
			}
			is(page.problems, [], "problems in the console");
			is(await lines(page), await t.replay(await t.record(page, "conform-printed", "Printed")), "what the code prints");
		},
	},
	{
		id: "same-logged",
		area: "Correctness",
		name: "Packages log and os write the same lines as in native Go, with one logger and with several, and os.Exit ends the code of the page",
		run: async (t) => {
			for (const [build, name, least] of [["logs", "Logs", 30], ["own", "Own", 18]]) {
				const page = await conform(t, build);
				for (let n = 1; n <= 2; n++) {
					await fire(page, "say");
					await until(page, "the lines of " + name, (n) => globalThis.gowebSteps.filter((s) => s[0] == "say").length == n || !document.getElementById("goweb-stopped").hidden, n);
				}
				is(page.problems, [], "problems in the page " + name);
				const wrote = await lines(page);
				is(wrote, await t.replay(await t.record(page, "conform-" + build, name)), "what the page writes");
				ok(wrote.length >= least, `the page ${name} wrote only ${wrote.length} lines`);
				if (name == "Own") {
					await fire(page, "exit");
					await until(page, "the end of the code", () => !document.getElementById("goweb-stopped").hidden);
					await eventually("the server hearing of it", () => page.mistakes().length == 1);
					match(page.mistakes()[0], /^Error: os\.Exit\(3\)\n/, "what the server hears");
					is(await page.evaluate(() => document.getElementById("out").textContent), "", "the text that a page without its code shows");
				}
			}
		},
	},
	{
		id: "same-random",
		area: "Correctness",
		name: "Random pages do the same as in native Go, and so does the smallest page of every mistake that was ever found",
		sites: ["random"],
		run: async (t) => {
			const { numbers, wrong } = t.world.random;
			ok(!wrong, `the pages ${numbers} are wrong before a browser gets them: ${wrong}`);
			const site = await t.site("random", { base: "/" });
			const page = await (await t.profile()).newPage();
			await page.goto(site.url);
			await until(page, "running all pages", () => globalThis.random, undefined, 240000);
			const { differences, ...counts } = await page.evaluate(() => globalThis.random);
			Object.assign(t.notes, { numbers }, counts);
			ok(!differences.length, `${differences.length} of ${counts.pages} pages differ: ${differences.slice(0, 5).join("; ")}`);
			ok(counts.notes > 10 * counts.pages, `${counts.pages} pages wrote only ${counts.notes} values`);
		},
	},
	...["auto", "bundle"].map((build) => ({
		id: "stops-" + build,
		area: "Correctness",
		name: `${stops} cases that can't be exact stop the page instead of giving a wrong answer, and the server hears of it, with the same lines as Go's own message, ${build == "auto" ? "divided into modules" : "in one module"}`,
		run: async (t) => {
			const page = await conform(t, build);
			for (let n = 1; n <= stops; n++) {
				await fire(page, "count", n - 1);
				await until(page, "counting to " + n, (n) => globalThis.gowebSteps.filter((s) => s[0] == "count").length == n - 1, n);
				await fire(page, "stop");
				await until(page, `stopping in case ${n}`, () => !document.getElementById("goweb-stopped").hidden);
				await until(page, `case ${n} reporting an error`, () => globalThis.qa.problems.length > 0);
				const before = await count(page);
				await fire(page, "integers");
				await sleep(20);
				is(await count(page), before, `steps after case ${n}`);
				await eventually(`the server hearing of case ${n}`, () => page.mistakes().length == n);
				await page.reload();
				await until(page, "opening the page again", () => globalThis.gowebSteps.length > 0);
			}
			t.notes.cases = stops;
			await fire(page, "fail"); // its code comes later when the page is divided
			await eventually("the server hearing of a mistake in later code", () => page.mistakes().length > stops);
			const found = await places(t, build, page.mistakes());
			const { Stops, Late } = JSON.parse(await run(t.world.replay, "lines"));
			is(found.pop(), Late[0], "the calls that lead to the mistake in later code, in " + JSON.stringify(page.mistakes().at(-1)));
			const source = readFileSync(join(platform, "internal", "conform", "stops", "stops.go"), "utf8").split("\n");
			const line = (text, from = 0) => source.findIndex((l, i) => i >= from && l.startsWith(text)) + 1;
			for (const [i, calls] of found.entries()) {
				// Go itself goes on in the last cases, so their lines are looked up.
				const n = i + 1;
				const at = line(`\tcase ${n}:`) + 1;
				const go = Stops[i];
				const other = (n) => go[0].replace(/\d+\)$/, n + ")");
				if (source[at - 1].includes("repeats(")) {
					// Go shows that strings.Repeat was called, but not where the defer statement is. Go's
					// library has no lines in page code, so there it's the other way round.
					go.unshift(other(line("\tdefer strings.Repeat(")));
				}
				if (source[at - 1].includes("replaces(")) {
					// Go also shows where the two mistakes before were made. Page code shows that the
					// function has come to its end.
					go.splice(1, 2, other(line("}", line("func replaces("))));
					const text = /^Error: integer divide by zero, after: failure number 3, after: index out of range \[3\] with length 3\n/;
					match(page.mistakes()[i], text, "what the server hears when deferred calls fail after a mistake");
				}
				if (go) is(calls, go, `the calls that lead to the mistake in case ${n}`);
				else if (n == stops) ok(/^stops\.depth /.test(calls[0]), `case ${n}, calls without an end, leads to ${calls[0]}`);
				else {
					const call = calls[source[at - 1].includes("saved(") ? 1 : 0]; // this one stops in a function
					ok(call?.endsWith(`/stops.go:${at})`), `case ${n} leads to ${call} instead of line ${at}`);
				}
			}
		},
	})),
	{
		id: "same-long",
		area: "Correctness",
		alone: true,
		name: "Going through texts with 400,000 bytes takes seconds and not minutes, in every way: byte by byte, from both ends, cutting words off, and with two texts in turn",
		run: async (t) => {
			const page = await conform(t, "auto");
			await fire(page, "count", 4); // see long.go
			// Every way that takes a time with the square of the length would take
			// more than 25 seconds here. All of them together take about 2, and up to 10
			// times as long on the slowest computers of GitHub.
			const limit = t.world.name == "android" ? 100 : 20;
			const seconds = [];
			while (seconds.length < 3 && !(seconds.at(-1) < limit)) {
				seconds.push(await page.evaluate(() => {
					const began = performance.now();
					dispatchEvent(new Event("long"));
					return Math.round(performance.now() - began) / 1000;
				}));
			}
			t.notes.seconds = seconds;
			ok(seconds.at(-1) < limit, `this took ${seconds.join(", ")} s`);
			await t.replay(await t.record(page, "conform-long", "conform"));
		},
	},
	{
		id: "same-month",
		area: "Correctness",
		name: "A timer of 30 days runs after 30 days: browsers count up to 24.8 days, and run a longer timer at once",
		run: async (t) => {
			// Long timers wait in a list until the check lets them run.
			const page = await conform(t, "auto", () => {
				const real = globalThis.setTimeout;
				const long = (globalThis.long = []);
				globalThis.setTimeout = (f, ms, ...args) => (ms > 1e6 ? long.push([f, ms]) : real(f, ms, ...args));
			});
			await fire(page, "month");
			const day = 24 * 60 * 60 * 1000;
			const times = () => page.evaluate(() => globalThis.long.map(([, ms]) => ms));
			const counts = () => page.evaluate(() => globalThis.gowebSteps.filter(([name]) => name == "count").length);
			is(await times(), [2 ** 31 - 1, 2 ** 31 - 1], "the timers");
			is(await counts(), 0, "actions at once");
			await page.evaluate(() => globalThis.long[0][0]());
			is((await times())[2], 30 * day - (2 ** 31 - 1), "what is left of 30 days");
			is(await counts(), 0, "actions after 24.8 days");
			await page.evaluate(() => globalThis.long[2][0]());
			is(await counts(), 1, "actions after 30 days");
		},
	},
	...["static", "native"].map((kind) => ({
		id: "trace-" + kind,
		area: "Correctness",
		name: `Every step of a lesson ${kind == "static" ? "from plain files" : "with the Go server"} gives the same state and requests in native Go`,
		run: async (t) => {
			const site = kind == "static" ? await t.site("trace") : await t.native("--trace");
			const context = await t.profile({ record: true });
			const files = [];
			const keep = async (page, name, what) => files.push(await t.record(page, `${kind}-${name}`, what));

			let page = await t.page(context, site.url + "course/1/");
			await page.click("#play");
			await plays(page, 2.5);
			await page.keyboard.press("ArrowRight");
			await plays(page, 7);
			await page.selectOption("#captions", "he");
			await page.click("#line-3 button");
			await plays(page, 16.2);
			await pause(page);
			if (kind == "native") await says(page, "server", /saved on the server/);
			await page.click("#open-scene");
			await until(page, "the model", () => document.getElementById("phase").textContent);
			for (const key of ["ArrowRight", "ArrowRight", "ArrowUp", "End", "Home", "ArrowDown"]) await page.keyboard.press(key);
			await page.fill("#day", "15");
			await page.keyboard.press("Escape");
			await keep(page, "first-visit", "lesson");

			page = await t.page(context, site.url + "course/1/");
			await page.click("#play");
			await plays(page, 16.5);
			await page.evaluate(() => (document.getElementById("video").currentTime = 23.5));
			await says(page, "status", /finished/);
			await page.click("#clear");
			if (kind == "native") await says(page, "server", /saved on the server/);
			await keep(page, "second-visit", "lesson");

			page = await t.page(context, site.url);
			await page.locator("#query").pressSequentially("Moon ", { delay: 30 });
			await says(page, "count", /course/);
			await page.selectOption("#lang", "he");
			await page.fill("#query", "גשר");
			await page.fill("#query", "nothing like this");
			await says(page, "count", /No course/);
			await page.fill("#query", "");
			await keep(page, "search", "home");

			await t.replay(...files);
			t.notes.steps = files.reduce((sum, file) => sum + JSON.parse(readFileSync(file)).steps.length, 0);
		},
	})),
	{
		id: "trace-control",
		area: "Correctness",
		name: "Control: the comparison fails when one value in a recording is changed",
		run: async (t) => {
			const page = await conform(t, "auto");
			await fire(page, "integers");
			await t.replay(await t.record(page, "control-good", "conform"));
			await page.evaluate(() => globalThis.gowebSteps.slice(-1)[0][3].Ints[100]++);
			const bad = await t.record(page, "control-bad", "conform");
			const answer = await t.replay(bad).then(
				() => "",
				(e) => e.message,
			);
			ok(/Ints\[100\]/.test(answer), "the change was not noticed: " + answer);
		},
	},
];
