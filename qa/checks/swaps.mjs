// Websites whose scripts put the next page into the same document, as Turbo and
// HTMX do. The browser runs the code of a page only once there.
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { join } from "node:path";
import { eventually, is, NotHere, ok, sleep, until } from "../lib.mjs";

const { resolve } = createRequire(import.meta.url);

const code = /^\/parts\/Early\/page-/;

/** Serves some of the small pages with links to each other, and with scripts for
 * all of them. What stands behind the question mark of an address is the data of
 * its page. Without a head, what package pages writes for it comes in the body. */
const website = async (t, { scripts = [], attributes = "", head = true }) => {
	const site = await t.site("conform", { base: "/" });
	const tags = scripts.map((name, i) => {
		site.extra[`/${i}.js`] = readFileSync(resolve(name), "utf8");
		return `<script src="/${i}.js"></script>`;
	});
	const links = ["parts/Again/?one", "parts/Again/?two", "parts/Early/", "plain/"].map((to) => `<a id="to-${/(\w+)\/?$/.exec(to)[1]}" href="/${to}">${to}</a>`);
	const dress = (page, data) => {
		// The lines before those from package pages, theirs, and the ones after them.
		const [, before, ours = "", after] = /^([^]*<link rel="icon"[^\n]*\n)([^]*?<script type="module"[^\n]*\n)?([^]*)<\/html>/.exec(page);
		return [
			before.replace(/<html.*>/, "$&\n<head>"),
			`<meta name="turbo-refresh-method" content="morph">${tags.join("")}\n${head ? ours : ""}</head>`,
			`<body ${attributes}>${head ? "" : ours}<nav>${links.join(" ")}</nav>`,
			`<div id="part"></div><div id="content"><p id="goweb-waiting">waiting</p>`,
			after.replace('id="goweb-data">"fetch"', `id="goweb-data">"${data}"`) + "</div></body></html>",
		].join("\n");
	};
	const plain = `<!doctype html>\n<html lang="en">\n<meta name="viewport" content="width=device-width, initial-scale=1">\n<title>Plain</title>\n<link rel="icon" href="data:,">\n<p id="out">plain</p>\n</html>`;
	site.extra["/plain/"] = dress(plain, "");
	/** What a page has in its body, to put it into another one. */
	site.part = (data) => /<body.*?>([^]*)<\/body>/.exec(dress(readFileSync(join(site.dir, "parts/Again/index.html"), "utf8"), data))[1];
	site.late = {};
	site.fault = ({ path }) => {
		const data = /\?(\w+)/.exec(path)?.[1]; // Turbo writes ?one as ?one=
		if (/^\/parts\/\w+\/(\?|$)/.test(path)) return { wait: site.late.page, change: (page) => Buffer.from(dress(page.toString(), data ?? "")) };
		if (code.test(path)) return site.late.code;
	};
	return site;
};

