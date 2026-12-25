// What a page does before its code is there. This script stands in the page, so it
// runs at once.
{
	// When the code that opens the page doesn't arrive, or was changed on the way, the
	// page asks for it again after a quarter of a second, and after two more. The
	// address is a new one each time, because browsers keep a damaged file, and
	// remember that a module failed.
	const waits = [250, 2000];
	let src;
	addEventListener("error", ({ target: t }) => {
		if (t.id != "goweb-code" || !waits.length) return;
		src ||= t.src;
		setTimeout(() => {
			const again = document.createElement("script");
			for (const { name, value } of t.attributes) again.setAttribute(name, value);
			again.src = src + (src.includes("?") ? "&" : "?") + "retry=" + Date.now();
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
