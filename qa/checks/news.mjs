// HTML from the server, the order of a list, what can be seen, the clipboard, replies
// that come in parts, and news that the server sends by itself. The small pages are
// those of internal/conform/parts/news.go.
import { eventually, is, NotHere, ok, sleep, until } from "../lib.mjs";
import { compare } from "./parts.mjs";

/** Lets the server give these answers, by the last part of the address: a type, a body
 * and a status, or a function that gets the response and the headers of the request. */
const gives = (site, answers) => {
	site.fault = ({ path }, headers) => {
		const found = answers[/[^/?]*(\?|$)/.exec(path)[0].replace("?", "")];
		if (!found) return {};
		if (typeof found == "function") return { live: (r) => void found(r, headers, path) };
		const [type, body, status = 200] = found;
		return { live: (r) => void r.writeHead(status, type ? { "Content-Type": type } : {}).end(body) };
	};
};

const html = "text/html; charset=utf-8";

/** Waits until the page has said this last. */
const says = (page, last) => until(page, `the page saying "${last}" at the end`, (last) => out.textContent == last || out.textContent.endsWith("|" + last), last);

/** Writes something into the field, as if a visitor had done it at once. */
const enters = (page, what) =>
	page.evaluate((what) => {
		field.value = what;
		field.dispatchEvent(new Event("change", { bubbles: true }));
	}, what);

const inside = (page) => page.evaluate(() => list.innerHTML);

// A page that only trusts HTML from policies with a name.
const strict = "require-trusted-types-for 'script'; trusted-types goweb goweb-first";

const rows = `<li id="fresh">A &amp; <b>B</b><script>globalThis.ran = true</script></li>`;
const sets = {
	"rows.html": [html, rows],
	"more.html": [html, `<li><input id="typed" value="abc"></li>`],
	"number.html": [html, `<li><input id="typed" type="number" value="5"></li>`],
	"typed.html": ["Text/HTML", `<li><input id="typed" value="xyz"></li>`, 422],
	"note.txt": ["text/plain", "<b>x</b>"],
	nothing: [undefined, "<i>y</i>"],
};

/** Moves things while somebody writes in one of them. A frame keeps its page where the browser can move it whole. */
const orders = (keeps) => async (page) => {
	const order = () => page.evaluate(() => [list, other].map((x) => [...x.children].map((x) => x.id).join(" ")));
	is(await order(), ["c b a other", "old d"], "the order of the lists");
	const moves = await page.evaluate(() => {
		a.append(document.createElement("iframe"));
		a.lastChild.contentWindow.mine = true;
		field.focus();
		field.setSelectionRange(3, 3);
		return !!list.moveBefore;
	});
	await page.type("#field", "a");
	await says(page, "olda");
	is(await order(), ["a c b other", "old d"], "the order of the lists after that");
	is(await page.evaluate(() => a.lastChild.contentWindow.mine ?? null), keeps(moves) ?? null, "the frame that has moved");
	await page.type("#field", "b");
	await says(page, "oldab");
	is(await page.evaluate(() => [document.activeElement.id, field.nextElementSibling.id, field.selectionStart]), ["field", "title", 5], "the field that has moved while somebody writes");
};

const shown = (t) => ({
	Filled: {
		serve: (site) => gives(site, sets),
		act: async (page) => {
			let n = 0;
			const ask = async (what) => {
				n++;
				await enters(page, what);
				await until(page, `reply ${n}`, (n) => out.textContent.split("|").filter((x) => /^(set|add|first)/.test(x)).length == n, n);
			};
			await ask("set rows.html");
			is(await inside(page), rows, "the list with HTML from the server");
			await page.click("#fresh");
			await says(page, "row list  ok 0 ");
			await page.evaluate(() => (fresh.mine = true));
			await ask("add more.html");
			is(await page.evaluate(() => [fresh.mine, list.children.length, list.lastChild.firstChild.id, globalThis.ran]), [true, 2, "typed", null], "the row that stood there already, and a script");
			await page.evaluate(() => {
				typed.focus();
				typed.setSelectionRange(1, 2);
				typed.mine = true;
			});
			await sleep(400); // WebKit scrolls to a field a moment after it has got the focus
			await page.evaluate(() => {
				document.body.style.paddingBottom = "5000px";
				scrollTo(0, 3000);
			});
			await ask("set typed.html");
			is(await page.evaluate(() => [document.activeElement.id, typed.mine, typed.value, typed.selectionStart, typed.selectionEnd]), ["typed", null, "xyz", 1, 2], "the field that somebody writes in");
			const place = await page.evaluate(() => scrollY);
			// A phone shows the field when its keyboard opens.
			if (!page.phone) ok(place > 2500, `the page has jumped to the field, at ${place}`);
			await page.evaluate(() => typed.setSelectionRange(0, 2));
			await ask("set typed.html");
			is(await page.evaluate(() => [typed.selectionStart, typed.selectionEnd]), [0, 2], "what is selected from the beginning on");
			await ask("set number.html");
			is(await page.evaluate(() => [document.activeElement.id, typed.type]), ["typed", "number"], "a field without a place for the cursor");
			await ask("set typed.html");
			await ask("first note.txt");
			is(await inside(page), `&lt;b&gt;x&lt;/b&gt;<li><input id="typed" value="xyz"></li>`, "a text in front");
			await ask("add nothing");
			is(await inside(page), `&lt;b&gt;x&lt;/b&gt;<li><input id="typed" value="xyz"></li>&lt;i&gt;y&lt;/i&gt;`, "a text at the end");
			await ask("set note.txt");
			is(await inside(page), "&lt;b&gt;x&lt;/b&gt;", "a text in place of all");
			await ask("first rows.html");
			is(await inside(page), rows + "&lt;b&gt;x&lt;/b&gt;", "HTML in front");
			const other = await t.site("conform", { base: "/" });
			other.extra["/rows.html"] = "<b>other</b>";
			other.fault = () => ({ headers: { "Access-Control-Allow-Origin": "*" } });
			await ask(`set ${other.origin}/rows.html`);
			is(await inside(page), "&lt;b&gt;other&lt;/b&gt;", "HTML of another website");
			await ask("set data:text/html,<b>data</b>");
			is(await inside(page), "&lt;b&gt;data&lt;/b&gt;", "HTML in an address");
			// Rows of a table, and parts of a picture, are nothing anywhere else.
			for (const [what, before, tag] of [["<tr><td>1</td></tr>", "<table><tbody id=list></tbody></table>", "TR"], [`<circle r="5"></circle>`, "<svg><g id=list></g></svg>", "circle"]]) {
				sets["part.html"] = [html, what];
				await page.evaluate((before) => (document.getElementById("list").outerHTML = before) && undefined, before);
				await ask("add part.html");
				is(await page.evaluate(() => list.firstChild.tagName), tag, "the HTML " + what);
			}
		},
		shows: "set 200 HTML|press fresh  ok 0 |row list  ok 0 |add 200 HTML|set 422 HTML|set 422 HTML|set 200 HTML|set 422 HTML|first 200 text|add 200 text|set 200 text|first 200 HTML|set 200 text|set 200 text|add 200 HTML|add 200 HTML",
	},
	"Filled, where only policies with a name may write HTML": {
		serve: (site) => {
			if (t.world.program) throw new NotHere("such a page also refuses the scripts that lead a browser without a driver");
			gives(site, sets);
			const { fault } = site;
			site.fault = (entry, headers) => (/\/$/.test(entry.path) ? { headers: { "Content-Security-Policy": strict } } : fault(entry, headers));
		},
		act: async (page) => {
			const refuses = await page.evaluate(() => {
				if (!globalThis.trustedTypes) return "this browser doesn't know Trusted Types";
				try {
					document.createElement("p").innerHTML = "x";
				} catch {
					return "yes";
				}
				return "no";
			});
			ok(refuses != "no", "the browser took HTML from everybody");
			await enters(page, "set rows.html");
			await says(page, "set 200 HTML");
			is(await inside(page), rows, "the list with HTML from the server");
		},
		shows: "set 200 HTML",
	},
	Removed: {
		act: (page) => page.click("#button"),
		shows: "removed",
		check: async (page) => is(await page.evaluate(() => [list.children.length, document.getElementById("button")]), [0, null], "what is left"),
	},
	Ordered: {
		act: orders((moves) => (moves ? true : undefined)),
		shows: "olda|oldab",
	},
	"Ordered, in a browser without moveBefore": {
		scripts: [() => delete Element.prototype.moveBefore],
		act: orders(() => undefined),
		shows: "olda|oldab",
	},
});

