// What people and browsers do at the edges of package web, and the mistakes that
// stop a page. The small pages are those of internal/conform/parts/edges.go.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { eventually, is, match, ok, sleep, until } from "../lib.mjs";
import { library } from "../library.mjs";
import { compare, key, opens } from "./parts.mjs";
import { cat, choose } from "./requests.mjs";

const value = (page, id) => page.evaluate((id) => document.getElementById(id).value, id);
const opened = (page) => until(page, "opening the page", () => globalThis.gowebSteps?.length > 0);
const presses = async (page, ...names) => {
	for (const name of names) await page.keyboard.press(name);
};

// The key Home doesn't move the cursor on a Mac.
const left = (times) => Array(times).fill("ArrowLeft");

/** What the page knows about its form, and what is in it. */
const form = (page) =>
	page.evaluate(() => {
		const known = gowebSteps.filter(([name]) => name == "typed" || name == "changed").pop()?.[1].Value;
		const there = Object.create(null); // one field is called __proto__
		const form = document.getElementById("form");
		const files = [...form.elements].filter((x) => x.type == "file").map((x) => x.name); // in Firefox before 2021, an empty one is a text
		for (const [name, value] of new FormData(form)) {
			if (!files.includes(name)) (there[name] ??= []).push(value.replace(/\r\n?|\n/g, "\r\n"));
		}
		const text = (fields) => JSON.stringify(Object.entries(fields).sort());
		return { known: known && text(JSON.parse(known).Fields), there: text(there) };
	});

const mistakes = {
	element: /has no element nobody/,
	value: /list has no value/,
	switch: /list can't be switched off/,
	twice: /already has an element old/,
	script: /can't add a script/,
	handler: /can't set onclick/,
	document: /can't set srcdoc/,
	name: /attribute|name|character/i, // the browser's own words
	action: /has no action nobody/,
	measure: /has no action nobody/,
	match: /has no action nobody/,
	operation: /no adapter for nothing/,
	code: /on purpose/,
	wait: /all goroutines are asleep/,
};

/** Fills in fields before the page's code is there, as the browser does. */
const early = () =>
	document.addEventListener("readystatechange", () => {
		if (document.readyState != "interactive" || top != self) return;
		field.value = text.value = "early";
		box.checked = one.checked = s1.selected = x.checked = true;
	});

/** Page Fields sees the form as the browser sends it. */
const sameFields = async (page) => {
	const { known, there } = await form(page);
	is(known, there, "the fields that the page knows, and those in the form");
};

