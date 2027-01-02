// A page only gets the parts of the browser adapter that it uses. Each of these
// small pages uses one, and it has to work without the others.
import { eventually, is, NotHere, ok, sleep, until } from "../lib.mjs";

const out = (page) => page.evaluate(() => document.getElementById("out").textContent);
/** The name under which these pages save. */
export const key = "conform";

const later = "github.com/gav4you/go-web/platform/internal/conform/later";

// What to do in each page before it opens and after, and the text it shows then.
const pages = {
	Elements: {
		shows: '"fetch"',
		check: async (page) =>
			is(await page.evaluate(() => [out.title, out.hasAttribute("class"), list.hidden, button.disabled]), ['"fetch"', false, true, true], "the elements"),
	},
	Value: { check: async (page) => is(await page.evaluate(() => field.value), "new", "the field") },
	Focus: { check: async (page) => is(await page.evaluate(() => document.activeElement.id), "field", "the focus") },
	Add: { check: async (page) => is(await page.evaluate(() => list.innerHTML), '<li id="old">old</li><li id="item">new</li>', "the list") },
	Empty: { check: async (page) => is(await page.evaluate(() => list.childNodes.length), 0, "items of the list") },
	Save: { check: async (page) => is(await page.evaluate((key) => localStorage[key], key), "kept", "what is stored") },
	// Half a letter becomes U+FFFD wherever it leaves page code.
	Torn: {
		shows: "a\ufffd\ufffdb|reply reply.json#\ufffd  ok 200 hello",
		sends: ["PUT", "application/json", '"\ufffd"'],
		check: async (page) => {
			is(await page.evaluate((key) => [out.title, list.lastChild.id, list.lastChild.textContent, localStorage[key], document.cookie], key), ["\ufffd\ufffd", "item\ufffd", "é\ufffd", "\ufffd", "torn=%EF%BF%BD"], "the texts in the page");
			await page.evaluate(() => void (document.cookie = "torn=; path=/; max-age=0"));
		},
	},
	Forget: { stored: "before", check: async (page) => is(await page.evaluate((key) => localStorage.getItem(key), key), null, "what is stored") },
	Saved: { stored: "before", shows: "before" },
	PassedOn: { stored: "before", shows: "before" },
	Fetch: { shows: "reply reply.json  ok 200 hello", sends: ["GET"] },
	Put: { shows: "reply reply.json  ok 200 hello", sends: ["PUT", "application/json", '{"a":1}'] },
	Post: { shows: "reply reply.json  ok 200 hello", sends: ["POST", "application/json", '{"a":1}'] },
	PostForm: { shows: "reply reply.json  ok 200 hello", sends: ["POST", "application/x-www-form-urlencoded;charset=UTF-8", "many=a&many=%C3%A4%0D%0A%2B&name=Ann+%26+Bob"] },
	PostNothing: { shows: "reply reply.json  ok 200 hello", sends: ["POST"] },
	Later: {
		act: async (page) => {
			const done = (n) => until(page, `the action of ${n} packages`, (n) => document.getElementById("out").textContent.split(": ").length == n + 1, n);
			for (const [i, id] of ["button", "press", "none", "press"].entries()) {
				await page.click("#" + id);
				await done(i + 1);
			}
		},
		shows: `loading ${later}/one/twin|one: the first twin|loading ${later}/two/twin|two: the second twin|loading constructor|three: constructor|two: the second twin|`,
	},
	After: { shows: "later   ok 0 " },
	Cancel: { shows: "later   ok 0 " },
	Fire: { shows: "next   ok 0 " },
	Asked: { shows: "reply reply.json  ok 200 hello", sends: ["GET"] },
	Handed: { shows: "later   ok 0 " },
	Unknown: { shows: "reply reply.json  ok 200 hello", sends: ["GET"] },
	Click: {
		act: async (page) => {
			await page.click("#inner");
			await page.click("#none");
			await page.click("#bar"); // its value is a number
			await page.click("#counted");
		},
		shows: "click button seven ok 0 |click buttons  ok 0 |click bar 3 ok 0 |counted counted  ok 0 ",
	},
	Keys: {
		act: async (page) => {
			await page.click("#field");
			for (const name of ["End", " ", "a", "Enter"]) await page.keyboard.press(name);
		},
		shows: "key field Space ok 0 |key field Enter ok 0 ",
		check: async (page) => is(await page.evaluate(() => field.value), "olda", "the field without the space"),
	},
	AnyKey: {
		act: async (page) => {
			await page.click("#field");
			// Chrome sends the first when it fills in a form, and the others belong to
			// someone who writes Chinese or Japanese.
			await page.evaluate(() => {
				for (const e of [new Event("keydown"), new KeyboardEvent("keydown", { key: "Enter", isComposing: true }), new KeyboardEvent("keydown", { key: "Process", keyCode: 229 })]) field.dispatchEvent(e);
			});
			await page.keyboard.press("b");
		},
		shows: "down field b ok 0 |up field b ok 0 ",
	},
	Input: { act: (page) => page.fill("#field", "äbc"), shows: "input field äbc ok 0 " },
	Box: {
		act: async (page) => {
			await page.click("#box");
			await page.click("#box");
		},
		shows: "box box tick ok 0 |box box tick no 0 ",
	},
	Storage: {
		act: async (page, open) => {
			const other = await open("Elements");
			await other.evaluate((key) => {
				localStorage[key + "?"] = "of another page";
				localStorage[key] = "elsewhere";
				localStorage.clear();
			}, key);
		},
		shows: "other  elsewhere ok 0 |other   ok 0 ",
	},
	Hidden: {
		act: (page) => page.evaluate(() => document.dispatchEvent(new Event("visibilitychange", { bubbles: true })) && undefined),
		shows: "sight  visible ok 0 ",
	},
	Form: {
		act: async (page) => {
			await page.fill("#text", "é & b");
			await page.click("#one");
			await page.click("#second");
		},
		shows: [
			"typed text 12 é & b one\r\ntwo a,c ",
			"changed text 12 é & b one\r\ntwo a,c ",
			...["typed one", "changed one", "send form"].map((name) => `${name} 13 é & b one\r\ntwo a,c |one on`),
		].join("|"),
		check: async (page, open, site) => {
			await sleep(300);
			ok((await page.url()).endsWith("/Form/") && !site.log.some((e) => e.path.endsWith("/never")), "the browser sent the form itself");
			const [, event] = await page.evaluate(() => gowebSteps.slice(-1)[0]);
			const read = Object.entries(JSON.parse(event.Value).Fields);
			// The same form in a page whose code has nothing to do with it.
			const plain = await open("Elements");
			await plain.fill("#text", "é & b");
			await plain.click("#one");
			await plain.click("#second");
			const sent = () => site.log.find((e) => e.path.endsWith("/never"))?.sent;
			await eventually("the browser sending the form", sent);
			const native = new URLSearchParams(sent());
			native.delete("file");
			is(read.sort(), [...new Set(native.keys())].map((name) => [name, native.getAll(name)]).sort(), "the fields, and what the browser sends without page code");
		},
	},
};

