// Names usual mistakes in the browser's console, on the computer of whoever makes
// the page. Browsers say nothing about them, and the page just doesn't do what it
// should. The adapter of package web loads this file at addresses such as localhost,
// and nowhere else. It only looks, and changes nothing.
//
// actions is the table of the page's actions, see web.js. steps has the name of
// each action that has run, and what it asked for. The adapter goes on putting
// more of them there.
export default (actions, steps) => {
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

	// listeners looks at the elements that actions listen on. They can come later.
	const seen = new Set();
	const listeners = () => {
		for (const [name, , on, id, , is] of actions) {
			const x = on && id && !seen.has(name) && find(id);
			if (!x) continue;
			seen.add(name);
			once(id);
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
	const json = (name, e) => {
		try {
			if (e.Text) JSON.parse(e.Text);
		} catch {
			return `${name} sends JSON, and this isn't JSON: ${quote(e.Text)}. PostForm sends the fields of a form`;
		}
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
	const requests = {
		save: shared,
		fetch: (e) => limit(e.On ? "Refetch" : "Fetch", e),
		put: (e) => limit("Put", e) || json("Put", e),
		post: (e) => limit("Post", e) || json("Post", e),
		postform: (e) => limit("PostForm", e),
	};

	const look = (list) => {
		if (!here()) return;
		// Only the last word on an element counts, and only the last wish for the focus.
		const last = new Map();
		for (const [name, effects] of list) {
			for (const e of effects) {
				const wrong = requests[e.Op]?.(e);
				if (wrong) say(`${wrong}. The action ${name} asked for this`);
				if (e.Op == "add") known.add(e.Text);
				if (!checks[e.Op]) continue;
				const about = e.Op == "focus" ? "focus" : [e.Op, e.ID, e.Op == "attr" && e.Name].join(" ");
				last.delete(about);
				last.set(about, [name, e]);
			}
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

	if (!find("goweb-stopped")) say(`the page has no element with the id "goweb-stopped". It would tell people when page code has stopped`);
	// The adapter puts a step there before the browser does what the step asks for.
	let batch = steps.splice(0);
	steps.push = (step) => {
		if (!batch.length) Promise.resolve().then(() => look(batch.splice(0)));
		batch.push(step);
	};
	look(batch.splice(0));
};
