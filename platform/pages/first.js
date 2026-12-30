// The small script that Head puts into a page. A document needs it once, also
// when another script puts the next page into it, as Turbo and HTMX do.
if (!document.goweb) {
	document.goweb = { at: location.href, left: {}, down: {} };
	// Whoever goes back finds in the fields what was there before, see start.js.
	addEventListener("popstate", () => (sort(), (document.goweb.back = location.href)), true);

	//goweb:if report
	// The server hears of the first thing that goes wrong with a page's code: it
	// stopped, this browser can't read it, or it doesn't come.
	let told;
	// Chrome only keeps the ten innermost calls, and other tools want more of them, too.
	if (Error.stackTraceLimit < 50) Error.stackTraceLimit = 50;
	const tell = (what, stack = "") => {
		if (told == location.href) return;
		told = location.href;
		navigator.sendBeacon(document.getElementById("goweb-code").dataset.report, (stack.includes(what) ? stack : what + "\n" + stack).slice(0, 10000));
	};
	// Files of other tools can have names like those with page code. files has the
	// names in all pages that were in this document.
	let files = "";
	const know = () => {
		const page = document.getElementById("goweb");
		if (page && !files.includes(page.dataset.code)) files += page.outerHTML;
	};
	addEventListener("error", ({ target: t, message, filename, lineno, colno, error }) => {
		if (t.id == "goweb-code" && t.tries > 1) tell("The code of the page didn't come: " + t.src);
		know();
		const [name] = /[^/]+-[0-9a-f]{16}\.js/.exec(filename) || [];
		if ((name && files.includes(name)) || (error && error == document.goweb.error)) tell(String(error || message), (error && error.stack) || filename + ":" + lineno + ":" + colno);
	}, true);
	// A server can also take a request and never answer. No event tells of that.
	const watch = () => {
		const at = location.href;
		setTimeout(() => {
			const page = document.getElementById("goweb");
			if (page && !page.dataset.run && location.href == at) tell("The code of the page didn't come within 20 seconds: " + page.dataset.code);
		}, 20000);
	};
	watch();
	addEventListener("goweb-early", ({ detail }) => (know(), detail || watch()));
	//goweb:end

	const code = () => document.getElementById("goweb-code");
	// ask puts a copy in the place of the page's script, because a browser runs each only once.
	// A page can demand that addresses of scripts come from a policy with a name.
	let policy;
	const ask = (t, query) => {
		const again = document.createElement("script");
		for (const { name, value } of t.attributes) if (name != "src") again.setAttribute(name, value);
		// Browsers show this attribute empty.
		again.nonce = t.nonce;
		again.tries = t.tries;
		let next = t.src + query;
		try {
			policy = policy || trustedTypes.createPolicy("goweb-first", { createScriptURL: (x) => x });
			next = policy.createScriptURL(next);
		} catch (e) {}
		again.src = next;
		t.replaceWith(again);
	};
	// When the page's code doesn't arrive, this asks for it twice more, or as long as the
	// rest of the page is on its way. The address is a new one each time, because browsers
	// keep a damaged file, and remember that a module failed.
	addEventListener("error", ({ target: t, filename }) => {
		const tries = t.tries || 0;
		// The code has come, but it stopped at once, or this browser can't read it.
		if (filename && filename == (code() || t).src) clearInterval(look);
		if (t.id != "goweb-code" || (tries > 1 && document.readyState == "complete")) return;
		t.tries = tries + 1;
		if (location.protocol == "file:") return console.error("This page was opened from the disk. Its code runs only when it comes from a web server.");
		setTimeout(ask, tries ? 2000 : 250, t, (t.src.includes("?") ? "&" : "?") + "retry=" + Date.now());
	}, true);
	// Whoever follows a link to a mail or a download before the code is there stays on this
	// page. But Chrome never runs the code then, and no event tells of that. What is on its
	// way still comes, and a copy with the same address runs it, once. In WebKit nothing comes
	// any more, and the page is never "complete". There such a copy fails at once, and so does
	// every other one until the download has begun. All page code sets htmx.
	const look = setInterval(() => {
		const t = code();
		const at = document.readyState;
		if (at == "loading") return;
		const on = t && !t.tries && !document.goweb.htmx;
		if (on) ask(t, "");
		if (!on || at == "complete") clearInterval(look);
	}, 500);

	// What people click, type, choose and send waits for the page's code, which asks
	// for it when it starts. The browser would send a form that only page code
	// understands to the page's own address, and what was written there would be gone.
	let early = [];
	const keep = (e) => {
		const page = document.getElementById("goweb");
		if (document.readyState != "loading" && !page) return;
		if (e.type == "submit") {
			// The list of these forms stands in the head, too, because the end of the body
			// can still be on its way.
			const { forms } = (page || document.getElementById("goweb-code") || e.target).dataset;
			if (!(forms || "").split(" ").includes(e.target.getAttribute("id"))) return;
			e.preventDefault();
		}
		// How far down this page is, for HTMX, see start.js, too.
		document.goweb.down[location.href] = scrollY;
		e.at = location.href.split("#")[0];
		e.all = document.querySelectorAll("input,textarea,select option");
		early.push(e);
	};
	// sort takes out what happened in pages that somebody left before their code was there,
	// and keeps their fields.
	const sort = () => (early = early.filter(({ target, at, all }) => target.isConnected || !(document.goweb.left[at] = all)));
	const kinds = ["click", "input", "change", "submit", "keydown"];
	const listen = (f) => kinds.forEach((on) => f(on, keep, true));
	listen(addEventListener);
	// Without a list, the next page is there and its code isn't.
	addEventListener("goweb-early", ({ detail }) => {
		listen(detail ? removeEventListener : addEventListener);
		sort();
		if (detail) detail.push(...early.splice(0));
	});
}