/** Opens one of the small pages. at is what stands behind its address. */
export const opens = async (context, site, name, at = "", how) => {
	const page = await context.newPage();
	page.problems = [];
	page.on("pageerror", (e) => page.problems.push(e.message));
	await page.goto(`${site.url}parts/${name}/${at}`, how);
	return page;
};

/** Does something in each of these pages, and compares what happened with native
 * Go. Behind the name of a page can stand what happens there. */
export const compare = async (t, pages) => {
	const files = [];
	const one = async (what, { serve, stored, scripts, profile, at, how, act, shows = "", sends, check }) => {
		const name = /^\w+/.exec(what)[0];
		const site = await t.site("conform", { base: "/" });
		serve?.(site);
		// How old the time of each event is when its action runs.
		const age = () => {
			globalThis.ages = [];
			addEventListener("goweb", ({ detail: [name, x] }) => x && name != "loading" && ages.push(Date.now() - x.Time)); // goroutines go on without an event
		};
		const context = await t.profile({ ...profile, record: true, scripts: [age, ...(scripts ?? [])] });
		const open = async (name, at) => {
			const page = await opens(context, site, name, at, how);
			await until(page, "opening the page " + name, () => globalThis.gowebSteps.length > 0);
			return page;
		};
		site.extra[`/parts/${name}/reply.json`] = "hello";
		if (stored) await (await open("Elements")).evaluate(([key, stored]) => (localStorage[key] = stored) && undefined, [key, stored]);
		t.step = "opening the page " + what;
		const page = await open(name, at);
		const { deviceScaleFactor: scale } = profile ?? {};
		if (scale && (await page.evaluate(() => devicePixelRatio)) != scale) throw new NotHere("this browser keeps the pixels of its screen");
		await act?.(page, open, site);
		await until(page, `the page ${what} showing ${JSON.stringify(shows)}`, (shows) => document.getElementById("out").textContent == shows || !document.getElementById("goweb-stopped").hidden, shows);
		is(await out(page), shows, "the page " + what);
		is(page.problems, [], "problems in the page " + what);
		if (sends) {
			const { method, sentType, sent } = site.log.find((e) => e.path.endsWith("/reply.json"));
			is([method, sentType, sent].filter((x) => x), sends, "the request of the page " + what);
		}
		const ages = await page.evaluate(() => ages);
		ok(ages.every((ms) => ms >= 0 && ms < 5000), `the times of the events in ${what}, in milliseconds before their actions ran: ${ages}`);
		files.push(await t.record(page, "parts-" + what.replace(/\W+/g, "-"), name));
		await check?.(page, open, site);
		await context.close();
	};
	for (const [name, how] of Object.entries(pages)) {
		await one(name, how).catch((e) => {
			if (!(e instanceof NotHere)) throw Error(`the page ${name}: ${e.message}`, { cause: e.cause });
			t.leaves(`the page ${name}: ${e.message}`);
		});
	}
	await t.replay(...files);
};

