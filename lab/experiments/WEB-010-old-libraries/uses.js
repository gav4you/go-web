// Writes into the page which of the browser's own functions are called from now on. A name such as
// Array.prototype.map says where the function is, and "new Map" that something was made with it.
(() => {
	const { apply, construct, getOwnPropertyDescriptor: look, defineProperty: put } = Reflect;
	const page = document.documentElement, write = page.setAttribute;
	const seen = Object.create(null);
	let all = "", ready = false;
	const note = (name) => {
		if (!ready || seen[name]) return;
		seen[name] = true;
		apply(write, page, ["data-uses", (all += (all && ";") + name)]);
	};
	const watch = (owner, key, name) => {
		const d = look(owner, key);
		if (typeof d?.value != "function" || !d.configurable) return;
		put(owner, key, {
			...d,
			value: new Proxy(d.value, {
				apply: (f, self, list) => (note(name), apply(f, self, list)),
				construct: (f, list, target) => (note("new " + name), construct(f, list, target)),
			}),
		});
	};
	const names = (o) => Object.getOwnPropertyNames(o).filter((key) => key != "constructor");
	const globals = names(window).filter((name) => /^[A-Za-z]\w*$/.test(name) && "value" in look(window, name));
	const values = globals.map((name) => [name, look(window, name).value]);
	for (const [name, value] of values) {
		if (typeof value != "function" && !/^(Math|JSON|Reflect|Intl)$/.test(name)) continue;
		for (const key of names(value)) watch(value, key, name + "." + key);
		if (typeof value == "function" && value.prototype) for (const key of names(value.prototype)) watch(value.prototype, key, name + ".prototype." + key);
	}
	for (const [name] of values) watch(window, name, name);
	ready = true;
})();