export default [
	{
		id: "order",
		area: "Correctness",
		name: "Actions run one after the other in the order in which they were asked for, also when an event comes in the middle of one, and Cancel drops one that waits for its turn or for its code",
		run: async (t) => {
			await compare(t, {
				Order: { shows: "first   ok 0 |second   ok 0 |third   ok 0 " },
				Nested: { shows: "open|focused field old ok 0 " },
			});
			const site = await t.site("conform", { base: "/" });
			const page = await (await t.profile({ record: true })).newPage();
			let send;
			site.fault = (entry) => /\/page-late-/.test(entry.path) && { wait: new Promise((done) => (send = done)) };
			await page.goto(site.url + "auto/");
			await opened(page);
			await page.evaluate(() => ["late", "both", "late", "drop"].forEach((name) => dispatchEvent(new Event(name))));
			await eventually("asking for the code of these actions", () => send);
			send();
			await until(page, "the action that is left", () => gowebSteps.some(([name]) => name == "both"));
			await sleep(100);
			is(await page.evaluate(() => gowebSteps.map(([name]) => name).filter((name) => name != "loading")), ["open", "drop", "both"], "the actions that ran");
		},
	},
	{
		id: "keys",
		area: "Experience",
		name: "Page code that waits for keys takes none away from a field, button, link or choice inside, and none that are pressed together with Shift or Ctrl",
		run: (t) =>
			compare(t, {
				Inner: {
					act: async (page) => {
						await page.evaluate(() => {
							globalThis.clicked = [];
							addEventListener("click", (e) => clicked.push(e.target.id));
							addEventListener("submit", (e) => {
								e.preventDefault();
								clicked.push(e.target.id);
							});
						});
						await page.focus("#inside");
						await presses(page, "a", "b", " ", "a", "?", "ArrowLeft", "x", "Home", "y");
						is(await value(page, "inside"), process.platform == "darwin" ? "ab axy?" : "yab ax?", "the field");
						await page.focus("#asked");
						await presses(page, "a", "Enter");
						await page.focus("#lines");
						await presses(page, "a", "Enter", " ", "a");
						is(await value(page, "lines"), "a\n a", "the field with several lines");
						await page.focus("#press");
						await presses(page, "Enter", " ");
						await page.focus("#there");
						await presses(page, "Enter");
						is(await page.evaluate(() => [clicked, location.hash]), [["ask", "press", "press", "there"], "#there"], "what was pressed");
						is(await page.evaluate(() => gowebSteps.length), 1, "steps before the first key that no element needs");
						// Without a form, Enter means nothing to a field with one line.
						await page.focus("#inside");
						await presses(page, "Enter");
						await page.evaluate(() => (right.checked = true)); // in WebKit, an arrow stops at the first choice
						await page.focus("#right");
						await presses(page, "ArrowLeft", "a");
						is(await page.evaluate(() => left.checked), true, "the choice");
						await page.focus("#press");
						await presses(page, "a");
						await page.focus("#there");
						await presses(page, "ArrowLeft");
						await page.focus("#region");
						await presses(page, "Control+a", "Shift+ArrowLeft", "b", "Shift+?", " ", "Enter", "Home");
					},
					shows: ["Enter", "a", "a", "ArrowLeft", "?", "Space", "Enter", "Home"].map((name) => `key region ${name} ok 0 `).join("|"),
				},
			}),
	},
	{
		id: "fields",
		area: "Correctness",
		name: "Page code can write into a field while someone types there, change what people typed, ticked or chose, and knows which button sent a form, also in older browsers",
		run: (t) =>
			compare(t, {
				Upper: {
					act: async (page) => {
						await page.fill("#field", "");
						await presses(page, "a", "b", "c", "ArrowLeft", "ArrowLeft", "x", "y");
						await until(page, "the letters in their order", () => field.value == "AXYBC");
						await page.focus("#text");
					},
					shows: "left field AXYBC ok 0 ",
				},
				Price: {
					act: async (page) => {
						await page.fill("#field", "");
						await presses(page, "1", "2");
						await until(page, "the first two digits", () => field.value == "12 €");
						await presses(page, ...left(4), "3", "4", "5");
						await until(page, "the other digits in front of them", () => field.value == "34,512 €");
					},
				},
				Short: {
					act: async (page) => {
						await page.fill("#field", "abcde");
						await presses(page, ...left(5), "x", "y");
						await until(page, "the first five letters", () => field.value == "xyabc");
					},
				},
				Number: {
					act: async (page) => {
						await page.focus("#number");
						await presses(page, "1", "e", "5");
						is(await value(page, "number"), "1e5", "the number");
					},
					shows: "typed number 1 ok 0 |typed number  no 0 |typed number 1e5 ok 0 ",
					check: async (page) => {
						await page.focus("#number");
						await presses(page, "End", "Backspace", "Backspace", "Backspace", "-");
						is(await page.evaluate(() => number.validity.badInput), true, "half a number");
						await page.click("#button");
						await until(page, "emptying the field", () => !number.validity.badInput);
					},
				},
				Pressed: {
					scripts: [
						() => {
							// Browsers before 2023 don't know the second argument.
							const { FormData } = globalThis;
							globalThis.FormData = function (form) {
								return new FormData(form);
							};
						},
					],
					act: async (page) => {
						await page.click("#second");
						await page.click("#third");
					},
					shows: "second,after|after,third",
					check: async (page) => is(await page.evaluate(() => document.getElementsByName("button").length), 4, "fields and buttons with that name"),
				},
				Odd: {
					// The page asks the browser for a copy of a field only when it has to,
					// because thousands of copies take seconds.
					scripts: [
						() => {
							const { cloneNode } = Node.prototype;
							globalThis.copies = 0;
							Node.prototype.cloneNode = function (deep) {
								globalThis.copies++;
								return cloneNode.call(this, deep);
							};
						},
					],
					check: async (page) => {
						const { copies, all } = await page.evaluate(() => ({ copies, all: document.querySelectorAll("#odd > *").length }));
						ok(all == 21 && copies < all, `${copies} copies of the ${all} fields that browsers show in their own way`);
					},
				},
				Attr: {
					act: async (page) => {
						await page.fill("#field", "typed");
						await page.click("#box");
						await page.click("#one");
						await page.click("#one");
						await page.selectOption("#single", "s1");
						await page.selectOption("#single", "s2");
						await page.click("#button");
						await until(page, "the page's change", () => field.value == "set");
						is(
							await page.evaluate(() => [box.checked, one.checked, single.value, video.muted, link.getAttribute("href"), there.getAttribute("href")]),
							[false, true, "s1", true, "about:invalid", "/javascript:"],
							"what the page changed",
						);
					},
				},
			}),
	},
	{
		id: "early",
		area: "Correctness",
		name: "What people type, tick, choose, click and send before the page's code has arrived counts, and typing goes on",
		run: async (t) => {
			// The browser fills in fields without an event, and people cause one.
			const typed = () =>
				document.addEventListener("readystatechange", () => {
					if (document.readyState != "interactive" || top != self) return;
					field.value = "typed";
					field.dispatchEvent(new Event("input", { bubbles: true }));
				});
			await compare(t, { Input: { scripts: [typed], shows: "input field typed ok 0 " } });
			// Firefox tells of it again after stop().
			const does = (what) => `document.addEventListener("readystatechange", () => document.readyState != "interactive" || top != self || globalThis.did || ((globalThis.did = true), ${what}));`;
			const key = (key) => `field.dispatchEvent(new KeyboardEvent("keydown", { key: "${key}", bubbles: true }))`;
			await compare(t, {
				Pressed: {
					scripts: [does("second.click()")],
					shows: "second,after",
					check: async (page) => ok(/\/Pressed\/$/.test(await page.url()), "the browser sent the form itself"),
				},
				Once: { scripts: [does("[button.click(), button.click()]")], shows: "press button seven ok 0 " },
				Keys: { scripts: [does(`[${key("a")}, ${key("Enter")}]`)], shows: "key field Enter ok 0 " },
			});
			// The browser follows a link in that time. One to a place on the page only waits, also
			// when the page's code takes longer. The page asks for it again and again then, but
			// the browser loads it once and runs it once.
			const loads = (site) => site.log.filter((e) => /\/page-/.test(e.path)).length;
			const looks = () => {
				addEventListener("goweb", () => (globalThis.scriptThen = globalThis.scriptThen || document.getElementById("goweb-code")));
				globalThis.intervals = new Set();
				const { setInterval, clearInterval } = globalThis;
				globalThis.setInterval = (...x) => {
					const id = setInterval(...x);
					intervals.add(id);
					return id;
				};
				globalThis.clearInterval = (id) => (intervals.delete(id), clearInterval(id));
			};
			for (const wait of [0, 2200]) {
				await compare(t, {
					Link: {
						serve: (site) => (site.fault = ({ path }) => /\/page-/.test(path) && { wait }),
						scripts: [does("jump.click()"), looks],
						shows: "jump jump ",
						check: async (page, open, site) => {
							is(loads(site), 1, "requests for the page's code, which took " + wait + " ms");
							await sleep(700);
							is(await page.evaluate(() => [scriptThen == document.getElementById("goweb-code"), intervals.size]), [true, 0], "the page doesn't look for its code any more once it's there");
						},
					},
				});
			}
			// A page whose second half comes late starts when all of it is there.
			const half = {
				change: (page) => ((half.stop = page.indexOf('<p id="out"')), page),
				get hold() {
					return sleep(1500);
				},
			};
			await compare(t, {
				Link: {
					serve: (site) => (site.fault = ({ path }) => path == "/parts/Link/" && half),
					scripts: [does("jump.click()")],
					shows: "jump jump ",
					check: (page, open, site) => is(loads(site), 1, "requests for the code of a page that comes in halves"),
				},
			});
			// A link to a mail or a download, and an empty answer, leave the page where it is, and
			// so does the button Stop. Chrome would never run the code then, WebKit lets nothing
			// come any more, and no event tells of that. Page code doesn't answer the link as well.
			// In WebKit on Linux, a link to a mail leads to a page that says it can't be shown. And
			// a second click ends there what the first one has begun, so it comes later. Until the
			// answer is there, no script comes at all.
			const webkit = /^(webkit|safari)$/.test(t.world.name);
			const file = { headers: { "content-disposition": "attachment" } };
			// The third one comes when the page has looked for its code already.
			const stays = [["more.click()", { status: 204 }], ["more.click()", { status: 204, wait: webkit ? 4000 : 1500 }], ["more.click()", { status: 204 }, 800], ["more.click()", file], ["stop()"]];
			if (process.env.VARIANT == "b") stays.pop();
			if (process.env.VARIANT == "c") stays.splice(0, 4);
			if (!webkit) stays.push(["mail.click()"]);
			// Without Safari around it, WebKit shows this download as a page.
			if (t.world.name == "webkit") stays.splice(3, 1);
			for (const [what, answer, after = 0] of stays) {
				const later = () => document.getElementById("jump").click();
				// A mistake in another script has nothing to do with this.
				const other = `dispatchEvent(new ErrorEvent("error", { message: "not here", filename: location.origin + "/other.js" }))`;
				const act = `setTimeout(() => fetch("/now.json").then(() => (${other}, ${what}${webkit ? "" : ", jump.click()"})), ${after})`;
				// The page's code comes after the click, also when the computer is busy.
				const serve = (site) => {
					site.extra["/now.json"] = "0";
					const now = () => site.log.some(({ path }) => path == "/now.json");
					site.fault = ({ path }) => (/\/page-/.test(path) ? { wait: eventually("a click", now).then(() => sleep(300), () => {}) } : path == "/parts/Elements/" && answer);
				};
				if (t.world.name != "safari") {
					await compare(t, {
						Link: {
							how: { waitUntil: "commit" },
							serve,
							scripts: [does(act)],
							act: async (page) => {
								if (!webkit) return;
								await until(page, `the link, after ${what} and ${JSON.stringify(answer)}`, () => document.getElementById("jump"));
								await page.evaluate(later);
							},
							shows: "jump jump ",
							check: (page, open, site) => what.startsWith("mail") && is(loads(site), 1, "requests for the page's code"),
						},
					});
					continue;
				}
				// Safari's driver waits until a page has loaded, and WebKit never says so here. That's
				// why another page opens this one.
				t.step = "another window, for " + what;
				const site = await t.site("conform", { base: "/" });
				serve(site);
				const context = await t.profile({ scripts: [`if (location.pathname == "/parts/Link/") ${does(act)}`] });
				const outer = await context.newPage();
				console.log(new Date().toISOString(), what, 'await outer.goto(site.url + "parts/Fetch');
				await outer.goto(site.url + "parts/Fetch/");
				console.log(new Date().toISOString(), what, 'await outer.evaluate(() => document.getE');
				await outer.evaluate(() => document.getElementById("button").addEventListener("click", () => (globalThis.other = open("/parts/Link/"))));
				console.log(new Date().toISOString(), what, 'await outer.click("#button");');
				await outer.click("#button");
				console.log(new Date().toISOString(), what, "await until(outer, `the page's code, aft");
				await until(outer, `the page's code, after ${what} and ${JSON.stringify(answer)}`, () => globalThis.other?.document.getElementById("goweb")?.dataset.run);
				console.log(new Date().toISOString(), what, 'await outer.evaluate(() => other.documen');
				await outer.evaluate(() => other.document.getElementById("jump").click());
				console.log(new Date().toISOString(), what, 'is(await outer.evaluate(() => other.docu');
				is(await outer.evaluate(() => other.document.getElementById("out").textContent), "jump jump ", "the other page, after " + what);
				console.log(new Date().toISOString(), what, 'await outer.evaluate(() => other.close()');
				await outer.evaluate(() => other.close());
				console.log(new Date().toISOString(), what, 'await context.close();');
				await context.close();
			}
			const links = await t.site("conform", { base: "/" });
			const tells = () => addEventListener("goweb", ({ detail: [name] }) => navigator.sendBeacon("/did-" + name));
			const away = await (await t.profile({ scripts: [tells, does("globalThis.more && more.click()")] })).newPage();
			// Page code doesn't answer it as well, when it's there before the next page. Firefox
			// lets no code come any more by then.
			const did = (name) => links.log.some(({ path }) => path == "/did-" + name);
			links.fault = ({ path }) => (path.endsWith("/Elements/") ? { wait: Promise.race([eventually("the page's code", () => did("open")).then(() => sleep(300)), sleep(3000)]) } : {});
			t.step = "a link to another page";
			await away.goto(links.url + "parts/Link/");
			await until(away, "following the link", () => location.pathname == "/parts/Elements/" && out.textContent == '"fetch"');
			ok(!did("more"), "page code answered a link that the browser had followed");
			// The same when something on the way gives the page's code another address.
			await compare(t, {
				Pressed: {
					serve: (site) => {
						const elsewhere = (_, name) => {
							site.extra["/elsewhere/" + name] = readFileSync(join(site.dir, "parts/Pressed", name));
							return ` src="/elsewhere/${name}"`;
						};
						site.fault = ({ path }) => path == "/parts/Pressed/" && { change: (page) => Buffer.from(page.toString().replace(/ src="\/parts\/Pressed\/(page-\w+\.js)"/, elsewhere)) };
					},
					scripts: [does("second.click()")],
					shows: "second,after",
					check: async (page, open, site) => {
						ok(/\/Pressed\/$/.test(await page.url()), "the browser sent the form itself");
						ok(site.log.some(({ path, status }) => /^\/elsewhere\/page-/.test(path) && status == 200), "the code came from its old address");
					},
				},
			});
			await compare(t, {
				Input: { scripts: [early], shows: "input field early ok again 0 " },
				Box: { scripts: [early], shows: "box box tick ok again 0 " },
				Written: { scripts: [early], shows: "ticked box tick ok again 0 " },
				Vote: { scripts: [early], shows: "vote single s1 ok again 0 ", check: (page, open, site) => ok(!site.log.some((e) => e.method == "POST"), "the page sent a choice that nobody made") },
				Odd: {
					scripts: [
						() =>
							document.addEventListener("readystatechange", () => {
								if (document.readyState != "interactive" || top != self) return;
								const set = { range: 0, color: "#00ff00", date: "2026-12-25", time: "11:00", "datetime-local": "2026-12-25T11:00" };
								for (const e of document.querySelectorAll("#odd > *")) {
									if (e.type == "checkbox") e.checked = true;
									else if (e.options) e.selectedIndex = e.options.length - 1;
									else if (e.type != "radio") e.value = set[e.getAttribute("type")] ?? "7"; // also where a browser shows it as text
								}
							}),
					],
					// Three of the lists have nothing else to choose.
					shows: ["7", "0", "0", "#00ff00", "#00ff00", "2026-12-25", "11:00", "2026-12-25T11:00", "7", "7", "7", "on", "b", "c", "b", "7"].map((value) => `any  ${value} ok again 0 `).join("|"),
				},
				Early: {
					scripts: [
						() =>
							document.addEventListener("readystatechange", () => {
								if (document.readyState != "interactive" || top != self) return;
								field.value = "typed";
								for (const id of ["inner", "none", "title", "field"]) document.getElementById(id).click();
							}),
					],
					// Later clicks reach the same actions in the same order, from the innermost
					// element to the window.
					act: async (page) => {
						for (const id of ["inner", "none", "title", "field"]) await page.click("#" + id);
					},
					shows: Array(2).fill("inner button seven ok 0 |outer button seven ok 0 |anywhere button seven ok 0 |outer buttons  ok 0 |anywhere   ok 0 |anywhere   ok 0 |anywhere field typed ok 0 ").join("|"),
				},
				Fields: { scripts: [early], shows: "text|one|x|single", check: sameFields },
			});
			if (t.world.name == "safari") return; // its driver waits for all scripts before it does anything
			const site = await t.site("conform", { base: "/" });
			const page = await (await t.profile({ record: true })).newPage();
			let send;
			site.fault = (entry) => /\/page-/.test(entry.path) && { wait: new Promise((done) => (send = done)) };
			await page.goto(site.url + "parts/Upper/", { waitUntil: "commit" });
			await eventually("asking for the page's code", () => send);
			await page.fill("#field", "");
			await presses(page, "a", "b", "ArrowLeft");
			send();
			await until(page, "what was typed before", () => field.value == "AB");
			await presses(page, "c");
			await until(page, "what was typed after", () => field.value == "ACB");
			await page.focus("#text");
			is(await page.evaluate(() => out.textContent), "left field ACB ok 0 ", "what the page heard when the field was left");
		},
	},
	{
		id: "hints",
		area: "Correctness",
		name: "On the computer of whoever makes a page, the console names usual mistakes of which browsers tell nobody",
		run: async (t) => {
			const site = await t.site("conform", { base: "/" });
			site.extra["/parts/Usual/reply.json"] = "{}";
			let page = await (await t.profile({ record: true })).newPage();
			await page.goto(site.url + "parts/Usual/");
			const hints = async (name, want) => {
				await until(page, "the hints", (n) => qa.problems.length >= n, want.length);
				await sleep(200);
				is(await page.evaluate(() => qa.problems.splice(0)), want.map((x) => "goweb: " + x), "hints about " + name);
			};
			const asked = (name, list) => list.map((x) => `${x}. The action ${name} asked for this`);
			await hints("how the page starts", [
				...asked("open", [
					'Fetch("reply") has a time limit of 5 milliseconds. 5 seconds are 5000',
					'Post sends JSON, and this isn\'t JSON: "kind=milk". PostForm sends the fields of a form',
					'Send("reply") has a time limit of 5 milliseconds. 5 seconds are 5000',
					'Send sends JSON, and this isn\'t JSON: "kind=milk". For another text, say in its Header what it is, such as "Content-Type": "text/plain"',
					'browsers don\'t let a page set the header "cookie", so this request goes without it',
					'OpenPage("https://shop.example/") opens nothing, because this isn\'t an address of this website. OpenWebsite opens others',
					'OpenWebsite("mailto:shop.example") opens nothing, because this isn\'t an address of a website',
					'OpenWebsite("https://[") opens nothing, because this isn\'t an address of a website',
					'the browser refused the cookie "large". Its name can have letters, digits and signs such as - and _, and all of it at most 4096 bytes. An action called "saved" hears of it',
					'SetText("thing") shows nothing in an element <input>. SetValue writes into a field',
					'SetText("bar") shows nothing in an element <progress>',
					'Empty("thing") takes away what stands inside of an element, and leaves a field as it is. SetValue("thing", "") empties it',
					'SetValue("tick", "true") doesn\'t change whether the box is ticked. SetAttr("tick", "checked", "") ticks it, and RemoveAttr takes the tick away',
					'SetValue("choice", "three"): the list has no such choice, so nothing is chosen now',
					'SetValue("many", "a lot") leaves the field empty, because its type is number',
					'SetAttr("tick", "checked", "false") switches it on, because this attribute is on as soon as it is there. RemoveAttr switches it off',
					'SetAttr("long", "value", "text") changes nothing in an element <textarea>. SetValue does',
					'Show("styled", true) doesn\'t show it, because a style still says display: none',
					'Show("flexible", false) doesn\'t hide it, because a style says display: flex. This line in the style sheet helps: [hidden] { display: none !important }',
					'Show("dialog", true) doesn\'t open an element <dialog>. SetAttr("dialog", "open", "") does',
					'Focus("styled") did nothing, because the element was hidden or switched off',
				]),
				'two elements have the id "double". Page code only finds the first one',
				'the button "add" also sends the form that it stands in, and the browser loads another page then. If page code should have the form, wait for it with On: "submit" and Form in place of the click. If it shouldn\'t be sent, give the button type="button"',
				'the button "help" also sends the form that it stands in. If it shouldn\'t, give it type="button"',
				'a field in the form "other" has no name, so page code doesn\'t get its value: <input class="nameless">',
			]);
			// Another page on this computer has saved something under the same name.
			const [key, code] = await page.evaluate(() => [JSON.parse(document.getElementById("goweb").textContent).key, document.getElementById("goweb").dataset.code]);
			await page.evaluate((key) => (localStorage["goweb hints " + key] = "list"), key);
			await page.click("#help");
			await hints(
				"a click",
				asked("help", [
					'PostForm("reply") has a time limit of 5 milliseconds. 5 seconds are 5000',
					`the pages list and ${code.match(/([^/]+)-[0-9a-f]{16}\.js/)[1]} both save under the name "${key}", so each one finds what the other has saved last. If they shouldn't, give Body another name`,
					'Empty("long") takes away what stands inside of an element, and leaves a field as it is. SetValue("long", "") empties it',
				]).concat('the element "later" isn\'t a form, and the action write needs one'),
			);
			await page.click("#upload");
			await choose(page, "#photo", cat);
			await page.click("#upload");
			await hints("a file", [
				'someone chose a file in the form "photos", and it isn\'t sent, because page code never looks at Files in the web.Event. This sends it: b.Send(web.Request{Action: "...", Address: "...", Form: e.Form(), Files: e.Files}). The action photos sent the rest',
			]);
			await choose(page, "#picture", cat);
			await hints("a field for files", ['"picture" is a field for files, and the action picture doesn\'t look at Files in the web.Event. Value only has a name that the browser made up']);
			await t.replay(t.save("hints", { page: "Usual", steps: await page.evaluate(() => gowebSteps) }));
			// The next page waits for events in the wrong places. It doesn't need HTMX for that.
			page = await (await t.profile({ record: true, scripts: ["globalThis.htmx = {};"] })).newPage();
			await page.goto(site.url + "parts/Missed/");
			await hints("events that don't come, or not alone", [
				"the browser also opens its own menu when the action menu runs. If it shouldn't, give the action Prevent: true",
				...asked(
					"open",
					["(min-width: 600)", "print, (min-widht: 600px)", "screen and (hover: maybe)"].map((x) => `Match("is", "${x}") is never true, because the browser doesn't understand this condition. A length needs a unit, such as 600px`),
				),
				...asked("open", ['SetAttr("sheet", "style", "color: red; left: 7; top: 5px"): the browser doesn\'t know "left: 7", and leaves it out. A length needs a unit, such as 5px']),
				'a click on the link "away" also opens its address, so the browser leaves this page. If it shouldn\'t, give the action away Prevent: true',
				'a click on the link "word" also opens its address, so the browser leaves this page. If it shouldn\'t, give the action word Prevent: true',
				'a click on the link "top" also takes people to the top of the page. If it shouldn\'t, give the action top Prevent: true',
				'HTMX follows the link "boosted", too. Give it hx-boost="false"',
				'with Prevent, the action both also switches off the boxes in the element "both". Give it the ID of the link or button that is meant',
				...[
					["keydown", 'it can\'t have the focus. Give it tabindex="0"'],
					["dragstart", 'nobody can drag it. Give it draggable="true"'],
					["input", "it has no field"],
					["focus", "it can't have the focus itself. focusin and focusout also come from what stands in it"],
					["toggle", "only <details>, <dialog> and elements with the attribute popover send it"],
					["close", "only <dialog> sends it"],
					["scroll", "the page is scrolled, and not this element. Without ID, the action hears of the page"],
				].map(([on, why]) => `the event ${on} never comes from the element "sheet", because ${why}`),
				'a finger on the element "sheet" scrolls the page, and then no more pointermove comes. The style touch-action: none keeps the page where it is',
				"no mousemove comes from a finger that moves. pointerdown, pointermove and pointerup come from a mouse, a finger and a pen",
			]);
			await page.click("#fill");
			await hints("something new in a list", ['the event dragstart never comes from the element "rows", because nobody can drag it. Give it draggable="true"']);
			// The last one gives itself addresses which lead nobody back to it.
			page = await (await t.profile({ record: true, scripts: ["globalThis.htmx = {};"] })).newPage();
			await page.goto(site.url + "parts/Astray/");
			await hints("links", ['HTMX also follows the links that the action go answers. Give them hx-boost="false"']);
			const encode = "signs such as & and % have another meaning in an address. web.Form{\"q\": {text}}.Encode() writes a text so that it comes back as it was";
			const begins = (address) => `after PushAddress("${address}"), whoever loads this page again, or opens a link to it, sees the page as it began, because Open doesn't look at Address in its web.Start`;
			await page.click("#words");
			await presses(page, "a", " ", "b");
			await hints("an address with each letter", [
				"with each letter that somebody writes, the action typed adds a step for Back. ReplaceAddress adds none",
				begins("?q=a"),
				...asked("typed", [`PushAddress("?q=a "): ${encode}`]),
			]);
			const html = readFileSync(join(site.dir, "parts/Astray/index.html"), "utf8");
			site.extra["/parts/Astray/next"] = html;
			site.extra["/parts/newer"] = html.replace(/-[0-9a-f]{16}\.js/g, "-0123456789abcdef.js");
			site.fault = ({ path }, { accept }) => {
				const to = { "/parts/moved": "/parts/Astray/", "/parts/Elements": "/parts/Elements/", "/parts/Astray": "/parts/Astray/" }[path];
				if (to) return { status: 302, headers: { location: to } };
				// Some servers only say to a browser that opens a page that there is none.
				if (path.startsWith("/parts/nowhere/") && !(path.endsWith("?kind=tea") && accept == "text/html")) return { page: html };
			};
			const answers = (address, what) => `PushAddress("${address}"): the server answers this address with ${what}, and that's what everybody gets who loads this page again, or opens a link to it. It should answer with this page`;
			const strays = (address, to) => `after PushAddress("${address}"), the address "${to}" in this page leads to /parts/${to}, and no more to /parts/Astray/${to}. With / at the beginning, it always leads to the same place`;
			const nothing = 'PushAddress("https://shop.example/tea") changes nothing, because this isn\'t an address of this website';
			for (const [address, ...want] of [
				["?kind=tea#50% off"],
				['?kind="tea"', `PushAddress("?kind=\\"tea\\""): ${encode}`],
				["https://shop.example/tea", nothing],
				["/parts/Elements", strays("/parts/Elements", "next"), answers("/parts/Elements", "another page")],
				["/parts/nowhere/2?kind=tea", answers("/parts/nowhere/2?kind=tea", 404)],
				["/parts/moved", answers("/parts/moved", 'a redirect to "/parts/Astray/"')],
				// The server has a newer version of the page there.
				["/parts/newer"],
				["/parts/Astray"],
			]) {
				await page.selectOption("#kind", address);
				await hints("the address " + address, asked("chosen", want));
			}
			await page.evaluate(() => void history.back());
			await hints("Back", [
				"the action now runs after Back, and PushAddress adds a step for Back then, so nobody gets any further back. ReplaceAddress adds none",
				...asked("now", [`PushAddress("?q=<b>"): ${encode}`, 'ScrollTo("gone") did nothing, because the page doesn\'t show this element']),
			]);
			await page.evaluate(() => (next.setAttribute("href", "/parts/Astray/next"), next.click()));
			await hints("a link", asked("go", [`Fetch("reply", "reply.json?q=50%"): ${encode}`]));
			is(site.log.filter(({ path }) => path.startsWith("/parts/Astray/?")), [], "questions for the address at which the server has given the page");
			// Two pages in which HTMX leaves the links alone that page code answers.
			for (const [what, script, to] of [
				["a page without HTMX", () => ((words.type = "search"), menu.prepend(Object.assign(new Image(), { src: "next.png" }))), "next.png"],
				[
					"links that HTMX leaves alone",
					() => {
						globalThis.htmx = {};
						next.removeAttribute("hx-boost");
						for (const [x, boosts] of [[document.body, "true"], [menu, "false"]]) x.setAttribute("hx-boost", boosts);
						words.outerHTML = '<textarea id="words"></textarea>';
						menu.prepend(Object.assign(document.createElement("form"), { action: "send" }));
					},
					"send",
				],
			]) {
				const ready = `top == self && document.addEventListener("readystatechange", () => document.readyState == "interactive" && (${script})());`;
				page = await (await t.profile({ record: true, scripts: [ready] })).newPage();
				await page.goto(site.url + "parts/Astray/");
				await until(page, "the page's code", () => gowebSteps.length > 0);
				await page.selectOption("#kind", "/parts/newer");
				await hints(what, [begins("/parts/newer"), ...asked("chosen", [strays("/parts/newer", to)])]);
				await page.click("#words");
				await presses(page, "a");
				await hints("a letter in " + what, ["with each letter that somebody writes, the action typed adds a step for Back. ReplaceAddress adds none"]);
			}
			// This page is right.
			page = await (await t.profile({ record: true })).newPage();
			await page.goto(site.url + "parts/Search/?q=old");
			await until(page, "the hints", () => performance.getEntriesByType("resource").some(({ name }) => name.includes("hints")));
			await page.fill("#field", "a & b");
			await until(page, "the new address", () => location.search == "?q=a+%26+b");
			await hints("a page that looks at its address", []);
			site.fault = undefined;
			if (!page.route) return;
			// The maker can have a certificate, too. Visitors come to other addresses, and download nothing of this.
			for (const [origin, own] of [["https://localhost:8443", true], ["https://my-shop.test", true], ["http://shop.example", false], ["https://localhost.shop.example", false]]) {
				const other = await (await t.profile()).newPage();
				await other.route(origin + "/**", async (route) => route.fulfill({ response: await route.fetch({ url: route.request().url().replace(origin, site.origin) }) }));
				const before = site.log.length;
				await other.goto(origin + "/parts/Usual/");
				await until(other, "the page's code", () => document.getElementById("double").textContent == "A");
				await sleep(500);
				is(site.log.slice(before).some(({ path }) => path.includes("hints")), own, "whether the hints come at " + origin);
				is((await other.evaluate(() => qa.problems)).length > 0, own, "whether the console names mistakes at " + origin);
			}
		},
	},
	{
		id: "libraries",
		area: "Correctness",
		name: "Forms, and fields that the browser fills in, work beside an old library that changes the browser's own functions",
		run: (t) =>
			compare(t, {
				Pressed: {
					scripts: [library],
					act: async (page) => {
						await page.click("#second");
						await page.click("#third");
					},
					shows: "second,after|after,third",
				},
				Fields: { scripts: [library, early], shows: "text|one|x|single", check: sameFields },
			}),
	},
	{
		id: "others",
		area: "Correctness",
		name: "Page code goes on when another script replaces its elements or adds them later, hears fields that stand outside of their form, and starts only when somebody opens a page that the browser has prepared",
		run: (t) =>
			compare(t, {
				Swapped: {
					act: async (page) => {
						await page.click("#button");
						await page.evaluate(() => void (document.getElementById("buttons").innerHTML = '<button id="button" value="new">B</button>'));
						await page.click("#button");
						await page.evaluate(() => {
							document.body.insertAdjacentHTML("beforeend", '<button id="later" value="here">L</button> <input id="outside" form="form"> <form id="extra"><input id="inside-extra"></form>');
							document.getElementById("form").insertAdjacentHTML("beforeend", '<input id="foreign" form="extra">');
						});
						await page.click("#later");
						for (const id of ["outside", "foreign", "inside-extra", "text"]) await page.fill("#" + id, "x");
						await page.focus("#text");
					},
					shows: "press button seven ok 0 |press button new ok 0 |late later here ok 0 |typed outside|other foreign|other inside-extra|typed text",
				},
				After: {
					scripts: [
						() => {
							let prepared = true;
							Object.defineProperty(document, "prerendering", { get: () => prepared });
							addEventListener("load", () => {
								setTimeout(() => {
									globalThis.before = gowebSteps.length;
									prepared = false;
									document.dispatchEvent(new Event("prerenderingchange"));
								}, 300);
							});
						},
					],
					shows: "later   ok 0 ",
					check: async (page) => is(await page.evaluate(() => before), 0, "what the page did before somebody opened it"),
				},
			}),
	},
	{
		id: "back",
		area: "Correctness",
		name: "When the browser fills in a form again, after Back or after loading the page again, the page knows what is in it",
		run: async (t) => {
			const site = await t.site("conform", { base: "/" });
			const context = await t.profile({ record: true, scripts: [() => addEventListener("pageshow", () => setTimeout(() => (globalThis.there = true)))] });
			const page = await opens(context, site, "Fields");
			await opened(page);
			const { there: came } = await form(page);
			const ways = {
				back: async () => {
					await page.goto(site.url + "parts/Elements/");
					await opened(page);
					await page.goBack();
				},
				reload: () => page.reload(),
			};
			t.notes.filled = {};
			for (const [way, again] of Object.entries(ways)) {
				await page.fill("#text", "kept " + way);
				await page.fill("#long", "two\nlines");
				await page.click("#many-b");
				await page.click("#x");
				await page.selectOption("#single", "s1");
				const { there: before } = await form(page);
				ok(before != came, "nothing changed");
				await again();
				await until(page, "opening the page after " + way, () => globalThis.gowebSteps?.length > 0 && globalThis.there);
				const { known, there } = await form(page);
				is(known ?? came, there, `what the page knows after ${way}, and what is in the form`);
				t.notes.filled[way] = there == before ? "all" : there == came ? "nothing" : "a part";
			}
			is(page.problems, [], "problems in the page");

			// A choice that the browser makes again isn't sent again.
			site.extra["/parts/Vote/reply.json"] = "hello";
			const votes = () => site.log.filter((e) => e.method == "POST").map((e) => e.sent);
			await page.goto(site.url + "parts/Vote/");
			for (const [way, again] of Object.entries(ways)) {
				await opened(page);
				await page.evaluate(() => (globalThis.heard = () => out.textContent.split("200 hello").length - 1));
				const had = await page.evaluate(() => heard());
				await page.selectOption("#single", "s2");
				await page.selectOption("#single", "s1");
				await until(page, "both answers", (had) => heard() == had + 2, had);
				const before = votes().length;
				await again();
				await until(page, "opening the page after " + way, () => globalThis.gowebSteps?.length > 0 && globalThis.there);
				await sleep(150);
				const chosen = await page.evaluate(() => [single.value, out.textContent]);
				if (chosen[1].includes("200")) continue; // the browser kept the whole page
				is(chosen[1], chosen[0] == "s1" ? "vote single s1 ok again 0 " : "", "what the page heard after " + way);
				is(votes().length, before, "choices that were sent");
				await page.selectOption("#single", "s2");
				await until(page, "sending the next choice", () => /200 hello/.test(out.textContent));
			}
		},
	},
	{
		id: "elements",
		area: "Correctness",
		name: "Page code adds parts to a picture, a picture and a formula to a text, moves the focus to a heading and a link without an address, empties a list of pictures with a text, and hears at which place a video is",
		run: (t) =>
			compare(t, {
				Draw: {
					check: async (page) => {
						const kinds = await page.evaluate(() => ["dot", "hole", "words", "small", "line", "formula", "letter"].map((id) => document.getElementById(id).namespaceURI.split("/").pop()));
						is(kinds, ["svg", "svg", "xhtml", "svg", "svg", "MathML", "MathML"], "the kinds of the new elements");
						is(await page.evaluate(() => [dot.getBBox().width, getComputedStyle(dot).display, getComputedStyle(label).display, list.lastChild.outerHTML]), [10, "inline", "none", "<li></li>"], "the circle, the text that is hidden, and an element without an id");
					},
				},
				Heading: {
					check: async (page) => is(await page.evaluate(() => [document.activeElement.id, title.tabIndex, button.hasAttribute("tabindex"), document.getElementById("plain").getAttribute("tabindex"), document.getElementById("picture") == null]), ["title", -1, false, "-1", true], "the focus, the order of the Tab key, a link without an address, and a list that lost its picture"),
				},
				Video: {
					act: (page) =>
						page.evaluate(() => {
							const video = document.getElementById("video");
							video.currentTime = 1.25;
							video.dispatchEvent(new Event("pause"));
						}),
					shows: "paused video 1250",
				},
			}),
	},
	{
		id: "saving",
		area: "Correctness",
		name: "Three requests of 30 KB at a time arrive, one that is sent when someone leaves the page arrives, and page code hears when the browser has no room to save something",
		run: (t) =>
			compare(t, {
				Big: {
					scripts: [
						() => {
							const real = fetch;
							globalThis.goesOn = [];
							globalThis.fetch = (url, init) => {
								goesOn.push(init.keepalive);
								return real(url, init);
							};
						},
					],
					shows: "4",
					check: async (page) => is(await page.evaluate(() => goesOn), [true, true, false, true], "requests that go on when the page is closed"),
				},
				Leave: {
					check: async (page, open, site) => {
						await page.goto(site.url + "parts/Elements/");
						await eventually("sending the last word", () => site.log.some((e) => e.method == "PUT" && e.sent == '"last"'));
					},
				},
				Full: {
					act: async (page) => {
						await page.evaluate(() => {
							for (let n = 2 ** 24, i = 0; n >= 1; ) {
								try {
									localStorage["full" + i++] = "x".repeat(n);
								} catch {
									n /= 2;
								}
							}
						});
						await page.click("#button");
					},
					shows: "refused",
				},
			}),
	},
	{
		id: "mistakes",
		area: "Correctness",
		name: `${Object.keys(mistakes).length + 4} mistakes in page code stop the page with a message to the person, one to the server and an error that others can collect, also when the page can't even open. What is being saved goes on`,
		run: async (t) => {
			const site = await t.site("conform", { base: "/" });
			const context = await t.profile({ record: true });
			const stops = async (name, pattern, shows, profile = context) => {
				site.log.length = 0;
				const page = await opens(profile, site, name);
				await until(page, "the message", () => !document.getElementById("goweb-stopped").hidden);
				await until(page, "the error", () => qa.problems.length > 0);
				match((await page.evaluate(() => qa.problems)).join("; "), pattern, "the error");
				await eventually("the server hearing of it", () => site.log.some((e) => e.path == "/mistakes" && e.sent));
				await sleep(150);
				const told = site.log.filter((e) => e.path == "/mistakes").map((e) => e.sent);
				is(told.length, 1, "how often the server heard of it");
				match(told[0], pattern, "what the server heard");
				is(await page.evaluate(() => [document.getElementById("out").textContent, document.getElementById("out").title]), [shows, ""], "what the page did before and after");
				await page.close();
				return told[0];
			};
			for (const [name, pattern] of Object.entries(mistakes)) {
				const first = await opens(context, site, "Elements");
				await first.evaluate(([key, name]) => void (localStorage[key] = name), [key, name]);
				await first.close();
				const inGo = ["code", "wait"].includes(name); // the others show in what it asks for
				const told = await stops("Wrong", pattern, inGo ? "" : "open");
				is(/The action open asked for this/.test(told), !inGo, `the server hears of the action after the mistake "${name}"`);
			}
			await stops("Missing", /has no element nobody/, "");
			await stops("NoForm", /the element button isn't a form, and the action send needs one/, "");
			await stops("Broken", /index out of range/, "");
			// As when a header and the page below it each bring page code along.
			const twice = () =>
				document.addEventListener("readystatechange", () => {
					if (document.readyState == "interactive" && top == self) document.body.append(document.getElementById("goweb").cloneNode(true));
				});
			await stops("Elements", /one document can only have one page of Go code/, "", await t.profile({ scripts: [twice] }));

			// What is being saved at that moment still arrives.
			site.extra["/parts/Careful/reply.json"] = "hello";
			let send;
			site.fault = (entry) => entry.method == "PUT" && { wait: new Promise((done) => (send = done)) };
			const page = await opens(context, site, "Careful");
			await opened(page);
			await page.click("#button");
			await until(page, "the message", () => !document.getElementById("goweb-stopped").hidden);
			await eventually("the request", () => send);
			await sleep(150);
			send();
			const request = site.log.find((e) => e.method == "PUT");
			await eventually("the answer", () => request.status);
			ok(!request.left, "the page broke off what it was saving");
			await page.close();

			// The keys work as in any page then, and so does a form that the server
			// understands. Another one stays where it is.
			for (const name of ["Stuck", "Halted"]) {
				const page = await opens(context, site, name);
				await opened(page);
				// The files of other tools can have names like those with page code. What goes
				// wrong there is not for this report.
				site.log.length = 0;
				site.extra["/other/main-0123456789abcdef.js"] = 'throw Error("not from Go")';
				await page.evaluate(() => {
					const other = document.createElement("script");
					other.src = "/other/main-0123456789abcdef.js";
					other.id = "other";
					document.head.append(other);
				});
				await until(page, "the mistake of another script", () => qa.problems.some((x) => x.includes("not from Go")));
				await page.click("#button");
				await until(page, "the message", () => !document.getElementById("goweb-stopped").hidden);
				const reports = () => site.log.filter((e) => e.path == "/mistakes").map((e) => e.sent);
				await eventually("the server hearing of it", () => reports().length);
				ok(/^Error: on purpose/.test(reports()[0]), "the server heard of something else: " + reports());
				await page.evaluate(() => {
					field.focus();
					field.setSelectionRange(3, 3); // End doesn't move the cursor on a Mac
				});
				await presses(page, " ", "x");
				is(await value(page, "field"), "old x", "the field");
				await page.click("#second");
				const sent = () => site.log.find((e) => e.path == `/parts/${name}/never`)?.sent;
				if (name == "Halted") await eventually("the browser sending the form", sent);
				else await sleep(300);
				is(new URLSearchParams(sent()).getAll("button"), name == "Halted" ? ["second", "after"] : [], "what the browser sent with the button");
			}
		},
	},
];
