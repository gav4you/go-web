// Starts the code of a page. make does that with new variables of Go, and returns
// a function that hears of each change in the document, and whether the page is
// still there.
//
// Other scripts can put the next page into the same document, as Turbo and HTMX
// do. A browser doesn't run a module a second time then. So this looks for each
// page whose element "goweb" names this module, and starts it.
export default (make) => {
	// The digest in the name of a file says which code is in it. Another server can
	// change the rest of the address on the way.
	const digest = (address) => String(/-[0-9a-f]{16}\.js/.exec(address));
	const own = digest(import.meta.url);
	const stop = (why) => {
		document.getElementById("goweb-stopped")?.removeAttribute("hidden");
		throw Error(why);
	};
	// All files with page code in this document share it, see package pages. A page
	// may have forbidden the script there.
	const shared = (document.goweb = document.goweb || {});
	// run is the number of the page that runs, and at its address, without what a link to
	// a place in the page adds to that.
	let run;
	let at;
	let tell;
	let timer;
	const end = (records) => {
		if (!tell) return;
		// These are the nodes that were taken out, in the order in which they stood. Others
		// can still be in the document. HTMX takes out the first one last.
		const nodes = [];
		for (const { removedNodes, previousSibling } of [...records].reverse()) nodes.splice(nodes.indexOf(previousSibling) + 1, 0, ...removedNodes);
		gone(nodes, at);
		tell(false);
		tell = undefined;
		//goweb:if push replace
		shared.page = undefined;
		//goweb:end
	};

	// Whoever goes back finds in the fields what was there before. A browser sees to
	// that, but not when a script loads the page again. fields lists each field and
	// each choice with a name, and with the property that people change. How a
	// property was when the page came is in another one, such as defaultValue.
	const place = "goweb fields";
	const fields = (from = [document]) => {
		const count = {};
		const any = "input,textarea,select option";
		return from.flatMap((x) => [...(x.matches?.(any) ? [x] : []), ...x.querySelectorAll(any)])
			.filter((x) => !/^(password|hidden|file)$/.test(x.type) && !x.closest("[autocomplete=off]"))
			.map((x) => {
				const { type, id, name } = x.closest("select") || x;
				const key = [type, id, name].join();
				count[key] = (count[key] || 0) + 1;
				return [key + count[key], x, x.localName == "option" ? "Selected" : /^(checkbox|radio)$/.test(type) ? "Checked" : "Value"];
			});
	};
	const here = () => location.href.split("#")[0];
	// gone keeps the fields of a page that another script has taken out of the document.
	const gone = (from, at) => {
		const kept = { at };
		for (const [key, x, what] of fields(from.filter((x) => x.querySelectorAll))) kept[key] = x[what.toLowerCase()];
		delete shared.left?.[at];
		return ((shared.fields = shared.fields || {})[at] = kept);
	};
	// last returns the fields of the page at this address, as somebody has left them.
	const last = () => {
		const at = here();
		// That can have been before the page's code was there, see package pages.
		const left = shared.left?.[at];
		return left ? gone([...left], at) : shared.fields?.[at];
	};
	const again = (kept = last()) => {
		try {
			sessionStorage.setItem(place, JSON.stringify(kept || null));
		} catch {
			// Storage can be switched off or full.
		}
		location.reload();
	};
	const fill = () => {
		let kept = shared.back == location.href && last();
		shared.back = "";
		try {
			kept = kept || JSON.parse(sessionStorage.getItem(place));
			sessionStorage.removeItem(place);
		} catch {}
		if (kept?.at != here()) return;
		for (const [key, x, what] of fields()) {
			const now = what.toLowerCase();
			if (key in kept && x[now] != kept[key] && x[now] == x["default" + what]) x[now] = kept[key];
		}
	};

	// HTMX asks the server for a page that somebody goes back to. Then it doesn't know how far
	// down that page was, puts it in also when somebody has gone on by now, and does nothing
	// when it doesn't get it.
	const down = (shared.down = shared.down || {});
	const scroll = () => scrollTo({ top: down[location.href], behavior: "instant" });
	if (!shared.htmx) {
		shared.htmx = true;
		let from = location.href;
		// asked is the question that has no answer yet. Until then, the page before shows,
		// and not the one at this address.
		let asked;
		const leave = () => {
			if (from == location.href) return;
			if (!asked) down[from] = scrollY;
			from = location.href;
		};
		const ask = (xhr) => {
			leave();
			asked?.abort();
			asked = xhr;
		};
		const on = (name, f) => addEventListener("htmx:" + name, f);
		// Other scripts can change the address, too.
		on("beforeSwap", () => asked || (from = location.href));
		on("pushedIntoHistory", () => ask());
		on("replacedInHistory", () => ask());
		// In newer browsers, this comes before HTMX hears of it.
		addEventListener("popstate", leave, true);
		on("historyCacheHit", () => ask());
		on("historyCacheMiss", ({ detail: { xhr } }) => {
			ask(xhr);
			xhr.onerror = () => again();
		});
		on("historyCacheMissLoadError", () => again());
		on("historyRestore", ({ detail }) => {
			asked = undefined;
			// This copy is from a time when the page at this address had no Go code.
			if (!detail.cacheMiss) return shared.fields?.[here()] && again();
			// The page's code can still make the page longer.
			Promise.resolve().then(scroll);
		});
	}

	const look = (first, records = []) => {
		const [next, another] = document.querySelectorAll("#goweb");
		if (another) {
			// Some scripts leave the old page there until the next one has slid in.
			timer = timer || setTimeout(stop, 2000, "one document can only have one page of Go code");
			return;
		}
		timer = clearTimeout(timer);
		// A page goes on when a script puts copies in the place of its elements. As it
		// comes from the server, it has no number.
		if (tell && next?.dataset.run == run) return tell(true);
		end(records);
		if (!next) return;
		// Turbo shows an old copy of the next page while it waits for the new one. HTMX
		// gives new elements the class and style of old ones, and theirs a moment later.
		const early = document.querySelector("[data-turbo-preview],.htmx-settling");
		// Somebody can go on before this code is there. Without a digest in its own
		// address, it takes the page that it finds.
		const mine = digest(next.dataset.code) == own || (first && own == "null");
		if (early || !mine) {
			// What people do now waits for the code of that page, see package pages.
			if (!next.dataset.run) dispatchEvent(new CustomEvent("goweb-early"));
			return;
		}
		if (next.dataset.run) {
			// Whoever goes back can get a copy of the page as it was. Its variables are gone.
			// HTMX shows it before the script of package pages hears of going back.
			timer = setTimeout(() => {
				if (shared.back) return again(last() || gone([document], here()));
				run = next.dataset.run;
				tell = () => {};
				stop("another script has put an old copy in the place of the page");
			});
			return;
		}
		// The page before may save something, also when its code is in another file.
		shared.end?.(records);
		shared.end = end;
		run = next.dataset.run = Math.random();
		if (first || shared.back) fill();
		at = here();
		//goweb:if push replace
		// page names the page that the server has sent, and the state of each entry that it
		// makes in the browser's history has this name, see web.js. So it's still the same
		// one when the browser loads one of its addresses again.
		const kept = String(history.state?.goweb?.[0]);
		shared.page = kept.startsWith(next.dataset.code) ? kept : next.dataset.code + " " + Math.random();
		shared.moved = () => (at = here());
		//goweb:end
		tell = make();
	};
	// Somebody can have left the page by now.
	if (document.readyState != "complete" && shared.at == location.href && own != "null" && digest(document.getElementById("goweb")?.dataset.code) != own) stop("the page has no element goweb for this code. What Body returns belongs at the end of its body, and Head and Body have to come from the same page");
	new MutationObserver((records) => look(false, records)).observe(document, { childList: true, subtree: true });
	addEventListener("htmx:afterSettle", () => look());
	addEventListener("popstate", ({ state }) => {
		// A link to a place in the page isn't the way back.
		if (!state) return tell && here() == at && (shared.back = "");
		// Turbo and HTMX show what belongs to an address themselves.
		if (!state.goweb || state.turbo || state.htmx) return;
		//goweb:if push replace
		// Page code does that for the addresses that it has made.
		if (state.goweb[0] == shared.page) {
			at = here();
			shared.back = "";
			return;
		}
		//goweb:end
		// Another page has made this address, and somebody has loaded this one there.
		again();
	}, true);
	const back = shared.back == location.href;
	look(true);
	// This page had no code yet when HTMX put it in.
	if (back && !scrollY) scroll();
};