/** Adds a style to the page. */
const styled = (site, style) => {
	const { fault } = site;
	site.fault = (entry, headers) => (/\/$/.test(entry.path) ? { change: (body) => Buffer.from(body.toString().replace("<title>", `<style>${style}</style><title>`)) } : fault?.(entry, headers));
};

/** Counts what still watches, and makes the browser tell what it has seen a moment later,
 * together with what was true before. */
const late = [
	() => {
		const Real = IntersectionObserver;
		globalThis.watching = new Set();
		globalThis.IntersectionObserver = class {
			constructor(f) {
				this.real = new Real((list) => setTimeout(() => f([{ isIntersecting: !list[0].isIntersecting }, ...list], this), 100));
			}
			observe(x) {
				watching.add(this);
				this.real.observe(x);
			}
			disconnect() {
				watching.delete(this);
				setTimeout(() => this.real.disconnect(), 500);
			}
		};
	},
];

const seen = {
	Seen: {
		serve: (site) => styled(site, "form { height: 3000px }"),
		act: async (page) => {
			await says(page, "gone title");
			for (const [step, last] of [
				[() => title.scrollIntoView(), "seen title"],
				[() => scrollTo(0, 0), "gone title"],
				[() => title.scrollIntoView(), "seen title"],
				[() => (title.hidden = true), "gone title"],
				[() => (title.hidden = false), "seen title"],
				[() => (title.style.cssText = "height: 0; margin: 0; overflow: hidden; position: absolute; top: -9px"), "gone title"],
				[() => (title.style.top = "9px") && scrollTo(0, 0), "seen title"],
			]) {
				await page.evaluate(step);
				await says(page, last);
			}
		},
		shows: "gone title|seen title|gone title|seen title|gone title|seen title|gone title|seen title",
	},
	"Seen, in a browser that tells it late": {
		serve: (site) => styled(site, "form { height: 3000px }"),
		scripts: late,
		act: async (page) => {
			await says(page, "gone title");
			await page.evaluate(() => title.scrollIntoView());
			await says(page, "seen title");
			await page.evaluate(() => scrollTo(0, 0));
			await says(page, "gone title");
			is(await page.evaluate(() => watching.size), 1, "how many watchers are left");
		},
		shows: "gone title|seen title|gone title",
	},
	Either: {
		serve: (site) => styled(site, "form { height: 3000px }"),
		act: async (page) => {
			await says(page, "either old  ok 0 ");
			await page.evaluate(() => title.scrollIntoView());
		},
		shows: "either old  ok 0 |either title  ok 0 ",
	},
	Both: {
		serve: (site) => styled(site, "form { height: 3000px }"),
		act: async (page) => {
			await says(page, "both title  ok 0 ");
			await page.evaluate(() => title.scrollIntoView());
		},
		shows: "both title  ok 0 |both title  ok 0 ",
	},
	Endless: {
		serve: (site) => {
			gives(site, { rows: (r, _, path) => (/page=11/.test(path) ? r.writeHead(404).end() : r.writeHead(200, { "Content-Type": html }).end("<li>x</li>".repeat(5))) });
			styled(site, "form, svg, video { display: none !important } li { height: 50px }");
		},
		act: async (page, open, site) => {
			const asked = () => site.log.map((e) => /rows\?page=(\d+)/.exec(e.path)?.[1]).filter(Boolean).map(Number);
			// A slow phone takes its time between two pages of rows.
			await eventually("the second page of rows, which comes without scrolling", () => asked().length > 1);
			for (let last = -1; last != asked().length || !last; await sleep(700)) last = asked().length;
			const first = asked().length;
			ok(first > 1 && first < 9, `${first} pages of rows came before somebody had scrolled`);
			await eventually("all rows", async () => {
				await page.evaluate(() => scrollTo(0, 1e6));
				return asked().length > 10;
			});
			is(asked(), [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11], "the pages of rows");
		},
		shows: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10].map((n) => n + " 200|").join("") + "11 404",
	},
};

