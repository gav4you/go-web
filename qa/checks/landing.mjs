// The example examples/landing: a Go project of its own that uses the platform.
import { eventually, healthy, is, match, ok, opening, requests, saidAt, says, shown, sleep, text, until } from "../lib.mjs";

const open = async (t, options = {}) => {
	const site = await t.program("/", t.world.landing, "--addr", "127.0.0.1:0");
	const page = await (await t.profile(options)).newPage();
	page.test = t;
	page.problems = [];
	// WebKit also counts a request that failed.
	page.on("pageerror", (e) => /due to access control checks/.test(e.message) || page.problems.push(e.message));
	await page.goto(site.url);
	// The page's code turns the browser's own messages off.
	if (options.javaScriptEnabled !== false) await until(page, "opening the page", () => document.getElementById("order")?.noValidate);
	return [site, page];
};

const fill = async (page) => {
	await page.fill("#name", "A reader");
	await page.fill("#mail", "reader@example.org");
	await page.click("input[value=story]");
	await page.fill("#pages", "48");
	await page.fill("#copies", "20");
	await page.click("input[value=box]");
};

/** The questions that have a message. */
const wrong = (page) => page.evaluate(() => [...document.querySelectorAll(".wrong")].filter((e) => e.textContent).map((e) => e.id.replace("-wrong", "")));

// The page also reports to /mistakes, for example when its code takes 20 seconds.
const orders = (site) => site.log.filter((e) => e.method == "POST" && e.path == "/orders");

