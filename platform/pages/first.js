// The small script that Head puts into a page. A document needs it once, also
// when another script puts the next page into it, as Turbo and HTMX do.
if (!document.goweb) {
	document.goweb = {};
	// Such a script can show an old copy of a page to whoever goes back.
	addEventListener("popstate", () => (document.goweb.back = true), true);

	//goweb:if report
	// The server hears of the first thing that goes wrong with a page's code: it
	// stopped, this browser can't read it, or it doesn't come.
	let told;
	addEventListener("error", ({ target: t, message, filename, lineno, colno, error }) => {
		const lost = t.id == "goweb-code" && t.tries > 1;
		if (told == location.href || !(lost || /-[0-9a-f]{16}\.js/.test(filename))) return;
		told = location.href;
		const what = lost ? "The code of the page didn't come: " + t.src : String(error || message);
		const stack = (error && error.stack) || (lost ? "" : filename + ":" + lineno + ":" + colno);
		navigator.sendBeacon(document.getElementById("goweb-code").dataset.report, (stack.includes(what) ? stack : what + "\n" + stack).slice(0, 10000));
	}, true);
	//goweb:end

	// When the page's code doesn't arrive, this asks for it twice more. The
	// address is a new one each time, because browsers keep a damaged file, and
	// remember that a module failed.
	// A page can demand that addresses of scripts come from a policy with a name.
	let policy;
	addEventListener("error", ({ target: t }) => {
		const tries = t.tries || 0;
		if (t.id != "goweb-code" || tries > 1) return;
		if (location.protocol == "file:") return console.error("This page was opened from the disk. Its code runs only when it comes from a web server.");
		setTimeout(() => {
			const again = document.createElement("script");
			for (const { name, value } of t.attributes) if (name != "src") again.setAttribute(name, value);
			// Browsers show this attribute empty.
			again.nonce = t.nonce;
			again.tries = tries + 1;
			again.from = t.from || t.src;
			let next = again.from + (again.from.includes("?") ? "&" : "?") + "retry=" + Date.now();
			try {
				policy = policy || trustedTypes.createPolicy("goweb-first", { createScriptURL: (x) => x });
				next = policy.createScriptURL(next);
			} catch (e) {}
			again.src = next;
			t.replaceWith(again);
		}, tries ? 2000 : 250);
	}, true);

	// What people click, type, choose and send waits for the page's code, which asks
	// for it when it starts. The browser would send a form that only page code
	// understands to the page's own address, and what was written there would be gone.
	const early = [];
	const keep = (e) => {
		const page = document.getElementById("goweb");
		if (document.readyState != "loading" && !page) return;
		if (e.type == "submit") {
			const id = e.target.getAttribute("id");
			// The code of pages before this one can still be there.
			const codes = [...document.querySelectorAll("#goweb-code")].filter((x) => !page || x.getAttribute("src").startsWith(page.dataset.code));
			if (!codes.some((x) => (x.dataset.forms || "").split(" ").includes(id))) return;
			e.preventDefault();
		}
		early.push(e);
	};
	const kinds = ["click", "input", "change", "submit", "keydown"];
	const listen = (f) => kinds.forEach((on) => f(on, keep, true));
	listen(addEventListener);
	// Without a list, the next page is there and its code isn't.
	addEventListener("goweb-early", ({ detail }) => {
		listen(detail ? removeEventListener : addEventListener);
		if (detail) detail.push(...early.splice(0));
	});
}