/** Presses the button that copies, and returns what the clipboard has then. */
const copies = async (page) => {
	await page.click("#button");
	await says(page, "copied");
	await page.focus("#long");
	await page.evaluate(() => long.select());
	await page.keyboard.press("ControlOrMeta+v");
	await until(page, "the text from the clipboard", () => /ä/.test(long.value));
	return page.evaluate(() => long.value);
};
const copied = `a <b>\n"ä" 😀`;
const real = (t) => {
	if (t.world.program) throw new NotHere("a browser without a driver only copies when somebody really presses a button");
};
/** Allows Chromium what it allows every page that somebody looks at. Without its window, it asks for that and gets no answer. */
const allowed = async (page) => {
	if (page.context().grantPermissions && (page.phone || page.context().browser().browserType().name() == "chromium")) await page.context().grantPermissions(["clipboard-write"]);
};

/** Copies what stands in this element, as somebody does it who selects it and presses Ctrl+C, and returns it. */
const copiesByHand = async (page, id) => {
	await page.evaluate((id) => (document.activeElement.blur(), getSelection().selectAllChildren(document.getElementById(id))), id);
	await page.keyboard.press("ControlOrMeta+c");
	await page.evaluate(() => (long.value = ""));
	await page.focus("#long");
	await page.keyboard.press("ControlOrMeta+v");
	await until(page, "what somebody has copied by hand", () => long.value);
	return page.evaluate(() => long.value);
};

const clipboard = (t) => ({
	Copied: {
		act: async (page) => {
			real(t);
			await allowed(page);
			is(await copies(page), copied, "the clipboard");
		},
		shows: "copied",
	},
	"Copied, in a browser that has forgotten the old way": {
		scripts: [() => (Document.prototype.execCommand = () => false)],
		act: async (page) => {
			real(t);
			await allowed(page);
			is(await copies(page), copied, "the clipboard");
		},
		shows: "copied",
	},
	"Copied, without the new way": {
		scripts: [() => Object.defineProperty(navigator, "clipboard", { value: undefined })],
		act: async (page) => {
			real(t);
			// Another script of the page that also listens must not change the text.
			await page.evaluate(() =>
				document.addEventListener("copy", (globalThis.other = (e) => {
					e.clipboardData.setData("text/plain", "other");
					e.preventDefault();
					e.stopPropagation();
				})),
			);
			is(await copies(page), copied, "the clipboard");
			await page.evaluate(() => document.removeEventListener("copy", other));
			is(await copiesByHand(page, "title"), "Title", "the clipboard after somebody has copied something else");
		},
		shows: "copied",
	},
	"Copied, as WebKit does it": {
		// WebKit only copies when something is selected, and that can be neither what the page
		// has forbidden to select nor what stands behind an open dialog.
		serve: (site) => styled(site, "* { -webkit-user-select: none; user-select: none }"),
		scripts: [
			() => {
				Object.defineProperty(navigator, "clipboard", { value: { writeText: () => Promise.reject(Error("no")) } });
				const copy = Document.prototype.execCommand;
				Document.prototype.execCommand = function (what, ...x) {
					const { isCollapsed, anchorNode } = getSelection();
					const at = anchorNode && (anchorNode.closest ? anchorNode : anchorNode.parentElement);
					const can = !isCollapsed && getComputedStyle(at).userSelect != "none" && (!document.querySelector("dialog[open]") || at.closest("dialog[open]"));
					return (what != "copy" || can) && copy.call(this, what, ...x);
				};
			},
		],
		act: async (page) => {
			real(t);
			await page.evaluate(() => {
				const box = document.body.appendChild(document.createElement("dialog"));
				box.append(document.getElementById("buttons"), document.getElementById("form"));
				box.showModal();
			});
			is(await copies(page), copied, "the clipboard");
			is(await page.evaluate(() => document.querySelector("dialog > span")), null, "what is left of the way that WebKit needs");
		},
		shows: "copied",
	},
	"Copied, where the browser refuses": {
		scripts: [
			() => {
				Object.defineProperty(navigator, "clipboard", { value: { writeText: () => Promise.reject(Error("no")) } });
				Document.prototype.execCommand = () => false;
			},
		],
		act: async (page) => {
			await page.evaluate(() => {
				field.focus();
				field.setSelectionRange(1, 2);
				button.click();
			});
			await says(page, "refused");
			is(await page.evaluate(() => [document.activeElement.id, field.selectionStart, field.selectionEnd, document.querySelector("body > span")]), ["field", 1, 2, null], "the focus, and what is left of the attempt");
			await page.evaluate(() => {
				field.blur();
				getSelection().selectAllChildren(title);
				button.click();
			});
			await says(page, "refused|refused");
			is(await page.evaluate(() => String(getSelection())), "Title", "what was selected before");
			await enters(page, "x");
			await says(page, "cancelled");
			await sleep(200);
		},
		shows: "refused|refused|cancelled",
	},
});

/** Keeps the requests for this address, so that the test can answer them bit by bit. */
const keeps = (name) => (site) => {
	site.calls = [];
	gives(site, { [name]: (r, headers) => site.calls.push(Object.assign(r, { asked: headers })) });
};
const call = async (site, n) => {
	await eventually(`request ${n}`, () => site.calls.length >= n);
	return site.calls[n - 1];
};
const plain = { "Content-Type": "text/plain; charset=utf-8" };
const webkit = (t) => /^(webkit|safari)$/.test(t.world.name);

/** Breaks the connection off. WebKit on Linux takes a reply for complete that breaks off between two parts, so there it is one more part of which only the length comes. */
const breaks = (t, r) => {
	if (webkit(t) && process.platform == "linux") r.socket.write("ff\r\n");
	r.destroy();
};

/** Lets a script put the same page in the place of this one, as Turbo does with the next. */
const renews = async (page) => {
	const run = await page.evaluate(() => goweb.dataset.run);
	await page.evaluate(async () => {
		const next = new DOMParser().parseFromString(await (await fetch(location.href)).text(), "text/html");
		const old = [...document.body.childNodes];
		document.body.append(...next.body.childNodes);
		old.forEach((x) => x.remove());
	});
	await until(page, "the page starting anew", (run) => ![run, undefined].includes(document.getElementById("goweb")?.dataset.run), run);
};

/** Follows links that open no page: one to a mail, and one to a file. */
const stays = (page) =>
	page.evaluate(() => {
		for (const [href, download] of [["mailto:ann@shop.example"], ["reply.json", ""]]) {
			const link = document.body.appendChild(Object.assign(document.createElement("a"), { href }));
			if (download != null) link.download = download;
			link.click();
			link.remove();
		}
	});

