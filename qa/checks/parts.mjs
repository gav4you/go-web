// A page only gets the parts of the browser adapter that it uses. Each of these
// small pages uses one, and it has to work without the others.
import { eventually, is, until } from "../lib.mjs";

const out = (page) => page.evaluate(() => document.getElementById("out").textContent);
const key = "conform";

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
	Forget: { stored: "before", check: async (page) => is(await page.evaluate((key) => localStorage[key], key), undefined, "what is stored") },
	Saved: { stored: "before", shows: "before" },
	PassedOn: { stored: "before", shows: "before" },
	Fetch: { shows: "reply   ok 200 hello", sends: ["GET"] },
	Put: { shows: "reply   ok 200 hello", sends: ["PUT", "application/json", '{"a":1}'] },
	Post: { shows: "reply   ok 200 hello", sends: ["POST", "application/json", '{"a":1}'] },
	PostForm: { shows: "reply   ok 200 hello", sends: ["POST", "application/x-www-form-urlencoded;charset=UTF-8", "many=a&many=%C3%A4%0D%0A%2B&name=Ann+%26+Bob"] },
	After: { shows: "later   ok 0 " },
	Cancel: { shows: "later   ok 0 " },
	Fire: { shows: "next   ok 0 " },
	Unknown: { shows: "reply   ok 200 hello", sends: ["GET"] },
	Click: {
		act: async (page) => {
			await page.click("#inner");
			await page.click("#none");
			await page.click("#bar"); // its value is a number
		},
		shows: "click button seven ok 0 |click buttons  ok 0 |click bar 3 ok 0 ",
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
			await page.keyboard.press("b");
		},
		shows: "key field b ok 0 ",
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
			await other.evaluate((key) => (localStorage[key] = "elsewhere"), key);
		},
		shows: "other  elsewhere ok 0 ",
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
			"typed text 10 é & b one\r\ntwo a,c ",
			"changed text 10 é & b one\r\ntwo a,c ",
			...["typed one", "changed one", "send form"].map((name, i) => `${name} ${i == 2 ? 12 : 11} é & b one\r\ntwo a,c |one on`),
		].join("|"),
		check: async (page, open, site) => {
			const [, event] = await page.evaluate(() => gowebSteps.at(-1));
			const read = Object.entries(JSON.parse(event.Value).Fields).flatMap(([name, list]) => list.map((value) => [name, value]));
			// The same form in a page whose code has nothing to do with it.
			const plain = await open("Elements");
			await plain.fill("#text", "é & b");
			await plain.click("#one");
			await plain.click("#second");
			const sent = () => site.log.find((e) => e.path.endsWith("/never"))?.sent;
			await eventually("the browser sending the form", sent);
			const native = [...new URLSearchParams(sent())].filter(([name]) => name != "file");
			const sort = (list) => list.map((x) => x.join("=")).sort();
			is(sort(read), sort(native), "the fields, and what the browser sends without page code");
		},
	},
};

export default [
	{
		id: "parts",
		area: "Correctness",
		name: `${Object.keys(pages).length} small pages that each contain one part of the browser adapter do the same as native Go`,
		run: async (t) => {
			const files = [];
			for (const [name, { stored, act, shows = "", sends, check }] of Object.entries(pages)) {
				const site = await t.site("conform", { base: "/" });
				const context = await t.profile({ record: true });
				const open = async (name) => {
					const page = await context.newPage();
					page.problems = [];
					page.on("pageerror", (e) => page.problems.push(e.message));
					await page.goto(`${site.url}parts/${name}/`);
					await until(page, "opening the page " + name, () => globalThis.gowebSteps.length > 0);
					return page;
				};
				site.extra[`/parts/${name}/reply.json`] = "hello";
				if (stored) await (await open("Elements")).evaluate(([key, stored]) => (localStorage[key] = stored) && undefined, [key, stored]);
				const page = await open(name);
				await act?.(page, open);
				await until(page, `the page ${name} showing ${JSON.stringify(shows)}`, (shows) => document.getElementById("out").textContent == shows || !document.getElementById("goweb-stopped").hidden, shows);
				is(await out(page), shows, "the page " + name);
				is(page.problems, [], "problems in the page " + name);
				if (sends) {
					const { method, sentType, sent } = site.log.find((e) => e.path.endsWith("/reply.json"));
					is([method, sentType, sent].filter((x) => x), sends, "the request of the page " + name);
				}
				files.push(t.save("parts-" + name, { page: name, steps: await page.evaluate(() => gowebSteps) }));
				await check?.(page, open, site);
				await context.close();
			}
			await t.replay(...files);
		},
	},
];