/** Opens a page of the website, and helps to look at it. */
const visit = async (t, site, address) => {
	const context = await t.profile({ record: true });
	const page = await context.newPage();
	await page.goto(site.origin + address);
	const steps = []; // of documents that are gone
	let text = ""; // what the page shows
	let kept = ""; // what it saves when somebody leaves it
	const shows = (want) => until(page, `the page showing ${want}`, (want) => document.getElementById("out")?.textContent == want, want);
	/** The mistakes that this document knows. */
	const problems = () => page.evaluate(() => qa.problems.splice(0).map((x) => x.replace(/^(Uncaught )?Error: /, "")));
	const recorded = async () => JSON.parse(await page.evaluate(() => JSON.stringify(gowebSteps)));
	return {
		page,
		shows,
		problems,
		/** Waits until a page has started, with what the one before has saved. */
		opens: async (data) => {
			text = `open "${data}" 1 after ${kept}`;
			kept = `"${data}" 0`;
			await shows(text);
			return text;
		},
		/** Follows a link. HTMX hears of clicks a moment after it has shown a page. */
		follow: async (to) => {
			await until(page, "the end of the change", () => !document.querySelector(".htmx-settling"));
			await page.click("#to-" + to);
		},
		/** Presses the button, which counts from 1 again on each new page. */
		counts: async (data, from = 1, to = from + 1) => {
			for (let n = from; n <= to; n++) {
				await page.click("#button");
				await shows((text += "|press " + n));
				kept = `"${data}" ${n}`;
			}
			return text;
			ok(!(await page.evaluate(() => document.getElementById("goweb-waiting"))), "the page still waits for its code");
			is(await page.evaluate(() => document.getElementById("out").className), "new", "the class that page code gave to an element");
		},
		/** Goes back, when the page has to be loaded again. */
		back: async () => {
			steps.push(...(await recorded()));
			await page.evaluate(() => {
				globalThis.before = true;
				history.back();
			});
			await until(page, "loading the page again", () => !globalThis.before);
		},
		/** Notes this document, or says whether it is still the same. */
		mark: () => page.evaluate(() => (globalThis.marked = true) && undefined),
		same: async () => ok(await page.evaluate(() => globalThis.marked), "the browser loaded a page itself"),
		/** Runs each of the pages again in Go, and looks whether a timer went on in a page
		 * that was gone. */
		end: async (name) => {
			await sleep(1000);
			steps.push(...(await recorded()));
			const runs = [];
			for (const step of steps) step[0] == "open" ? runs.push([step]) : runs.at(-1).push(step);
			const pages = runs.map(([[, { Data }]]) => (Data == '""' ? "Early" : "Again"));
			t.notes.pages = pages.length;
			// Page Early writes nothing down when it opens, and has no timer.
			for (const [first, ...run] of runs) ok(run.every(([name, , , { Log }]) => (first[3].Log ? Log[0] == first[3].Log[0] : name != "tick")), "a page that was gone went on");
			await t.replay(...runs.map((steps, i) => t.save(`swap-${name}-${i}`, { page: pages[i], steps })));
			is(await problems(), [], "problems in the page");
		},
	};
};

const pressed = "inner button seven ok 0 |outer button seven ok 0 |anywhere button seven ok 0 ";

/** A person's way through such a website. */
const walk = async (t, site, name) => {
	const { page, shows, follow, opens, counts, back, mark, same, end } = await visit(t, site, "/parts/Again/?one");
	if (name == "turbo" && !(await page.evaluate(() => typeof Turbo == "object"))) throw new NotHere("this browser is too old for Turbo");
	await opens("one");
	await mark();
	await counts("one");
	// The same code with other data, and other code.
	await follow("two");
	await opens("two");
	await counts("two");
	site.late.code = { wait: new Promise((done) => (site.late.go = done)) };
	await follow("Early");
	await until(page, "opening the next page", () => location.pathname == "/parts/Early/" && document.getElementById("out").textContent == "" && document.getElementById("button"));
	// Before its code is here.
	await eventually("the browser asking for the next code", () => site.log.some(({ path }) => code.test(path)));
	await page.click("#button");
	site.late.go();
	await shows(pressed);
	// Without any code, and back to a page whose code has run before.
	await follow("plain");
	await shows("plain");
	await follow("one");
	await opens("one");
	await counts("one");
	await same();
	// The scripts have a copy of the page before, as it was.
	await follow("Early");
	await shows("");
	await page.click("#button");
	await shows(pressed);
	await same();
	await back();
	await opens("one");
	await counts("one");
	await end(name);
};

