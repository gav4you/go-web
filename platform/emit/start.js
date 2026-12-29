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
	// run is the number of the page that runs.
	let run;
	let tell;
	let timer;
	const end = () => {
		if (tell) tell(false);
		tell = undefined;
	};

	// Whoever goes back finds in the fields what was there before. A browser sees to
	// that, but not when a script loads the page again. fields lists each field and
	// each choice with a name, and with the property that people change. How a
	// property was when the page came is in another one, such as defaultValue.
	const place = "goweb fields";
	const fields = () => {
		const count = {};
		return [...document.querySelectorAll("input,textarea,select option")]
			.filter((x) => !/^(password|hidden|file)$/.test(x.type) && !x.closest("[autocomplete=off]"))
			.map((x) => {
				const { type, id, name } = x.closest("select") || x;
				const key = [type, id, name].join();
				count[key] = (count[key] || 0) + 1;
				return [key + count[key], x, x.localName == "option" ? "Selected" : /^(checkbox|radio)$/.test(type) ? "Checked" : "Value"];
			});
	};
	const again = () => {
		const kept = { at: location.href };
		for (const [key, x, what] of fields()) kept[key] = x[what.toLowerCase()];
		try {
			sessionStorage.setItem(place, JSON.stringify(kept));
		} catch {
			// Storage can be switched off or full.
		}
		location.reload();
	};
	const fill = () => {
		let kept;
		try {
			kept = JSON.parse(sessionStorage.getItem(place));
			sessionStorage.removeItem(place);
		} catch {}
		if (kept?.at != location.href) return;
		for (const [key, x, what] of fields()) {
			const now = what.toLowerCase();
			if (key in kept && x[now] != kept[key] && x[now] == x["default" + what]) x[now] = kept[key];
		}
	};

	const look = (first) => {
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
		end();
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
				if (shared.back) return again();
				run = next.dataset.run;
				tell = () => {};
				stop("another script has put an old copy in the place of the page");
			});
			return;
		}
		// The page before may save something, also when its code is in another file.
		shared.end?.();
		shared.end = end;
		run = next.dataset.run = Math.random();
		if (first) fill();
		tell = make();
	};
	// Somebody can have left the page by now.
	if (document.readyState != "complete" && shared.at == location.href && !document.getElementById("goweb")) stop("the page has no element goweb. What Body returns belongs at the end of its body");
	new MutationObserver(() => look()).observe(document, { childList: true, subtree: true });
	addEventListener("htmx:afterSettle", () => look());
	look(true);
};