export default [
	{
		id: "landing",
		area: "Another project",
		name: "A landing page of another Go project: three examples to switch, and a form of seven questions that the browser and the server check with the same Go code",
		run: async (t) => {
			const [site, page] = await open(t);
			const files = ["home page", "static/landing.js", "style.css"];
			const first = await opening(site, files);
			is(first.names, files, "requests on opening");
			const examples = () => page.evaluate(() => [...document.querySelectorAll(".example")].filter((e) => e.offsetHeight).map((e) => e.id));
			is(await examples(), ["example-recipes"], "the first example");
			for (const name of ["story", "guide"]) {
				await page.click("#show-" + name);
				await until(page, "the example " + name, (name) => !document.getElementById("example-" + name).hidden, name);
				is(await examples(), ["example-" + name], "the examples that are shown");
				is(await page.evaluate(() => [...document.querySelectorAll("[aria-current]")].map((e) => e.value)), [name], "the button that is marked");
			}
			is(requests(site).names, [], "requests to switch the example");

			// The code for the form comes with the first use, and nothing gets lost.
			await page.click("#send");
			await says(page, "status", /^Please look at the marked answers\.$/);
			is(await wrong(page), ["name", "mail", "kind", "pages", "copies"], "the questions with a mistake");
			is(await page.evaluate(() => document.activeElement.id), "name", "the focus");
			const form = requests(site);
			is(form.names, ["static/landing-form.js"], "requests of the form");
			await fill(page);
			await until(page, "no mistakes", () => [...document.querySelectorAll(".wrong")].every((e) => !e.textContent));
			is([await text(page, "price"), await text(page, "status")], ["About €190.16", ""], "price and status");
			is(orders(site).length, 0, "orders before the form was right");
			await page.click("#send");
			await until(page, "the thanks", () => document.getElementById("thanks").offsetHeight);
			is([await text(page, "number"), await shown(page, "order"), await page.evaluate(() => document.activeElement.id)], ["B-0001", false, "thanks"], "number, form, focus");
			is(orders(site).length, 1, "orders");
			await healthy(page);
			t.notes.bytes = { opening: first.bytes, script: first.script, form: form.bytes };
		},
	},
	{
		id: "landing-mistake",
		area: "Another project",
		name: "Page code that goes wrong tells its server, and the visitor can still send the form",
		run: async (t) => {
			const [site, page] = await open(t);
			await page.evaluate(() => document.getElementById("price").remove());
			await page.fill("#pages", "48");
			await until(page, "the message", () => document.getElementById("goweb-stopped").offsetHeight);
			await eventually("the server hearing of it", () => site.log.some((e) => e.path == "/mistakes" && e.status));
			const { status, sent } = site.log.find((e) => e.path == "/mistakes");
			is(status, 204, "what the server answers");
			match(sent, /^Error: the page has no element price\. The action typed asked for this\n/, "what the server heard");
			await page.click("#send");
			await page.waitForURL(/\/orders/);
			match(await text(page, "copies-wrong"), /copies/, "what the server says about the form");
		},
	},
	{
		id: "landing-plain",
		area: "Another project",
		name: "The same page without JavaScript: the server switches the examples, and gives the form back with its mistakes",
		run: async (t) => {
			const [site, page] = await open(t, { javaScriptEnabled: false });
			await page.click("#show-guide");
			await page.waitForURL(/\?example=guide/);
			is([await page.locator("#example-guide").isVisible(), await page.locator("#example-recipes").isVisible()], [true, false], "the examples");
			await fill(page);
			await page.click("input[value=other]");
			await page.click("#send");
			await page.waitForURL(/\/orders/);
			is(await page.locator("#wish-wrong").textContent(), "Please tell us what kind of book it is.", "the message");
			is([await page.inputValue("#name"), await page.inputValue("#pages"), await page.isChecked("input[value=box]")], ["A reader", "48", true], "the answers that came back");
			await page.fill("#wish", "A songbook");
			await page.click("#send");
			await page.locator("#thanks").waitFor();
			is(await page.locator("#number").textContent(), "B-0001", "the number");
			ok(!site.log.some((e) => /\.js/.test(e.path)), "a script was downloaded");
		},
	},
	{
		id: "landing-lost",
		area: "Another project",
		name: "The answer to an order gets lost, and so does the code of the form: the page says so, the answers stay, and pressing Send again gives one order",
		run: async (t) => {
			const [site, page] = await open(t);
			const code = [{ status: 503 }];
			site.fault = (entry) => /landing-form/.test(entry.path) && code.shift();
			await page.fill("#name", "A reader");
			await says(page, "status", /^Something did not load: /);
			await fill(page);
			await until(page, "the price", () => /190/.test(document.getElementById("price").textContent));
			for (const [fault, message] of [
				[{ lose: "answer" }, /^Your order did not arrive: (?!the server)./],
				[{ status: 500 }, /^Your order did not arrive: the server had a problem \(500\)/],
			]) {
				site.fault = (entry) => entry.method == "POST" && fault;
				await page.click("#send");
				await says(page, "status", message);
				is([await page.evaluate(() => document.getElementById("name").value), await shown(page, "order")], ["A reader", true], "the answers");
			}
			let answer;
			site.fault = (entry) => entry.method == "POST" && { wait: new Promise((done) => (answer = done)) };
			await page.click("#send");
			const told = await saidAt(page, "status", /^Sending takes longer than usual/);
			t.notes.toldAfter = +(told - (await page.evaluate(() => qa.marks.click / 1000))).toFixed(1);
			ok(t.notes.toldAfter < 5, `the page said after ${t.notes.toldAfter} s that the answer is late`);
			answer();
			await until(page, "the thanks", () => document.getElementById("thanks").offsetHeight);
			is(await text(page, "number"), "B-0001", "the number");
			site.fault = undefined;
			// Some browsers repeat a request by themselves when the connection breaks.
			const sent = orders(site).map((e) => e.sent);
			ok(sent.length >= 3 && new Set(sent).size == 1, "what was sent: " + sent.join("\n"));
			t.notes.sent = sent.length;
			const other = new URLSearchParams(sent[0]);
			other.set("key", "another");
			is(await (await fetch(site.url + "orders", { method: "POST", body: other })).json(), { number: "B-0002", wrong: {} }, "the next order");
			await healthy(page);
		},
	},
	{
		id: "landing-newer",
		area: "Another project",
		name: "A new version of the website comes while someone fills in the form: the page says so, and the browser sends the form itself. Without a connection nothing is sent, and the page says that, too",
		run: async (t) => {
			const [site, page] = await open(t);
			const code = /landing-form/;
			site.fault = (entry) => (code.test(entry.path) ? { status: 404 } : undefined);
			await fill(page);
			await says(page, "status", /^There is a newer version of this page, but you can still send your answers\.$/);
			await page.click("#send");
			await page.waitForURL(/\/orders/);
			await page.locator("#thanks").waitFor();
			is(await page.locator("#number").textContent(), "B-0001", "the number");
			is(orders(site).map((e) => new URLSearchParams(e.sent).get("name")), ["A reader"], "orders");

			site.fault = (entry) => (code.test(entry.path) || entry.method == "POST" ? { lose: "request" } : undefined);
			await page.goto(site.url);
			await until(page, "opening the page", () => document.getElementById("order").noValidate);
			await page.click("#send");
			await says(page, "status", /^Something did not load: .* nothing was sent\. Please press Send to try again\.$/);
			await sleep(300);
			is([await page.evaluate(() => location.pathname), orders(site).length], ["/", 1], "the page, and orders");
			site.fault = undefined;
			await fill(page);
			await page.click("#send");
			await until(page, "the thanks", () => document.getElementById("thanks").offsetHeight);
			is([await text(page, "number"), await page.evaluate(() => location.pathname)], ["B-0002", "/"], "the number, and the page");
			await healthy(page);
		},
	},
	{
		id: "landing-early",
		area: "Another project",
		name: "Someone fills in the form and sends it before the page's code is there: the browser sends it itself",
		run: async (t) => {
			if (t.world.name == "safari") return "Safari's driver waits for the page's code before it does anything";
			const site = await t.program("/", t.world.landing, "--addr", "127.0.0.1:0");
			site.fault = (entry) => (/\.js/.test(entry.path) ? { wait: new Promise(() => {}) } : undefined);
			const page = await (await t.profile()).newPage();
			await page.goto(site.url, { waitUntil: "commit" });
			await page.locator("#send").waitFor();
			await fill(page);
			await page.click("#send");
			await page.waitForURL(/\/orders/, { waitUntil: "commit" });
			await page.locator("#thanks").waitFor();
			is(await page.locator("#number").textContent(), "B-0001", "the number");
			is(orders(site).map((e) => new URLSearchParams(e.sent).get("name")), ["A reader"], "orders");
		},
	},
	{
		id: "landing-same",
		area: "Another project",
		name: "300 forms with odd answers: the page shows exactly the mistakes that the server finds, with the same price",
		run: async (t) => {
			const [, page] = await open(t);
			await page.click("#send");
			await says(page, "status", /marked answers/);
			const results = await page.evaluate(async () => {
				const smile = String.fromCodePoint(0x1f642);
				const some = {
					name: ["", " ", "Ada", "\u00a0", "\u2003x\u2003", "é".repeat(80), "é".repeat(81), smile.repeat(80), smile.repeat(81), "a\u0085", "\ufeff", "<b>", "\0"],
					mail: ["", "a@b.example", " a@b.example ", "a@b", "@b.example", "a@.b", "a@b.", "a@b@c.d", "a b@c.d", "ü@ö.example", "a@b..c", "a\u00a0b@c.d", smile + "@x.y"],
					kind: [undefined, "recipes", "guide", "story", "other", "\u202eother"],
					pages: ["", "16", " 16 ", "+16", "016", "18", "200", "204", "-16", "1e2", "16.0", "0x10", "٤٨", "48\n", "9007199254740993", "9223372036854775808", "4_8", "\t48"],
					copies: ["", "1", "19", "20", "99", "100", "500", "501", "0", "-1", "1,5", "20 ", "\u00a020", "1 0"],
					extras: [[], ["cover"], ["ribbon", "box"], ["cover", "ribbon", "box"], ["gold"], ["box", "box"]],
					wish: ["", " \n ", "x", "x".repeat(1000), "x".repeat(1001), smile.repeat(1000), "one\ntwo", "\r"],
				};
				// The same numbers in every browser.
				let seed = 7;
				const pick = (list) => list[(seed = (seed * 48271) % 2147483647) % list.length];
				const form = document.getElementById("order");
				for (const id of ["name", "mail", "pages", "copies"]) Object.assign(document.getElementById(id), { type: "text", maxLength: 100000 });
				const wrong = () => Object.fromEntries([...document.querySelectorAll(".wrong")].filter((e) => e.textContent).map((e) => [e.id.replace("-wrong", ""), e.textContent]));
				const list = [];
				let accepted = 0;
				for (let i = 0; i < 300; i++) {
					for (const id of ["name", "mail", "pages", "copies", "wish"]) document.getElementById(id).value = pick(some[id]);
					const kind = pick(some.kind);
					for (const e of form.querySelectorAll("[name=kind]")) e.checked = false;
					if (kind != undefined) Object.assign(form.querySelector("[name=kind]"), { value: kind, checked: true });
					const extras = pick(some.extras);
					[...form.querySelectorAll("[name=extras]")].forEach((e, n) => Object.assign(e, { checked: n < extras.length, value: extras[n] ?? "" }));
					document.getElementById("name").dispatchEvent(new Event("input", { bubbles: true }));
					const here = wrong();
					const answer = await fetch("/orders", { method: "POST", body: new URLSearchParams(new FormData(form)) });
					const there = await answer.json();
					if (answer.ok) accepted++;
					if (JSON.stringify(Object.entries(here).sort()) != JSON.stringify(Object.entries(there.wrong).sort())) list.push({ sent: Object.fromEntries(new FormData(form)), here, there: there.wrong });
				}
				return { list: list.slice(0, 3), different: list.length, accepted };
			});
			is(results.list, [], results.different + " forms where the page and the server differ");
			ok(results.accepted > 0 && results.accepted < 300, results.accepted + " forms were accepted");
			t.notes.accepted = results.accepted;
			await healthy(page);
		},
	},
];