export default [
	{
		id: "swap-turbo",
		area: "Correctness",
		name: "With Turbo, each page starts anew: the same code again, other code, after Back, and while an old copy shows",
		run: async (t) => {
			const site = await website(t, { scripts: ["@hotwired/turbo"] });
			await walk(t, site, "turbo");
			// Turbo shows its copy of a page until the server has answered.
			const { page, shows, follow, opens, counts, mark, same, end } = await visit(t, site, "/parts/Again/?one");
			await opens("one");
			await mark();
			const copy = await counts("one");
			await follow("two");
			await opens("two");
			site.late.page = new Promise((done) => (site.late.go = done));
			await follow("one");
			await until(page, "the copy", () => document.documentElement.hasAttribute("data-turbo-preview"));
			await page.click("#button");
			await sleep(300);
			await shows(copy);
			site.late.go();
			await opens("one");
			await counts("one");
			// It changes the page into what the server has now, element by element.
			await page.evaluate(() => Turbo.visit(location.href, { action: "replace" }) && undefined);
			await opens("one");
			await counts("one");
			await same();
			await end("turbo-copy");
		},
	},
	...[
		["head", "with its extension for the head", { scripts: ["htmx.org/dist/htmx.min.js", "htmx-ext-head-support/head-support.js"], attributes: 'hx-boost="true" hx-ext="head-support"' }],
		["body", "with all elements of the page's code in the body", { scripts: ["htmx.org/dist/htmx.min.js"], attributes: 'hx-boost="true"', head: false }],
	].map(([id, name, options]) => ({
		id: "swap-htmx-" + id,
		area: "Correctness",
		name: `With HTMX, ${name}, each page starts anew: the same code again, other code, and after Back`,
		run: async (t) => walk(t, await website(t, options), "htmx-" + id),
	})),
	{
		id: "swap-part",
		area: "Correctness",
		name: "HTMX puts a page with code into a part of another one, again and again",
		run: async (t) => {
			const site = await website(t, { scripts: ["htmx.org/dist/htmx.min.js"], head: false });
			site.extra["/part/three"] = site.part("three");
			site.extra["/part/four"] = site.part("four");
			const { page, opens, counts, mark, same, end } = await visit(t, site, "/plain/");
			await mark();
			await page.evaluate(() => {
				document.getElementById("content").remove();
				part.innerHTML = `<button id="three" hx-get="/part/three" hx-target="#into">three</button> <button id="four" hx-get="/part/four" hx-target="#into">four</button><div id="into"></div>`;
				htmx.process(part);
			});
			for (const name of ["three", "four", "four", "three"]) {
				await page.click("#" + name);
				await opens(name);
				await counts(name);
			}
			await same();
			await end("part");
		},
	},
	{
		id: "swap-own",
		area: "Correctness",
		name: "A page goes on when a script writes its elements anew, and saves when the next one takes its place. Two at once, and an old copy, stop it with a message",
		run: async (t) => {
			const site = await website(t, {});
			const { page, opens, counts, end, problems } = await visit(t, site, "/parts/Again/?one");
			const stopped = () => page.evaluate(() => !document.getElementById("goweb-stopped").hidden);
			/** Waits until the page says that it has stopped, and why. */
			const why = async (reason) => {
				await eventually("the message " + reason, stopped);
				is(await problems(), [reason], "problems in the page");
			};
			await opens("one");
			await counts("one");
			await page.evaluate(() => (document.body.innerHTML += "<p>more</p>") && undefined);
			await counts("one", 3);
			// The next page stands beside this one until it has slid in.
			await page.evaluate(async () => {
				const next = new DOMParser().parseFromString(await (await fetch("?two")).text(), "text/html");
				const old = [...document.body.childNodes];
				document.body.append(...next.body.childNodes);
				setTimeout(() => old.forEach((x) => x.remove()), 500);
			});
			await opens("two");
			await counts("two");
			ok(!(await stopped()), "the page stopped");
			await end("own");
			// An old copy, long after the page was gone.
			await page.evaluate(async () => {
				const copy = document.body.innerHTML;
				document.body.innerHTML = "";
				await new Promise((done) => setTimeout(done, 100));
				document.body.innerHTML = copy;
			});
			await why("another script has put an old copy in the place of the page");
			// Two pages in one document.
			await page.goto(site.origin + "/parts/Again/?one");
			await opens("one");
			await page.evaluate(async () => {
				const next = new DOMParser().parseFromString(await (await fetch("?two")).text(), "text/html");
				document.body.append(next.getElementById("goweb"));
			});
			await why("one document can only have one page of Go code");
		},
	},
];