const streams = (t) => ({
	Streamed: {
		serve: keeps("answer"),
		act: async (page, open, site) => {
			const r = await call(site, 1);
			r.writeHead(200, plain);
			// The browser must not keep the first letter back until it knows more.
			for (const [bytes, text] of [["A", "A"], [Buffer.from("€").subarray(0, 2), "A"], [Buffer.from("€").subarray(2), "A€"], ["\n<b>", "A€\n<b>"]]) {
				r.write(bytes);
				await says(page, "part 200 " + text);
				await sleep(100);
			}
			r.write(Buffer.from("ä").subarray(0, 1));
			await sleep(100);
			r.end();
		},
		shows: "part 200 A|part 200 A€|part 200 A€\n<b>|part 200 A€\n<b>\ufffd|end 200 A€\n<b>\ufffd",
		check: (page, open, site) => is(site.log.filter((e) => /answer$/.test(e.path)).map((e) => [e.method, e.sentType, e.sent]), [["POST", "application/json", `"question"`]], "the request"),
	},
	"Streamed as HTML": {
		serve: keeps("answer"),
		act: async (page, open, site) => {
			const r = await call(site, 1);
			r.writeHead(200, { "Content-Type": html });
			r.write("<li>A <b>bo");
			await says(page, "part 200 <li>A <b>bo");
			is(await inside(page), "<li>A <b>bo</b></li>", "a part of the HTML");
			r.end("ld</b></li>");
			await until(page, "the end", () => /end/.test(out.textContent));
			is(await inside(page), "<li>A <b>bold</b></li>", "all of the HTML");
			await page.evaluate(() => (out.textContent = "end"));
		},
		shows: "end",
	},
	"Streamed, and the connection breaks": {
		serve: keeps("answer"),
		act: async (page, open, site) => {
			const r = await call(site, 1);
			r.writeHead(200, plain).write("A");
			await says(page, "part 200 A");
			breaks(t, r);
		},
		shows: "part 200 A|end failed",
	},
	"Streamed, with nothing in it": {
		serve: (site) => gives(site, { answer: [undefined, undefined, 204] }),
		shows: "end 204 ",
	},
	"Streamed, with an error": {
		serve: (site) => gives(site, { answer: ["text/plain", "too many questions", 429] }),
		shows: "end failed 429 too many questions",
	},
	"Streamed, until somebody has enough": {
		serve: keeps("answer"),
		act: async (page, open, site) => {
			const r = await call(site, 1);
			r.writeHead(200, plain).write("A");
			await says(page, "part 200 A");
			await page.click("#button");
			await eventually("the server hearing of it", () => r.destroyed);
			await sleep(200);
		},
		shows: "part 200 A",
	},
	"Streamed, until somebody leaves": {
		serve: keeps("answer"),
		act: async (page, open, site) => {
			const first = await call(site, 1);
			first.writeHead(200, plain).write("A");
			await says(page, "part 200 A");
			await renews(page);
			await eventually("the server hearing of it", () => first.destroyed);
			const second = await call(site, 2);
			second.writeHead(200, plain).write("B");
			await says(page, "part 200 B");
			await page.goto(site.url + "parts/Elements/");
			await eventually("the server hearing of it", () => second.destroyed);
			await until(page, "opening the page", () => globalThis.gowebSteps?.length > 0);
			// This time, somebody leaves before anything has come.
			await page.goto(site.url + "parts/Streamed/");
			const third = await call(site, 3);
			await page.goto(site.url + "parts/Elements/");
			await eventually("the server hearing of it", () => third.destroyed);
			await page.goto(site.url + "parts/Streamed/");
			(await call(site, 4)).writeHead(200, plain).end("C");
			await says(page, "end 200 C");
		},
		shows: "part 200 C|end 200 C",
	},
	"Streamed, while somebody follows links to a mail and a file": {
		serve: keeps("answer"),
		act: async (page, open, site) => {
			const r = await call(site, 1);
			r.writeHead(200, plain).write("A");
			await says(page, "part 200 A");
			await stays(page);
			await sleep(500);
			r.end("B");
		},
		shows: "part 200 A|part 200 AB|end 200 AB",
	},
	Patient: {
		serve: keeps("answer"),
		act: async (page, open, site) => {
			const r = await call(site, 1);
			r.writeHead(200, plain);
			for (const text of ["1", "2", "3", "4", "5"]) {
				r.write(text);
				await sleep(800); // all of them take longer than the page waits for one
			}
			await until(page, "the end", () => /end/.test(out.textContent));
			// Some parts can come together.
			await page.evaluate(() => (out.textContent = out.textContent.split("|").slice(-2).join("|")));
		},
		shows: "part 200 12345|end failed",
	},
});

const events = { "Content-Type": "text/event-stream", "X-Kind": "price" };

/** Lets the page's clock run as fast as the test wants, and says that nobody sees the
 * page. */
const clock = () => {
	const now = Date.now;
	let [at, shown, speed] = [now(), now(), 1];
	Date.now = () => Math.round(shown + (now() - at) * speed);
	for (const name of ["setTimeout", "setInterval"]) {
		const set = globalThis[name];
		globalThis[name] = (f, ms, ...x) => {
			// Safari's driver waits, too, but never for a part of a millisecond.
			if (name == "setTimeout" && ms % 1) pauses.push(ms);
			return set(f, ms / speed, ...x);
		};
	}
	globalThis.hurry = (n, ahead = 0) => {
		[shown, at, speed] = [Date.now() + ahead, now(), n];
		globalThis.pauses = [];
	};
	hurry(1);
	let away = false;
	Object.defineProperty(document, "hidden", { get: () => away });
	globalThis.leave = (x) => {
		away = x;
		document.dispatchEvent(new Event("visibilitychange", { bubbles: true }));
	};
};

/** A service worker that keeps every answer and gives it out again, as many websites have it. */
const keeper = `addEventListener("fetch", (event) => {
	const { request } = event;
	// Without an answer, Firefox takes the worker away from the page.
	if (request.mode == "navigate") return event.respondWith(fetch(request));
	event.respondWith(caches.match(request).then(async (old) => {
		if (old) return old;
		const answer = await fetch(request), copy = answer.clone();
		event.waitUntil(caches.open("v1").then((cache) => cache.put(request, copy)));
		return answer;
	}));
});`;