export default [
	{
		id: "parts",
		area: "Correctness",
		name: `${Object.keys(pages).length} small pages that each contain one part of the browser adapter do the same as native Go`,
		run: (t) => compare(t, pages),
	},
	{
		id: "zones",
		area: "Correctness",
		name: "a page shows times on the clock of its visitor, and native Go shows the same ones in this time zone",
		// These have had the same rules for as long as page code has been able to run. The clocks
		// change in spring, in autumn, by half an hour and never.
		run: async (t) => {
			const files = [];
			for (const zone of ["America/New_York", "Europe/Berlin", "America/St_Johns", "Australia/Lord_Howe", "Asia/Kolkata", "UTC"]) {
				const context = await t.profile({ record: true, timezoneId: zone });
				const page = await opens(context, await t.site("conform", { base: "/" }), "Zoned");
				await until(page, "opening the page Zoned", () => globalThis.gowebSteps.length > 0);
				is(page.problems, [], "problems in " + zone);
				files.push(await t.record(page, "zones-" + zone.replace("/", "-"), "Zoned"));
				const here = await page.evaluate(() => Intl.DateTimeFormat().resolvedOptions().timeZone);
				const shown = await out(page);
				await context.close();
				if (here != zone && !(zone == "Asia/Kolkata" && here == "Asia/Calcutta")) {
					t.leaves(`time zones other than ${here}, which is the one of the computer`);
					break;
				}
				const want = { "America/New_York": "Sat Sep  8 21:46 2001 -0400", "Europe/Berlin": "Sun Sep  9 03:46 2001 +0200", "America/St_Johns": "Sat Sep  8 23:16 2001 -0230", "Australia/Lord_Howe": "Sun Sep  9 12:16 2001 +1030", "Asia/Kolkata": "Sun Sep  9 07:16 2001 +0530", UTC: "Sun Sep  9 01:46 2001 +0000" };
				is(shown, want[zone], "a moment in " + zone);
			}
			await t.replay(...files);
		},
	},
];
