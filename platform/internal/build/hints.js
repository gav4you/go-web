// Names usual mistakes in the browser's console, on the computer of whoever makes
// the page. Browsers say nothing about them, and the page just doesn't do what it
// should. The adapter of package web loads this file at addresses such as localhost,
// and nowhere else. It only looks, and changes nothing.
//
// actions is the table of the page's actions, see web.js. steps has the name of
// each action that has run, and what it asked for. The adapter goes on putting
// more of them there. files says whether page code looks at the files of an event.
export default (actions, steps, files) => {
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
	const sends = (e) => {
		const { Header, Body, Form } = JSON.parse(e.Text);
		const names = Object.keys(Header || {});
		const wrong = names.find((name) => theirs.test(name));
		if (wrong) return `browsers don't let a page set the header ${quote(wrong)}, so this request goes without it`;
		if (!Form && !names.some((name) => /^content-type$/i.test(name))) return json("Send", Body, 'For another text, say in its Header what it is, such as "Content-Type": "text/plain"');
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
	const requests = {
		save: shared,
		match: matches,
		fetch: (e) => limit(e.On ? "Refetch" : "Fetch", e),
		put: (e) => limit("Put", e) || json("Put", e.Text),
		post: (e) => limit("Post", e) || json("Post", e.Text),
		postform: (e) => limit("PostForm", e),
		send: (e) => limit("Send", e) || sends(e),
		open: leads,
	};

	// left says that someone chose a file, and page code doesn't know of it.
	const left = (name, effects) => {
		const [, , , id, , is] = actions.find((a) => a[0] == name) || [];
		const x = !files && id && find(id);
		if (!x) return;
		if (x.type == "file") say(`${quote(id)} is a field for files, and the action ${name} doesn't look at Files in the web.Event. Value only has a name that the browser made up`);
		if (!(is & 1) || !effects.some((e) => /^(put|post|postform|send)$/.test(e.Op))) return;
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
			for (const e of effects) {
				const wrong = requests[e.Op]?.(e);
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
