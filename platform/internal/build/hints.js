// Names usual mistakes in the browser's console, on the computer of whoever makes
// the page. Browsers say nothing about them, and the page just doesn't do what it
// should. The adapter of package web loads this file at addresses such as localhost,
// and nowhere else. It only looks, and changes nothing.
//
// page is what the module of the page gives to the adapter, see web.js: actions is
// the table of its actions, list is there if page code looks at the files of an
// event, and opens if Open looks at the page's address. steps has the name of each
// action that has run, and what it asked for. The adapter goes on putting more of
// them there.
export default (page, steps) => {
	const { actions } = page;
	const said = new Set();
	const say = (text) => {
		if (said.has(text)) return;
		said.add(text);
		console.warn("goweb: " + text);
	};
	const find = (id) => document.getElementById(id);
	const quote = (text) => JSON.stringify(text.length > 60 ? text.slice(0, 60) + "..." : text);
	const field = /^(input|textarea|select)$/;
	const button = /^(submit|image|reset|button)$/;

	// Another script can put the next page into this document.
	const run = find("goweb")?.dataset.run;
	const here = () => find("goweb")?.dataset.run == run;

	// once says of each id of the page whether it stands there twice. Those that
	// page code gives to new elements can't.
	const known = new Set();
	const once = (id) => {
		if (known.has(id)) return;
		known.add(id);
		if (document.querySelectorAll(`[id="${CSS.escape(id)}"]`).length > 1) say(`two elements have the id ${quote(id)}. Page code only finds the first one`);
	};

	// waits says whether an action listens for an event of an element, or of all.
	const waits = (on, id) => actions.some((a) => a[2] == on && (a[3] == id || !a[3]));

	// never says why an event can't come from an element, or from what stands in it.
	const chosen = "a[href],area[href],button,input,select,textarea,summary,iframe,audio[controls],video[controls],[tabindex],[contenteditable]";
	const never = (on, x) => {
		const has = (what) => x.matches(what) || x.querySelector(what);
		if (/^key/.test(on) && !has(chosen)) return 'it can\'t have the focus. Give it tabindex="0"';
		if (/^drag(start|end)?$/.test(on) && !has('[draggable="true"],a[href],img')) return 'nobody can drag it. Give it draggable="true"';
		if (/^(input|change)$/.test(on) && !has("input,select,textarea,[contenteditable]")) return "it has no field";
		if (/^(focus|blur)$/.test(on) && !x.matches(chosen)) return "it can't have the focus itself. focusin and focusout also come from what stands in it";
		if (/^(before)?toggle$/.test(on) && !x.matches("details,dialog,[popover]")) return "only <details>, <dialog> and elements with the attribute popover send it";
		if (on == "close" && !x.matches("dialog")) return "only <dialog> sends it";
		const { overflowX, overflowY } = getComputedStyle(x);
		if (on == "scroll" && !/auto|scroll|hidden/.test(overflowX + overflowY)) return "the page is scrolled, and not this element. Without ID, the action hears of the page";
	};

	// follows says what else a click on a link does.
	const follows = (name, id, x, is) => {
		const link = x.closest("a[href],area[href]");
		if (is & 8 && x.querySelector("input[type=checkbox],input[type=radio],input[type=file],summary")) return `with Prevent, the action ${name} also switches off the boxes in the element ${quote(id)}. Give it the ID of the link or button that is meant`;
		if (!link) return;
		if (is & 8) {
			if (globalThis.htmx && link.closest("[hx-boost]")?.getAttribute("hx-boost") == "true") return `HTMX follows the link ${quote(id)}, too. Give it hx-boost="false"`;
			return;
		}
		const to = link.getAttribute("href");
		const keeps = `If it shouldn't, give the action ${name} Prevent: true`;
		if (to == "#") return `a click on the link ${quote(id)} also takes people to the top of the page. ${keeps}`;
		if (to[0] != "#" && /^(_self)?$/i.test(link.target) && !link.hasAttribute("download") && /^https?:$/.test(link.protocol)) return `a click on the link ${quote(id)} also opens its address, so the browser leaves this page. ${keeps}`;
	};

	// listeners looks at the elements that actions listen on. They can come later, and
	// so can what stands in them.
	const seen = new Set();
	const listeners = () => {
		for (const [name, , on, id, , is] of actions) {
			const x = on && id && !seen.has(name) && find(id);
			if (!x) continue;
			const why = !(is & 1) && never(on, x);
			if (why && !x.firstChild && /^(key|drag|input|change)/.test(on)) continue;
			seen.add(name);
			once(id);
			if (why) say(`the event ${on} never comes from the element ${quote(id)}, because ${why}`);
			if (on == "pointerdown" && waits("pointermove", id) && /^(auto|manipulation)$/.test(getComputedStyle(x).touchAction)) say(`a finger on the element ${quote(id)} scrolls the page, and then no more pointermove comes. The style touch-action: none keeps the page where it is`);
			if (on == "mousedown" && waits("mousemove", id)) say("no mousemove comes from a finger that moves. pointerdown, pointermove and pointerup come from a mouse, a finger and a pen");
			// The adapter stops the page if the element was there from the start.
			if (is & 1 && x.localName != "form") say(`the element ${quote(id)} isn't a form, and the action ${name} needs one`);
			else if (is & 1) {
				for (const y of document.querySelectorAll("input,textarea,select")) {
					if (y.form != x || y.name || button.test(y.type) || y.readOnly || y.disabled) continue;
					if (["input", "change", "click"].some((on) => waits(on, y.id))) continue;
					say(`a field in the form ${quote(id)} has no name, so page code doesn't get its value: ${y.cloneNode().outerHTML.slice(0, 200)}`);
				}
				if (globalThis.htmx && x.closest("[hx-boost]")?.getAttribute("hx-boost") == "true") say(`HTMX sends the form ${quote(id)}, too. Give it hx-boost="false"`);
			} else if (on == "click" && x.form && /^(submit|image)$/.test(x.type)) {
				const form = x.form.getAttribute("id");
				const also = `the button ${quote(id)} also sends the form that it stands in`;
				if (form && waits("submit", form)) say(`${also}. If it shouldn't, give it type="button"`);
				else say(`${also}, and the browser loads another page then. If page code should have the form, wait for it with On: "submit" and Form in place of the click. If it shouldn't be sent, give the button type="button"`);
			} else if (on == "click") {
				const also = follows(name, id, x, is);
				if (also) say(also);
			}
		}
		for (const [name, , , id, , is] of globalThis.htmx ? actions : []) {
			const x = is & 16 && (id ? find(id) : document);
			const links = x ? [x, ...x.querySelectorAll("a[href]")] : [];
			if (links.some((x) => x.closest?.("a[href]")?.closest("[hx-boost]")?.getAttribute("hx-boost") == "true")) say(`HTMX also follows the links that the action ${name} answers. Give them hx-boost="false"`);
		}
	};

	// The checks for what page code asks for, once the browser has done it.
	const checks = {
		text: (e, x) => {
			if (/^(input|textarea|select|img|video|audio|canvas|iframe|progress|meter|br|hr)$/.test(x.localName)) return `SetText(${quote(e.ID)}) shows nothing in an element <${x.localName}>` + (field.test(x.localName) ? ". SetValue writes into a field" : "");
		},
		empty: (e, x) => {
			if (/^(input|textarea)$/.test(x.localName)) return `Empty(${quote(e.ID)}) takes away what stands inside of an element, and leaves a field as it is. SetValue(${quote(e.ID)}, "") empties it`;
		},
		value: (e, x) => {
			const asked = `SetValue(${quote(e.ID)}, ${quote(e.Text)})`;
			if (/^(checkbox|radio)$/.test(x.type) && /^(true|false|on|off|yes|no|checked|1|0|)$/i.test(e.Text)) return `${asked} doesn't change whether the box is ticked. SetAttr(${quote(e.ID)}, "checked", "") ticks it, and RemoveAttr takes the tick away`;
			if (!e.Text) return;
			if (x.localName == "select" && ![...x.options].some((o) => o.value == e.Text)) return `${asked}: the list has no such choice, so nothing is chosen now`;
			if (x.localName == "input" && !x.value) return `${asked} leaves the field empty, because its type is ${x.type}`;
		},
		attr: (e, x) => {
			if (!e.On) return;
			const name = e.Name.toLowerCase();
			const asked = `SetAttr(${quote(e.ID)}, ${quote(e.Name)}, ${quote(e.Text)})`;
			if (/^(false|no|off|0)$/i.test(e.Text) && /^(async|auto(focus|play)|checked|controls|default|defer|disabled|(form)?novalidate|hidden|inert|ismap|loop|multiple|muted|open|playsinline|readonly|required|reversed|selected)$/.test(name)) return `${asked} switches it on, because this attribute is on as soon as it is there. RemoveAttr switches it off`;
			if (name == "style") {
				const strange = e.Text.split(";").find((part) => {
					const [, what, value] = /^\s*([\w-]+)\s*:\s*([^]*?)\s*(!\s*important\s*)?$/.exec(part) || [];
					return value && !CSS.supports(what, value);
				});
				if (strange) return `${asked}: the browser doesn't know ${quote(strange.trim())}, and leaves it out. A length needs a unit, such as 5px`;
			}
			if (name == "value" && /^(textarea|select)$/.test(x.localName)) return `${asked} changes nothing in an element <${x.localName}>. SetValue does`;
		},
		show: (e, x) => {
			const { display } = getComputedStyle(x);
			const asked = `Show(${quote(e.ID)}, ${e.On})`;
			if (e.On && display == "none" && x.localName == "dialog") return `${asked} doesn't open an element <dialog>. SetAttr(${quote(e.ID)}, "open", "") does`;
			if (e.On && display == "none") return `${asked} doesn't show it, because a style still says display: none`;
			if (!e.On && display != "none") return `${asked} doesn't hide it, because a style says display: ${display}. This line in the style sheet helps: [hidden] { display: none !important }`;
		},
		html: (e, x) => {
			const ids = [...x.querySelectorAll("[id]")].map((y) => y.getAttribute("id"));
			const seen = new Set();
			const twice = ids.find((id) => seen.size == seen.add(id).size);
			if (twice) return `${shows(e)}: two elements in there have the id ${quote(twice)} now, and page code only finds the first one. Perhaps the same rows have come twice`;
			if (x.querySelector('script:not([type*="json"])')) return `${shows(e)}: browsers don't run a <script> that comes into a page this way`;
		},
		scroll: (e, x) => {
			if (!x.getClientRects().length) return `${e.On ? "ScrollTo" : "Reveal"}(${quote(e.ID)}) did nothing, because the page doesn't show this element`;
		},
		focus: (e, x) => {
			if (document.activeElement != x && !x.contains(document.activeElement)) return `Focus(${quote(e.ID)}) did nothing, because the element was hidden or switched off`;
		},
	};
	const limit = (name, e) => {
		if (Number(e.Num) < 100) return `${name}(${quote(e.ID)}) has a time limit of ${e.Num} milliseconds. 5 seconds are 5000`;
	};
	const json = (name, text, other = "PostForm sends the fields of a form") => {
		try {
			if (text) JSON.parse(text);
		} catch {
			return `${name} sends JSON, and this isn't JSON: ${quote(text)}. ${other}`;
		}
	};
	// Browsers leave these headers out, see https://fetch.spec.whatwg.org/#forbidden-request-header.
	const theirs = /^(accept-(charset|encoding)|access-control-request-.*|connection|content-length|cookie2?|date|dnt|expect|host|keep-alive|origin|referer|set-cookie|te|trailer|transfer-encoding|upgrade|via|(proxy|sec)-.*)$/i;
	const sends = (e, what = "Send") => {
		const { Header, Body, Form } = JSON.parse(e.Text);
		const names = Object.keys(Header || {});
		const wrong = names.find((name) => theirs.test(name));
		if (wrong) return `browsers don't let a page set the header ${quote(wrong)}, so this request goes without it`;
		if (!Form && !names.some((name) => /^content-type$/i.test(name))) return json(what, Body, 'For another text, say in its Header what it is, such as "Content-Type": "text/plain"');
	};
	const leads = (e) => {
		let to = {};
		try {
			to = new URL(e.Name, document.baseURI);
		} catch {
			// Then it isn't an address at all.
		}
		if (e.On ? !/^https?:$/.test(to.protocol) : to.origin != location.origin) return `${e.On ? "OpenWebsite" : "OpenPage"}(${quote(e.Name)}) opens nothing, because this isn't an address of ${e.On ? "a website" : "this website. OpenWebsite opens others"}`;
	};
	// Page code can move in small steps, so some of these stand in the console only once
	// for each action.
	const told = new Set();
	const only = (what, name, text) => {
		if (!told.has(what + name)) say(text);
		told.add(what + name);
	};
	const mixed = (e, name, asked) => {
		if (/\?[^#]*([\s"<>]|%(?![\da-f]{2}))/i.test(e.Name)) only("text", name, `${asked}: signs such as & and % have another meaning in an address. web.Form{"q": {text}}.Encode() writes a text so that it comes back as it was. The action ${name} asked for this`);
	};

	// served has the paths for which the server has given this page, or was asked by this.
	const served = new Set([new URL(performance.getEntriesByType("navigation")[0].name).pathname]);
	const serves = async (asked, name) => {
		const { pathname, search } = location;
		if (served.has(pathname)) return;
		served.add(pathname);
		// The server can have a newer version of the code by now.
		const [, code] = /(.*-)[0-9a-f]{16}\.js/.exec(find("goweb").dataset.code);
		try {
			const r = await fetch(pathname + search, { headers: { accept: "text/html" } });
			const text = await r.text();
			const to = new URL(r.url).pathname;
			let gives = r.ok ? "another page" : r.status;
			if (to.replace(/\/$/, "") != pathname.replace(/\/$/, "")) gives = "a redirect to " + quote(to);
			else if (text.includes(code)) return;
			say(`${asked}: the server answers this address with ${gives}, and that's what everybody gets who loads this page again, or opens a link to it. It should answer with this page. The action ${name} asked for this`);
		} catch {
			// The server is away.
		}
	};

	// Relative addresses count from the folder of the page's address.
	const folder = () => new URL(".", document.baseURI).href;
	let from = folder();
	const strays = (asked, name) => {
		const old = from;
		from = folder();
		if (old == from) return;
		const relative = (x) => x && !/^([a-z][a-z\d+.-]*:|[/?#])/i.test(x);
		for (const x of document.querySelectorAll("[href],[src],[action]")) {
			const to = ["href", "src", "action"].map((what) => x.getAttribute(what)).find(relative);
			if (to) return only("folder", "", `after ${asked}, the address ${quote(to)} in this page leads to ${new URL(to, from).pathname}, and no more to ${new URL(to, old).pathname}. With / at the beginning, it always leads to the same place. The action ${name} asked for this`);
		}
	};

	const begun = location.pathname + location.search;
	const moves = (e, name) => {
		const push = e.Op == "push";
		const asked = `${push ? "PushAddress" : "ReplaceAddress"}(${quote(e.Name)})`;
		let to = {};
		try {
			to = new URL(e.Name, document.baseURI);
		} catch {
			// Then it isn't an address at all.
		}
		if (to.origin != location.origin) return `${asked} changes nothing, because this isn't an address of this website`;
		const [, , on, id] = actions.find((a) => a[0] == name) || [];
		const steps = "adds a step for Back";
		if (push && on == "popstate") only("back", name, `the action ${name} runs after Back, and PushAddress ${steps} then, so nobody gets any further back. ReplaceAddress adds none`);
		if (push && on == "input" && /^(text|search|textarea)$/.test(find(id)?.type)) only("letter", name, `with each letter that somebody writes, the action ${name} ${steps}. ReplaceAddress adds none`);
		if (!page.opens && location.pathname + location.search != begun) only("open", "", `after ${asked}, whoever loads this page again, or opens a link to it, sees the page as it began, because Open doesn't look at Address in its web.Start`);
		mixed(e, name, asked);
		strays(asked, name);
		serves(asked, name);
	};
	// Without an action for it, nobody hears that the browser refused a cookie.
	const kept = (e) => {
		if (e.Num < 0 || actions.some(([name]) => name == "saved") || document.cookie.split("; ").some((x) => x.startsWith(e.Name + "="))) return;
		return `the browser refused the cookie ${quote(e.Name)}. Its name can have letters, digits and signs such as - and _, and all of it at most 4096 bytes. An action called "saved" hears of it`;
	};
	// Whoever copies the lines for a page often forgets the name in Body. Then one page
	// takes away what the other one has saved.
	const shared = () => {
		const { textContent, dataset } = find("goweb");
		const { key } = JSON.parse(textContent);
		const [, page] = /([^/]+)-[0-9a-f]{16}\.js/.exec(dataset.code) || [];
		try {
			const other = localStorage.getItem("goweb hints " + key) || page;
			localStorage.setItem("goweb hints " + key, page);
			if (page && other != page) return `the pages ${other} and ${page} both save under the name ${quote(key)}, so each one finds what the other has saved last. If they shouldn't, give Body another name`;
		} catch {
			// Storage can be switched off or full.
		}
	};
	// The browser takes a condition that it doesn't understand for a false one, and so
	// it takes the opposite.
	const understood = (part) => {
		const it = part.trim().replace(/^(not|only)\s+/i, "");
		return [it, `not all and ${it}`, `not all and (${it})`, `not ${it}`].some((x) => matchMedia(x).matches);
	};
	const matches = (e) => {
		if (!e.Name.split(",").every(understood)) return `Match(${quote(e.ID)}, ${quote(e.Name)}) is never true, because the browser doesn't understand this condition. A length needs a unit, such as 600px`;
	};
	// state keeps what has happened to a request whose reply comes in parts, and to an
	// element that somebody has yet to see.
	const states = new Map();
	const state = (e) => {
		const key = [e.Op.split(" ")[0], e.ID, e.Name].join(" ");
		if (!states.has(key)) states.set(key, { times: 0, short: 0, text: "", asks: [] });
		return states.get(key);
	};
	const soon = (ms, f) => setTimeout(() => here() && !document.hidden && f(), ms);
	// runs counts how often each action has run, or was given up.
	const runs = new Map();
	const ran = (name) => {
		runs.set(name, (runs.get(name) || 0) + 1);
	};
	// silent does something if no news come for a while, and no word that there are none.
	const silent = (name, ms, f) => {
		const before = runs.get(name);
		soon(ms, () => before == runs.get(name) && f());
	};
	// listening has the address that each name listens to. A part can still come after Cancel.
	const listening = new Map();
	const news = (e) => {
		if ((listening.get(e.ID) ?? e.Name) != e.Name) return;
		const it = state(e);
		const { asked } = it;
		const now = performance.now();
		// A server that knows the last event can go on after it.
		const lost = (ms) => silent(e.ID, ms, () => !it.ids && only("back", asked, `${asked}: the page was away for a moment, and the server has sent nothing since. What it sent in between is lost, so let it begin each connection with what the page should show now`));
		if (!e.Text && !e.On) {
			it.at = now;
			it.rest = "";
			if (it.times++) {
				lost(3000);
				const worker = navigator.serviceWorker?.controller;
				if (worker) caches.match(e.Name).then((kept) => kept && only("worker", asked, `${asked}: the service worker ${new URL(worker.scriptURL).pathname} keeps these news, and gives them out later as if they were new. When it hears of "fetch", it has to leave them alone: if (event.request.cache == "no-store") return`));
			}
		}
		const blocks = (it.rest + e.Text).split(/\r\n\r\n|\n\n|\r\r/);
		it.rest = blocks.pop();
		for (const block of blocks) {
			const lines = block.split(/\r\n?|\n/).filter((x) => x);
			const has = (what) => lines.find((x) => what.test(x));
			const strange = lines.find((x) => !/^(:|(data|event|id|retry)(:|$))/.test(x));
			if (has(/^id/)) it.ids = true;
			if (has(/^retry/)) it.retry = true;
			if (strange) only("line", asked, `${asked}: nobody gets the line ${quote(strange)}, because it begins with neither data: nor event:. Each line of a text needs data: in front of it`);
			else if (has(/^event/) && !has(/^data/)) only("empty", asked, `${asked}: nobody hears of the event that begins with ${quote(lines[0])}, because it has no line with data:. That line can be empty`);
		}
		clearTimeout(it.timer);
		const waits = () => only("end", asked, `${asked}: the server has sent ${quote(it.rest)} without an empty line behind it, so the page still waits for the rest of this event. Each one ends with two line breaks: \\n\\n`);
		if (it.rest.trim()) e.On ? waits() : (it.timer = soon(2000, waits));
		if (!e.On || it.retry) return;
		// Firefox only tells of the next connection when its first letter has come.
		lost(4500);
		it.short = now - it.at < 500 ? it.short + 1 : 0;
		if (it.short > 2) only("short", asked, `${asked}: the server ends each connection at once, so this page asks again every second. Its handler has to go on until r.Context() is done`);
	};
	const flush = "http.NewResponseController(w).Flush()";
	const writes = (e, name) => {
		const it = state(e);
		it.text += e.Text;
		if (e.Text) it.first ??= performance.now();
		// A short answer can be complete at once.
		if (e.On && it.first - it.at > 1000 && performance.now() - it.first < 100 && it.text.length > 200) only("whole", name, `Stream(${quote(e.ID)}): all of the reply came at once after ${Math.round((it.first - it.at) / 1000)} seconds. The handler has to call ${flush} after each part, and a service in front of the server may hold it back`);
	};

	const shows = (e) => `${["SetHTML", "AddHTML", "AddHTMLFirst"][e.Num]}(${quote(e.ID)})`;

	// Browsers leave out the steps of a drawing that they don't understand. So each step is
	// carried out once more, on a canvas that nobody sees. A list has two values that a
	// property can have, because one that isn't changed keeps the value before.
	const colors = ["#010203", "#030201"];
	const values = { fillStyle: colors, strokeStyle: colors, shadowColor: colors, font: ["1px serif", "2px serif"], lineCap: ["butt", "round"], lineJoin: ["miter", "round"], textAlign: ["left", "right"], textBaseline: ["top", "bottom"], globalCompositeOperation: ["copy", "xor"], lineWidth: [1, 2], miterLimit: [1, 2], globalAlpha: [0.25, 0.5], shadowBlur: [1, 2] };
	const unknown = (c, what, value) => values[what]?.every((x) => ((c[what] = x), (c[what] = value), c[what] == x));
	const wrongFont = 'The size needs a unit and stands before the name, such as "16px sans-serif"';
	const methods = { createLinearGradient: "LinearGradient", createRadialGradient: "RadialGradient", createPattern: "FillPattern", putImageData: "Pixels" };
	// styled puts the page's own values in the place of var(--name), as canvas.js does.
	const styled = (x, text, missing) =>
		text.replace(/var\(\s*(--[^,)\s]+)\s*(,(?:[^()]|\([^()]*\))*)?\)/gi, (_, name, other) => {
			const value = getComputedStyle(x).getPropertyValue(name).trim();
			if (!value && !other) missing(name);
			return value || styled(x, (other || "").slice(1), missing);
		});
	const draws = (e, name) => {
		const it = state(e);
		// What moves is drawn many times a second.
		if (++it.times > 100 && it.times % 60) return;
		const canvas = find(e.ID);
		const c = document.createElement("canvas").getContext("2d");
		const names = e.Name.split(" ");
		const texts = e.Text.split("\0");
		const steps = e.List.toJSON() || [];
		const tell = (about, text) => only(`${e.ID} ${about}`, name, `${text}. The action ${name} drew this in the canvas ${quote(e.ID)}`);
		let gradient;
		let path = {};
		const ends = () => path.open && tell("path", "a path ends without Stroke or Fill, so nobody sees it");
		for (let i = 0, t = 0; i < steps.length; ) {
			const step = names[steps[i]];
			const count = steps[i + 1];
			const numbers = steps.slice(i + 2, (i += 2 + Math.max(count, ~count)));
			const has = count < 0;
			const text = has ? texts[t++] : "";
			const all = [...(has ? [quote(text)] : []), ...numbers.map((x) => (Number.isFinite(x) ? x : x > 0 ? "+Inf" : x < 0 ? "-Inf" : "NaN"))];
			const asked = `${methods[step] || step[0].toUpperCase() + step.slice(1)}(${all.length > 9 ? all.slice(0, 9).join(", ") + ", ..." : all.join(", ")})`;
			const about = (text) => tell(step + text.slice(0, 20), `${asked}: ${text}`);
			if (!numbers.every(Number.isFinite)) {
				about("browsers leave out a step with a number that is infinite or none. Perhaps something was divided by 0");
				continue;
			}
			const degrees = "angles count in radians. A whole circle is 2*math.Pi, and 90 degrees are math.Pi/2";
			const [from, to] = numbers.slice(step == "arc" ? 3 : 5);
			if (/^(arc|ellipse)$/.test(step) && Math.abs(to - from) > 4 * Math.PI) about(degrees);
			if (step == "rotate" && Number.isInteger(numbers[0]) && Math.abs(numbers[0]) > 9) about(degrees);
			if (step == "beginPath") {
				ends();
				path = {};
			}
			if (/^(lineTo|arcTo|arc|ellipse|rect|quadraticCurveTo|bezierCurveTo)$/.test(step)) Object.assign(path, { open: true, stroke: path.stroke && [path.stroke[0], true], fill: path.fill && [path.fill[0], true] });
			if (/^(stroke|fill|clip)$/.test(step)) {
				const look = step == "stroke" ? c.strokeStyle + c.lineWidth : c.fillStyle;
				const [before, more] = path[step] || [];
				if (more && before != look && step != "clip") tell(step, `${asked.split("(")[0]} also draws what stands in this path since the last BeginPath once more, in the new color or width. Call BeginPath before the next line or shape`);
				Object.assign(path, { open: false, [step]: [look] });
			}
			let value = has ? text : numbers[0];
			let missing;
			if (/Style$|Color|^font$/.test(step) && has) value = styled(canvas, text, (name) => (missing = name));
			const drops = step == "addColorStop" ? "leaves it out" : "keeps the one before";
			if (missing) about(`the styles of this page have no value for ${missing}, so the browser ${drops}`);
			else if (/^(fill|stroke)Style$/.test(step) && !all.length) c[step] = gradient || "";
			else if (step == "addColorStop" && unknown(c, "fillStyle", value)) about(`the browser doesn't know this color, and ${drops}`);
			else if (unknown(c, step, value)) about(`the browser doesn't ${has ? "know" : "take"} this ${/Style|Color/.test(step) ? "color" : step == "font" ? "font" : has ? "word" : "number"}, and ${drops}${step == "font" ? ". " + wrongFont : ""}`);
			else if (step == "setLineDash" && numbers.some((x) => x < 0)) about("a dash can't be shorter than 0, so the browser keeps those before");
			else if (/^(drawImage|createPattern)$/.test(step)) {
				const x = find(text);
				if (x?.complete && !x.naturalWidth) about("the picture of this element isn't there. It needs an address in src, and an SVG a width and a height");
				if (x?.complete === false && x.loading == "lazy" && !x.getClientRects().length) about('browsers don\'t load a picture that nobody sees as long as it has loading="lazy"');
			} else {
				try {
					if (step == "addColorStop") gradient?.addColorStop(numbers[0], value);
					else if (step.startsWith("create")) gradient = c[step](...numbers);
					else if (c[step].call && !/^(setLineDash|putImageData)$/.test(step)) c[step](...(has ? [text] : []), ...numbers);
				} catch (x) {
					about(x.message);
				}
			}
		}
		ends();
	};
	// repeats says that only the last of several drawings can be seen.
	const repeats = (name, effects) => {
		const count = {};
		for (const e of effects) if (e.Op == "canvas.draw" && e.Name) count[e.ID] = (count[e.ID] || 0) + 1;
		for (const id in count) if (count[id] > 1) only("draws " + id, name, `Draw shows ${count[id]} drawings one after the other in the canvas ${quote(id)}, and each one takes away the one before. One Drawing can have all of it, and Add draws on top. The action ${name} asked for this`);
	};

	// Nobody can click or type while page code runs. The adapter lets the page make each event
	// right before the action that hears it, and takes what the action asks for right after it.
	const { event, take } = page;
	const slow = (what, ms, why = "") => `${what} took ${Math.round(ms)} milliseconds, and nobody can click or type meanwhile. ${why}A Job does long work beside the page, see Work in package web`;
	// asks counts for each action the jobs and requests that it still has to hear of. The
	// event of an answer has the name of the job or the address in ID.
	const asks = new Map();
	let heard = {};
	let since = 0;
	page.event = () => {
		since = performance.now();
		return (heard = event());
	};
	page.take = () => {
		const ms = performance.now() - since;
		const { Name, ID, Part } = heard;
		heard = {};
		if (Name && ms > 200) only("slow", Name, slow("the action " + Name, ms));
		const open = asks.get(Name);
		if (!Part && open?.get(ID)) open.set(ID, open.get(ID) - 1);
		return take();
	};
	// This file comes after the page has opened. Chrome still knows how long that took.
	const came = performance.getEntriesByName(import.meta.url)[0]?.startTime;
	if (PerformanceObserver.supportedEntryTypes?.includes("longtask")) {
		new PerformanceObserver((list) => {
			for (const { startTime, duration } of list.getEntries()) {
				if (duration > 200 && startTime <= came && came <= startTime + duration) say(slow("opening this page", duration, "Start-up code and Open have to be short. "));
			}
		}).observe({ type: "longtask", buffered: true });
	}
	// races says that an older answer can come after a newer one.
	const races = (name, effects) => {
		const [, , on] = actions.find((a) => a[0] == name) || [];
		const often = /^(key|input|scroll|resize|pointermove|mousemove)/.test(on);
		const before = new Map([...asks].map(([action, open]) => [action, new Map(open)]));
		for (const { Op, ID, Name, Text } of effects) {
			if (Op == "cancel") {
				before.delete(ID);
				asks.delete(ID);
			}
			if (!/^(work|fetch)$/.test(Op)) continue;
			const path = (address) => address.split("?")[0];
			const older = [...(before.get(ID) || [])].some(([x, n]) => n && path(x) == path(Name));
			const [asked, what, ends] = Op == "work" ? [`Work(${quote(ID)}, ${quote(Name)}, ${quote(Text)})`, "job still runs", "Work ends"] : [`Fetch(${quote(ID)}, ${quote(Name)})`, "request is still on its way", "Fetch drops"];
			if (often && older) only("race", name, `${asked}: an older ${what}, and its answer can come after this one's. If only the last one counts, Cancel(${quote(ID)}) before ${ends} the older one. The action ${name} asked for this`);
			const open = asks.get(ID) || asks.set(ID, new Map()).get(ID);
			open.set(Name, (open.get(Name) || 0) + 1);
		}
	};

	const requests = {
		save: shared,
		html: (e) => {
			const listens = [...states.keys()].some((x) => x.startsWith("listen")) ? ', and the name of an event for Listen has to end with "html"' : "";
			if (!e.On && /^\s*<[a-z!]/i.test(e.Text)) return `${shows(e)} shows ${quote(e.Text.trim())} as a text, because the reply isn't HTML from this website. Its handler has to say so: w.Header().Set("Content-Type", "text/html; charset=utf-8")${listens}`;
			if (e.On && /^\s*<(!doctype|html|head|body)\b/i.test(e.Text)) return `${shows(e)} got a whole page, and not a part of one. If the server has sent the browser on to another page, such as a login, Address in the web.Event says so`;
		},
		listen: (e, name) => {
			const asked = `Listen${e.On ? "Always" : ""}(${quote(e.ID)}, ${quote(e.Name)})`;
			mixed(e, name, asked);
			const it = Object.assign(state(e), { asked });
			listening.set(e.ID, e.Name);
			const { times } = it;
			silent(e.ID, 5000, () => times == it.times && say(`${asked}: nothing has come from the server for 5 seconds. Its handler has to call ${flush} after what it writes, as pages.Tell does. If it does, something in front of the server keeps answers back. If there was nothing to write yet, all is well`));
		},
		"listen part": news,
		cancel: (e) => {
			ran(e.ID);
			listening.set(e.ID, "");
		},
		stream: (e, name) => {
			states.delete(["stream", e.ID, e.Name].join(" "));
			state(e).at = performance.now();
			return limit("Stream", e) || sends(e, "Stream");
		},
		"stream part": writes,
		visible: (e, name) => {
			const { asks } = state(e);
			asks.push(performance.now());
			if (e.On && asks.length > 9 && asks[asks.length - 1] - asks[asks.length - 10] < 1000) only("visible", name, `the action ${name} asks WhenVisible(${quote(e.ID)}, ${quote(e.Name)}) again and again, because the element can still be seen. Ask when the new rows are there`);
		},
		match: matches,
		"canvas.draw": draws,
		"canvas.add": draws,
		"canvas.measure": (e) => {
			const [font] = e.Text.split("\0");
			let missing;
			const value = styled(find(e.Name), font, (name) => (missing = name));
			const asked = `MeasureText(${quote(e.ID)}, ${quote(e.Name)}, ${quote(font)})`;
			if (missing) return `${asked}: the styles of this page have no value for ${missing}`;
			if (unknown(document.createElement("canvas").getContext("2d"), "font", value)) return `${asked}: the browser doesn't know this font. ${wrongFont}`;
		},
		fetch: (e, name) => {
			const what = e.On ? "Refetch" : "Fetch";
			mixed(e, name, `${what}(${quote(e.ID)}, ${quote(e.Name)})`);
			return limit(what, e);
		},
		put: (e) => limit("Put", e) || json("Put", e.Text),
		post: (e) => limit("Post", e) || json("Post", e.Text),
		postform: (e) => limit("PostForm", e),
		send: (e) => limit("Send", e) || sends(e),
		open: leads,
		push: moves,
		replace: moves,
	};

	// left says that someone chose a file, and page code doesn't know of it.
	const left = (name, effects) => {
		const [, , , id, , is] = actions.find((a) => a[0] == name) || [];
		const x = !page.list && id && find(id);
		if (!x) return;
		if (x.type == "file") say(`${quote(id)} is a field for files, and the action ${name} doesn't look at Files in the web.Event. Value only has a name that the browser made up`);
		if (!(is & 1) || !effects.some((e) => /^(put|post|postform|send|stream)$/.test(e.Op))) return;
		if ([...document.querySelectorAll("input[type=file]")].some((y) => y.form == x && y.files.length)) say(`someone chose a file in the form ${quote(id)}, and it isn't sent, because page code never looks at Files in the web.Event. This sends it: b.Send(web.Request{Action: "...", Address: "...", Form: e.Form(), Files: e.Files}). The action ${name} sent the rest`);
	};

	const look = (list) => {
		if (!here()) return;
		// Only the last word on an element or a cookie counts, and only the last wish for
		// the focus.
		const last = new Map();
		const cookies = new Map();
		for (const [name, effects] of list) {
			left(name, effects);
			repeats(name, effects);
			races(name, effects);
			if (!/ part$/.test(effects[0]?.Op)) ran(name);
			for (const e of effects) {
				const wrong = requests[e.Op]?.(e, name);
				if (wrong) say(`${wrong}. The action ${name} asked for this`);
				if (e.Op == "add") known.add(e.Text);
				if (e.Op == "cookie") cookies.set(e.Name, [name, e]);
				if (!checks[e.Op]) continue;
				const about = e.Op == "focus" ? "focus" : [e.Op, e.ID, e.Op == "attr" && e.Name].join(" ");
				last.delete(about);
				last.set(about, [name, e]);
			}
		}
		for (const [name, e] of cookies.values()) {
			const wrong = kept(e);
			if (wrong) say(`${wrong}. The action ${name} asked for this`);
		}
		for (const [name, e] of last.values()) {
			const x = find(e.ID);
			if (!x) continue;
			once(e.ID);
			const wrong = checks[e.Op](e, x);
			if (wrong) say(`${wrong}. The action ${name} asked for this`);
		}
		listeners();
	};

	for (const [name, , on, , , is] of actions) {
		if (on == "contextmenu" && !(is & 8)) say(`the browser also opens its own menu when the action ${name} runs. If it shouldn't, give the action Prevent: true`);
	}
	if (!find("goweb-stopped")) say(`the page has no element with the id "goweb-stopped". It would tell people when page code has stopped`);
	// The adapter puts a step there before the browser does what the step asks for.
	let batch = steps.splice(0);
	steps.push = (step) => {
		if (!batch.length) Promise.resolve().then(() => look(batch.splice(0)));
		batch.push(step);
	};
	look(batch.splice(0));
};
