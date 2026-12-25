// Asks again for the code that opens a page, after a quarter of a second and
// after two more, when it did not arrive or was changed on the way. The address is
// a new one each time, because browsers keep a damaged file, and remember that a
// module failed.
{
	const waits = [250, 2000];
	let first;
	addEventListener("error", ({ target: t }) => {
		if (t.id != "goweb-code" || !waits.length) return;
		first ||= t.src;
		setTimeout(() => {
			const { id, type, integrity } = t;
			const src = first + (first.includes("?") ? "&" : "?") + "retry=" + Date.now();
			t.replaceWith(Object.assign(document.createElement("script"), { id, type, integrity, src }));
		}, waits.shift());
	}, true);
}