/** Opens the page once more, now with that worker. */
const working = async (page) => {
	await page.evaluate(async () => {
		await navigator.serviceWorker.register("/worker.js");
		const { active } = await navigator.serviceWorker.ready;
		while (active.state != "activated") await new Promise((yes) => setTimeout(yes, 20));
	});
	await page.goto(await page.url());
	await until(page, "the page with its worker", () => navigator.serviceWorker.controller && globalThis.gowebSteps?.length > 0);
};

/** The ID of an event. WebKit writes such letters of a header in UTF-8, although each is a byte. */
const sign = (t) => (webkit(t) ? "7 a" : "7 ä");

const news = (t) => ({
	News: {
		scripts: [clock],
		serve: keeps("news"),
		act: async (page, open, site) => {
			let r = await call(site, 1);
			is([r.asked.accept, r.asked["last-event-id"]], ["text/event-stream", undefined], "the headers of the request");
			r.writeHead(200, events);
			for (const [parts, last] of [
				[["data: one\n\n"], "() 200 one"],
				[["event: price\r\nda", "ta: 5\r", "\n\r", "\n"], "(price) 200 5"],
				[[": still here\n\n", "data\n\n"], "() 200 "],
				[["data: first\r", "\ndata: second\r\n\r\n"], "() 200 first\nsecond"],
				[["data: a\ndata:b\ndata:  c\ndata\nnonsense: x\nid: " + sign(t) + "\n\n"], "() 200 a\nb\n c\n"],
				[["event: html price\ndata: <b>6</b>\n\n"], "(html price) 200 <b>6</b>"],
				[["event: rows.html\rdata: <li>new</li>\r\r"], "(rows.html) 200 <li>new</li>"],
				[["id: 9\0\nevent: other\n\ndata: €\n\n"], "() 200 €"],
			]) {
				for (const part of parts) {
					r.write(part);
					await sleep(60);
				}
				await says(page, last);
			}
			is(await inside(page), `<li id="old">old</li><li>new</li>`, "HTML among the news");
			is(site.calls.length, 1, "connections, although the page has asked twice");

			// An event without its end is none, and the page tells the server which one was the last.
			await page.evaluate(() => hurry(10));
			r.write("id: 8\ndata: unfinished\n");
			await sleep(100);
			r.destroy();
			r = await call(site, 2);
			is(Buffer.from(r.asked["last-event-id"], "latin1").toString(), sign(t), "the last event that the page has got");
			r.writeHead(200, events);
			r.end("retry: 20000\nid\n\n");
			const ended = performance.now();
			r = await call(site, 3);
			ok(performance.now() - ended > 900, `the page came back after ${Math.round(performance.now() - ended)} ms, although the server wanted at least 1000`);
			is(r.asked["last-event-id"], undefined, "the last event after an empty one");

			// The page only hears of a problem once, and not when it ends.
			const before = site.calls.length;
			let broken = [429, "busy"];
			site.fault = ({ path }, headers) =>
				/news$/.test(path) ? { live: (r) => (broken == "lost" ? r.destroy() : broken ? r.writeHead(broken[0], broken[2] || plain).end(broken[1]) : site.calls.push(Object.assign(r, { asked: headers }))) } : {};
			const tries = () => site.log.filter((e) => /news$/.test(e.path)).length;
			const more = async (n) => {
				const now = tries();
				await eventually(`${n} more attempts`, () => tries() >= now + n);
			};
			r.writeHead(200, events);
			r.end("retry: 100\n\n");
			await more(3);
			await says(page, "() failed 429 busy");
			broken = "lost";
			await more(2);
			await says(page, "() failed");
			broken = [200, "<p>Log in", { "Content-Type": html }];
			await more(2);
			await says(page, "() failed 200 these are no events, because Content-Type is " + html);
			broken = undefined;
			r = await call(site, before + 1);
			r.writeHead(200, events).write("data: back\n\n");
			await says(page, "() 200 back");

			// Somebody has enough, and comes back.
			await page.click("#button");
			await eventually("the server hearing of it", () => r.destroyed);
			await sleep(500);
			is(site.calls.length, before + 1, "connections after the end");
			await page.click("#button");
			r = await call(site, before + 2);
			r.writeHead(200, events).write("data: again\n\n");
			await says(page, "() 200 again");

			// The server has enough.
			broken = [204];
			const last = tries();
			r.end();
			await more(1);
			await sleep(1000);
			is(tries(), last + 1, "attempts after the server has said that this is the end");
			broken = undefined;
			await page.click("#button");
			r = await call(site, before + 3);
			r.writeHead(200, events).write("data: once more\n\n");
			await says(page, "() 200 once more");
			// Now page code has enough, and something comes in the same moment.
			r.write("data: the end\n\ndata: too late\n\n");
			await eventually("the server hearing of it", () => r.destroyed);
		},
		shows: [
			..."() 200 one|(price) 200 5|() 200 |() 200 first\nsecond|() 200 a\nb\n c\n|(html price) 200 <b>6</b>|(rows.html) 200 <li>new</li>|() 200 €".split("|"),
			"() failed 429 busy",
			"() failed",
			"() failed 200 these are no events, because Content-Type is " + html,
			..."() 200 back|() 200 again|() 200 once more|() 200 the end".split("|"),
		].join("|"),
	},
	"News, when nobody sees the page": {
		scripts: [clock],
		serve: keeps("news"),
		act: async (page, open, site) => {
			const says200 = async (n, what) => {
				const r = await call(site, n);
				r.writeHead(200, events).write(`data: ${what}\n\n`);
				await says(page, "() 200 " + what);
				return r;
			};
			const ends = async (r, n) => {
				await eventually("the server hearing of it", () => r.destroyed);
				await sleep(500);
				is(site.calls.length, n, "connections, while nobody needs one");
			};
			await page.evaluate(() => hurry(10));
			let r = await says200(1, "first");
			await page.evaluate(() => {
				leave(true);
				dispatchEvent(new Event("online"));
			});
			await ends(r, 1);
			await page.evaluate(() => leave(false));
			r = await says200(2, "seen again");
			// A browser can keep a page for Back, and then nobody runs its timers.
			await page.evaluate(() => dispatchEvent(new PageTransitionEvent("pagehide", { persisted: true })) && undefined);
			await ends(r, 2);
			await page.evaluate(() => dispatchEvent(new PageTransitionEvent("pageshow", { persisted: true })) && undefined);
			r = await says200(3, "back again");
			await page.evaluate(() => dispatchEvent(new Event("online")) && undefined);
			await eventually("the end of the old connection", () => r.destroyed);
			r = await says200(4, "in another network");
			await page.evaluate(() => hurry(10, 200000));
			// The timer that looks at the clock still has its old speed.
			await eventually("the end of the old connection", () => r.destroyed);
			r = await says200(5, "after a night");
			await sleep(300);
			is(site.calls.length, 5, "connections");
		},
		shows: "() 200 first|() 200 seen again|() 200 back again|() 200 in another network|() 200 after a night",
		// A page that has stopped needs no news.
		check: async (page, open, site) => {
			const r = site.calls.pop();
			await page.evaluate(() => out.remove());
			r.write("data: 1\n\n");
			await until(page, "the end of the page", () => !document.getElementById("goweb-stopped").hidden);
			r.write("data: 2\n\n");
			await eventually("the end of the connection", () => r.destroyed);
			await sleep(500);
			is(site.calls.length, 4, "connections that others didn't have");
		},
	},
	"News, after Back": {
		serve: keeps("news"),
		act: async (page, open, site) => {
			const r = await call(site, 1);
			r.writeHead(200, events).write("data: before\n\n");
			await says(page, "() 200 before");
			await stays(page);
			await sleep(300);
			r.write("data: still\n\n");
			await says(page, "() 200 still");
			await page.goto(site.url + "parts/Elements/");
			await eventually("the server hearing of it", () => r.destroyed);
			await until(page, "opening the page", () => globalThis.gowebSteps?.length > 0);
			await page.goBack();
			(await call(site, 2)).writeHead(200, events).write("data: after\n\n");
			await says(page, "() 200 after");
			t.notes.kept = await page.evaluate(() => out.textContent.includes("before"));
			// Some browsers keep the page, and others load it again.
			await page.evaluate(() => (out.textContent = "after"));
		},
		shows: "after",
	},
	"News, which a service worker keeps": {
		serve: (site) => {
			site.extra["/worker.js"] = keeper;
			keeps("news")(site);
		},
		act: async (page, open, site) => {
			(await call(site, 1)).writeHead(200, events).write("data: without it\n\n");
			await says(page, "() 200 without it");
			await working(page);
			(await call(site, 2)).writeHead(200, { ...events, Date: new Date(Date.now() - 3600000).toUTCString() }).end("retry: 300\ndata: old\n\n");
			for (const [n, what] of [[3, "new"], [4, "newer"]]) {
				(await call(site, n)).writeHead(200, events).end(`data: ${what}\n\n`);
				await says(page, "() 200 " + what);
			}
			const again = await call(site, 5);
			// The worker gives this page the old answer from an hour ago. So the page asks once more.
			await page.reload();
			again.writeHead(200, events).end();
			(await call(site, 6)).writeHead(200, events).write("data: another visit\n\n");
			await says(page, "() 200 another visit");
			const asked = site.log.filter((e) => /news/.test(e.path)).map((e) => e.path.replace(/.*news/, ""));
			ok(!asked[0] && !asked[1] && asked.slice(2).every((x, i) => /^\?retry=\d+$/.test(x) && x != asked[i + 1]) && asked.length == 6, "the page asked for news and these: " + asked);
		},
		shows: "() 200 another visit",
	},
	"News, when the server says nothing any more": {
		scripts: [clock],
		serve: keeps("news"),
		act: async (page, open, site) => {
			await call(site, 1);
			// The page asks anew once its clock runs faster.
			await page.evaluate(() => hurry(10));
			await page.click("#button");
			await page.click("#button");
			let r = await call(site, 2);
			r.writeHead(200, events);
			r.write("data: 1\n\n");
			for (let i = 0; i < 4; i++) {
				r.write("id: 1\n\n");
				await sleep(50);
			}
			await sleep(1500);
			is(site.calls.length, 2, "connections to a server that never says that it is there");
			// The longest time between two of these counts.
			for (const ms of [800, 800, 20, 1500]) {
				r.write(":\n\n");
				await sleep(ms);
			}
			is(site.calls.length, 2, "connections to a server that has just said that it is there");
			r = await call(site, 3);
			r.writeHead(200, events).write("data: 2\n\n:\n\n");
			await says(page, "() 200 2");
			r.write(":\n\n");
			await sleep(2500);
			is(site.calls.length, 3, "connections to a server that has said it twice");
		},
		shows: "() 200 1|() 200 2",
		// It doesn't ask again for a page that has stopped.
		check: async (page, open, site) => {
			await page.evaluate(() => out.remove());
			site.calls[2].write("data: 3\n\n");
			await until(page, "the end of the page", () => !document.getElementById("goweb-stopped").hidden);
			site.calls[2].end();
			await sleep(800);
			is(site.calls.length, 3, "connections after the end of the page");
		},
	},
	"News, and nothing after the end": {
		scripts: [clock],
		serve: keeps("news"),
		act: async (page, open, site) => {
			await call(site, 1);
			// The page asks anew once its clock runs faster.
			await page.evaluate(() => hurry(10));
			await page.click("#button");
			await page.click("#button");
			let r = await call(site, 2);
			r.writeHead(200, events).write("data: 1\n\n");
			for (let i = 0; i < 3; i++) {
				r.write(":\n\n");
				await sleep(300);
			}
			r.end("retry: 200000\n\n");
			await sleep(2500);
			is(site.calls.length, 2, "connections, while the server wants none");
			await page.evaluate(() => dispatchEvent(new Event("online")) && undefined);
			r = await call(site, 3);
			r.writeHead(200, events).write("data: the end\n\n");
			await eventually("the server hearing of the end", () => r.destroyed);
			await page.evaluate(() => {
				hurry(10, 200000);
				leave(true);
				leave(false);
				for (const x of [new Event("online"), new PageTransitionEvent("pageshow", { persisted: true })]) dispatchEvent(x);
			});
			await sleep(1000);
			is(site.calls.length, 3, "connections after the end");
		},
		shows: "() 200 1|() 200 the end",
		// A page that stops because it hears of a failure doesn't ask again either.
		check: async (page, open, site) => {
			await page.evaluate(() => out.remove());
			await page.click("#button");
			(await call(site, 4)).writeHead(503, { "Content-Type": "text/plain" }).end("busy");
			await until(page, "the end of the page", () => !document.getElementById("goweb-stopped").hidden);
			await sleep(800);
			is(site.calls.length, 4, "connections after the end of the page");
		},
	},
	"News, and the same failure twice": {
		scripts: [clock],
		serve: keeps("news"),
		act: async (page, open, site) => {
			await call(site, 1);
			// The page asks anew once its clock runs faster.
			await page.evaluate(() => hurry(50));
			await page.click("#button");
			await page.click("#button");
			let n = 1;
			const answers = async (status, type, text) => (await call(site, ++n)).writeHead(status, { "Content-Type": type }).end(text);
			for (let i = 0; i < 8; i++) await answers(503, "text/plain", "busy");
			await answers(200, "Text/Event-Stream; Charset=UTF-8", "retry: soon\ndata: 1\n\n");
			await answers(503, "text/plain", "busy");
			const r = await call(site, ++n);
			const before = await page.evaluate(() => globalThis.pauses);
			// The page takes a break of two minutes for sleep, so its clock must not run too fast.
			await page.evaluate(() => hurry(30));
			r.writeHead(200, events).write("retry: 99999999999\ndata: 2\n\n");
			await sleep(4500);
			is(site.calls.length, n, "connections to a server that has nothing to say");
			r.end();
			await until(page, "the last pause", () => pauses.length == 1);
			// It waits longer each time, for half a minute at most, and begins anew once it has
			// worked. A browser can't wait for more than 24 days.
			const pauses = [...before, ...(await page.evaluate(() => globalThis.pauses))].map((ms) => ms / 1000);
			const about = [1, 2, 4, 8, 16, 30, 30, 30, 1, 1, 1000000];
			ok(pauses.length == about.length && pauses.every((s, i) => s >= about[i] / 2 && s <= about[i] * 1.5), `the pauses between the attempts are ${pauses} seconds`);
		},
		shows: "() failed 503 busy|() 200 1|() failed 503 busy|() 200 2",
	},
	"News from two addresses": {
		serve: keeps("news"),
		act: async (page, open, site) => {
			const first = await call(site, 1);
			first.writeHead(200, events).write("data: 1\n\n");
			await says(page, "() 200 1");
			await enters(page, "news?city=2");
			const second = await call(site, 2);
			second.writeHead(200, events).write("data: 2\n\n");
			await says(page, "() 200 2");
			first.write("data: 3\n\n");
			await says(page, "() 200 3");
			await page.click("#button");
			await eventually("the end of both", () => first.destroyed && second.destroyed);
		},
		shows: "() 200 1|() 200 2|() 200 3",
	},
	"News from another website": {
		scripts: [clock],
		serve: keeps("news"),
		act: async (page, open, site) => {
			(await call(site, 1)).writeHead(204).end();
			await page.evaluate(() => hurry(10));
			const other = await t.site("conform", { base: "/" });
			keeps("news")(other);
			await enters(page, other.origin + "/news");
			const headers = { ...events, "Access-Control-Allow-Origin": "*" };
			let r = await call(other, 1);
			r.writeHead(200, headers).write("id: 5\nevent: rows.html\ndata: <b>other</b>\n\n");
			await says(page, "(rows.html) 200 <b>other</b>");
			is(await inside(page), `<li id="old">old</li>`, "the list, which has no HTML of another website");
			r.destroy();
			r = await call(other, 2);
			// That website would first have to allow this header.
			is([r.asked["last-event-id"], other.log.map((e) => e.method)], [undefined, ["GET", "GET"]], "what the other website gets");
			r.writeHead(200, headers).write("data: again\n\n");
			await says(page, "() 200 again");
			is(site.log.filter((e) => /news$/.test(e.path)).length, 1, "requests to this website after its 204");
		},
		shows: "(rows.html) 200 <b>other</b>|() 200 again",
	},
	Always: {
		scripts: [clock],
		serve: keeps("news"),
		act: async (page, open, site) => {
			const r = await call(site, 1);
			r.writeHead(200, events).write("data: 1\n\n");
			await says(page, "() 200 1 news /parts/Always/news price");
			await page.evaluate(() => leave(true));
			await sleep(300);
			r.write("data: 2\n\n");
			await says(page, "() 200 2 news /parts/Always/news price");
			is(site.calls.length, 1, "connections");
		},
		shows: "() 200 1 news /parts/Always/news price|() 200 2 news /parts/Always/news price",
		check: async (page, open, site) => {
			await renews(page);
			await eventually("the end of the old page's connection", () => site.calls[0].destroyed);
			(await call(site, 2)).writeHead(200, events).write("data: 3\n\n");
			await says(page, "() 200 3 news /parts/Always/news price");
			is(site.calls.length, 2, "connections");
		},
	},
});

