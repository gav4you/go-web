// Starts the code of a page. make does that with new variables of Go, and returns
// a function that hears of each change in the document, and whether the page is
// still there.
//
// Other scripts can put the next page into the same document, as Turbo and HTMX
// do. A browser doesn't run a module a second time then. So this looks for each
// page whose element "goweb" names this module, and starts it.
export default (make) => {
	const plain = (address) => {
		const url = new URL(address, document.baseURI);
		// That comes from another attempt to download the code.
		url.searchParams.delete("retry");
		return url.href;
	};
	const stop = (why) => {
		document.getElementById("goweb-stopped")?.removeAttribute("hidden");
		throw Error(why);
	};
	// run is the number of the page that runs.
	let run;
	let tell;
	let timer;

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
		if (tell) tell(false);
		tell = undefined;
		if (!next) return;
		// Turbo shows an old copy of the next page while it waits for the new one. HTMX
		// gives new elements the class and style of old ones, and theirs a moment later.
		const early = document.querySelector("[data-turbo-preview],.htmx-settling");
		// The only module of a page is the right one, even if its address has changed on
		// the way.
		const only = first && document.querySelectorAll("#goweb-code").length < 2;
		if (early || (!only && plain(next.dataset.code) != plain(import.meta.url))) {
			// What people do now waits for the code of that page, see package pages.
			if (!next.dataset.run) dispatchEvent(new CustomEvent("goweb-early"));
			return;
		}
		if (next.dataset.run) {
			// Whoever goes back can get a copy of the page as it was. Its variables are gone.
			if (document.goweb?.back) return location.reload();
			run = next.dataset.run;
			tell = () => {};
			stop("another script has put an old copy in the place of the page");
		}
		run = next.dataset.run = Math.random();
		tell = make();
	};
	if (document.readyState != "complete" && !document.getElementById("goweb")) stop("the page has no element goweb. What Body returns belongs at the end of its body");
	new MutationObserver(() => look()).observe(document, { childList: true, subtree: true });
	addEventListener("htmx:afterSettle", () => look());
	look(true);
};
