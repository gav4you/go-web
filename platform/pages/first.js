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
			const { id, type, integrity } = t;
			const again = { id, type, integrity, src: src + (src.includes("?") ? "&" : "?") + "retry=" + Date.now() };
			t.replaceWith(Object.assign(document.createElement("script"), again));
		}, waits.shift());
	}, true);

	// Clicks wait for the page's code, which asks for them when it has opened the page.
	const early = [];
	const keep = (e) => early.push(e);
	addEventListener("click", keep, true);
	addEventListener("goweb-clicks", ({ detail }) => {
		removeEventListener("click", keep, true);
		early.splice(0).forEach(detail);
	});
}
