// What a page does before its code is there. This script stands in the page, so it
// runs at once. It is written for browsers, too, that are too old for the code.
{
	// When the code that opens the page doesn't arrive, or was changed on the way, the
	// page asks for it again after a quarter of a second, and after two more. The
	// address is a new one each time, because browsers keep a damaged file, and
	// remember that a module failed.
	const waits = [250, 2000];

	//goweb:if report
	// The server hears of the first thing that goes wrong with the page's code: it
	// stopped, this browser can't read it, or it doesn't come.
	let told;
	addEventListener("error", ({ target: t, message, filename, lineno, colno, error }) => {
		const lost = t.id == "goweb-code" && !waits.length;
		if (told || !(lost || /-[0-9a-f]{16}\.js/.test(filename))) return;
		told = true;
		const what = lost ? "The code of the page didn't come: " + t.src : String(error || message);
		const stack = (error && error.stack) || (lost ? "" : filename + ":" + lineno + ":" + colno);
		navigator.sendBeacon(document.getElementById("goweb-code").dataset.report, (stack.includes(what) ? stack : what + "\n" + stack).slice(0, 10000));
	}, true);
	//goweb:end

	let src;
	// A page can demand that addresses of scripts come from a policy with a name.
	let policy;
	addEventListener("error", ({ target: t }) => {
		if (t.id != "goweb-code" || !waits.length) return;
		if (location.protocol == "file:") return console.error("This page was opened from the disk. Its code runs only when it comes from a web server.");
		src = src || t.src;
		setTimeout(() => {
			const again = document.createElement("script");
			for (const { name, value } of t.attributes) if (name != "src") again.setAttribute(name, value);
			// Browsers show this attribute empty.
			again.nonce = t.nonce;
			let next = src + (src.includes("?") ? "&" : "?") + "retry=" + Date.now();
			try {
				policy = policy || trustedTypes.createPolicy("goweb-first", { createScriptURL: (x) => x });
				next = policy.createScriptURL(next);
			} catch (e) {}
			again.src = next;
			t.replaceWith(again);
		}, waits.shift());
	}, true);

	// What people click, type, choose and send waits for the page's code, which asks
	// for it when it starts. The browser would send a form that only page code
	// understands to the page's own address, and what was written there would be gone.
	const early = [];
	const keep = (e) => {
		if (e.type == "submit") {
			const forms = document.getElementById("goweb-code").dataset.forms || "";
			if (!forms.split(" ").includes(e.target.getAttribute("id"))) return;
			e.preventDefault();
		}
		early.push(e);
	};
	const kinds = ["click", "input", "change", "submit", "keydown"];
	for (const on of kinds) addEventListener(on, keep, true);
	addEventListener("goweb-early", ({ detail }) => {
		for (const on of kinds) removeEventListener(on, keep, true);
		detail.push(...early.splice(0));
	});
}