/** Answers each request in turn, and lets the others wait. */
const turns = (...list) => (r) => list.shift()?.(r);
const sends = (...parts) => (r) => {
	r.writeHead(200, events);
	r.flushHeaders();
	for (const part of parts) r.write(part);
};

const hints = async (t) => {
	const site = await t.site("conform", { base: "/" });
	const letters = "All of it. ".repeat(30);
	gives(site, {
		"rows.txt": ["text/plain", `<li id="a">A</li>`],
		"rows.html": [html, `<li id="a">A</li>`],
		"login.html": [html, "<!doctype html><title>Log in</title>"],
		"script.html": [html, `<li><script>x()</script><script type="application/json">{}</script></li>`],
		"late.txt": (r) => setTimeout(() => r.writeHead(200, plain).end(letters), 1200),
		"short.txt": (r) => setTimeout(() => r.writeHead(200, plain).end("yes"), 1200),
		"parts.txt": (r) => r.writeHead(200, plain).write(letters) && setTimeout(() => r.end(letters), 1200),
		strange: sends("event: rows.html\ndata: <li>\n  new\n</li>\n\n"),
		dataless: sends("event: ping\n\n"),
		unended: sends("data: 1\n"),
		once: (r) => r.writeHead(200, events).end("data: 1\n\n"),
		rarely: (r) => r.writeHead(200, events).end("retry: 1000\ndata: 1\n\n"),
		quiet: () => {},
		silent: () => {},
		none: (r) => r.writeHead(204).end(),
		busy: (r) => r.writeHead(503, plain).end("busy"),
		lost: turns((r) => r.writeHead(200, events).end("data: 1\n\n"), sends()),
		known: turns((r) => r.writeHead(200, events).end("id: 1\ndata: 1\n\n"), sends(":\n\n")),
		right: turns((r) => r.writeHead(200, events).end("data: 1\n\n"), sends(": hello\r\n\r\nevent: x\r\ndata\r\n\r\n", "retry: 100\n\n")),
	});
	const page = await (await t.profile({ record: true, scripts: [clock] })).newPage();
	await page.goto(site.url + "parts/Unheard/");
	await until(page, "the hints", () => performance.getEntriesByType("resource").some(({ name }) => name.includes("hints")));
	const flush = "http.NewResponseController(w).Flush()";
	const asked = (name, text) => `${text}. The action ${name} asked for this`;
	const text = 'as a text, because the reply isn\'t HTML from this website. Its handler has to say so: w.Header().Set("Content-Type", "text/html; charset=utf-8")';
	for (const [what, ...want] of [
		["set rows.txt", asked("set", `SetHTML("list") shows "<li id=\\"a\\">A</li>" ${text}`)],
		["set login.html", asked("set", 'SetHTML("list") got a whole page, and not a part of one. If the server has sent the browser on to another page, such as a login, Address in the web.Event says so')],
		["set rows.html"],
		["more rows.html", asked("more", 'AddHTML("list"): two elements in there have the id "a" now, and page code only finds the first one. Perhaps the same rows have come twice')],
		["set script.html", asked("set", 'SetHTML("list"): browsers don\'t run a <script> that comes into a page this way')],
		["whole late.txt", `Stream("whole"): all of the reply came at once after N seconds. The handler has to call ${flush} after each part, and a service in front of the server may hold it back`],
		["whole short.txt"],
		["whole parts.txt"],
		["news strange", 'Listen("news", "strange"): nobody gets the line "  new", because it begins with neither data: nor event:. Each line of a text needs data: in front of it'],
		["set rows.txt", asked("set", `SetHTML("list") shows "<li id=\\"a\\">A</li>" ${text}, and the name of an event for Listen has to end with "html"`)],
		["news dataless", 'Listen("news", "dataless"): nobody hears of the event that begins with "event: ping", because it has no line with data:. That line can be empty'],
		["always unended", 'ListenAlways("news", "unended"): the server has sent "data: 1\\n" without an empty line behind it, so the page still waits for the rest of this event. Each one ends with two line breaks: \\n\\n'],
		["news once", 'Listen("news", "once"): the server ends each connection at once, so this page asks again every second. Its handler has to go on until r.Context() is done'],
		["news rarely"],
		["news quiet, stop"],
		["news silent", `Listen("news", "silent"): nothing has come from the server for 5 seconds. Its handler has to call ${flush} after what it writes, as pages.Tell does. If it does, something in front of the server keeps answers back. If there was nothing to write yet, all is well`],
		["news none"],
		["news busy"],
		["news lost", 'Listen("news", "lost"): the page was away for a moment, and the server has sent nothing since. What it sent in between is lost, so let it begin each connection with what the page should show now'],
		["news known"],
		["news right"],
		["end 12345678"],
		["end 1234567890123", 'the action end asks WhenVisible("end", "words") again and again, because the element can still be seen. Ask when the new rows are there'],
	]) {
		await page.evaluate((what) => {
			// On a slow computer, an answer can take longer than a page with a fast clock waits for it.
			hurry(/^news (?!silent|quiet)/.test(what) ? 1 : /^end/.test(what) ? 10 : 2);
			for (words.value of ["stop", ...what.split(", ")]) words.dispatchEvent(new Event("change", { bubbles: true }));
		}, what);
		if (want.length) await until(page, "a hint after " + what, () => qa.problems.length > 0);
		// Then there is time for one that shouldn't come.
		await sleep(want.length ? 300 : /^whole/.test(what) ? 1600 : /^news quiet/.test(what) ? 2800 : /^news/.test(what) ? 6000 : 800);
		is(await page.evaluate(() => qa.problems.splice(0).map((x) => x.replace(/at once after \d+ /, "at once after N "))), want.map((x) => "goweb: " + x), "hints after " + what);
	}
	await t.replay(t.save("unheard", { page: "Unheard", steps: await page.evaluate(() => gowebSteps) }));

	// Service workers: one that keeps everything, and the same one after somebody has read this.
	const line = 'if (event.request.cache == "no-store") return';
	const about = 'goweb: Listen("news", "news"): the service worker /worker.js keeps these news, and gives them out later as if they were new. When it hears of "fetch", it has to leave them alone: ' + line;
	for (const [worker, want] of [[keeper, [about]], [keeper.replace("{", "{ " + line + ";"), []]]) {
		const site = await t.site("conform", { base: "/" });
		site.extra["/worker.js"] = worker;
		keeps("news")(site);
		const page = await (await t.profile({ record: true })).newPage();
		await page.goto(site.url + "parts/Unheard/");
		await working(page);
		await until(page, "the hints", () => performance.getEntriesByType("resource").some(({ name }) => name.includes("hints")));
		await page.evaluate(() => {
			words.value = "news news";
			words.dispatchEvent(new Event("change", { bubbles: true }));
		});
		(await call(site, 1)).writeHead(200, events).end("retry: 300\ndata: old\n\n");
		(await call(site, 2)).writeHead(200, events).write("data: new\n\n");
		await until(page, "the news", () => JSON.stringify(gowebSteps).includes('"new"'));
		// The hint first asks the browser what the worker keeps.
		if (want.length) await until(page, "a hint about the worker", () => qa.problems.length > 0);
		else await sleep(300);
		is(await page.evaluate(() => qa.problems), want, "hints about a worker");
	}
};

export default [
	{
		id: "html",
		area: "Correctness",
		name: "HTML from the server, taking things out of the page and putting them in order, with the same steps as native Go",
		run: (t) => compare(t, shown(t)),
	},
	{
		id: "seen",
		area: "Correctness",
		name: "Page code hears when something comes into view and when it goes, and a list gets its next rows at its end, with the same steps as native Go",
		run: (t) => compare(t, seen),
	},
	{
		id: "clipboard",
		area: "Correctness",
		name: "A button puts a text on the clipboard, in the new way and in the old one, with the same steps as native Go",
		run: (t) => compare(t, clipboard(t)),
	},
	{
		id: "stream",
		area: "Correctness",
		name: "A reply that comes in parts shows while it comes, with the same steps as native Go",
		run: (t) => compare(t, streams(t)),
	},
	{
		id: "news",
		area: "Correctness",
		name: "News that the server sends by itself arrive, also after the connection was lost, with the same steps as native Go",
		run: (t) => compare(t, news(t)),
	},
	{
		id: "unheard",
		area: "Correctness",
		name: "On the computer of whoever makes a page, the console names usual mistakes with HTML from the server, with news and with long lists",
		run: hints,
	},
];
