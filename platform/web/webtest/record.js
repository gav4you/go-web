// Records every step of a page that was built with tracing on. A step is
// [name, input, effects, state], with the values written as Go would show them.
(() => {
	// WebKit's driver runs this once more in the same page when a link leads to a file or a mail.
	if (globalThis.gowebSteps) return;
	const steps = (globalThis.gowebSteps = []);
	// What is being written, from the outside in. Something can lead back to a thing that it is
	// a part of, see Dump in webtest.go.
	const path = [];
	// Two slices are the same if they are the same part of the same list a. An old library can give
	// every list a function toJSON, too, but no a.
	const same = (x, v) => x === v || (x.a && x.toJSON && v.toJSON && x.a === v.a && x.o === v.o && x.n === v.n);
	const inside = (v, f) => {
		const i = path.findIndex((x) => same(x, v));
		if (i >= 0) return { $up: path.length - i };
		path.push(v);
		try {
			return f();
		} finally {
			path.pop();
		}
	};
	const show = (v) => {
		switch (typeof v) {
			case "number":
				return v === 0 && 1 / v < 0 ? "-0" : Number.isFinite(v) ? v : String(v);
			case "bigint":
				return v + "n";
			case "string":
				// A byte that is no letter, see loose.go in package emit. JSON can't have one.
				v = v.replace(/[\udc80-\udcff]/gu, "\ufffd");
				if (v.isWellFormed && !v.isWellFormed()) throw Error("the page holds half a character");
				return v;
			case "function":
				return "func";
			case "undefined":
				return "undefined";
			case "object":
				if (v === null) return null;
				if (Array.isArray(v)) return inside(v, () => v.map(show));
				if (v instanceof Map)
					return inside(v, () => {
						const all = [...v];
						// Several pointers can lead to the same value, and other keys have no name.
						if (v.id || all.some(([k]) => typeof k == "object")) return { $keys: all.map(([k, x]) => [show(k), show(x)]) };
						return Object.fromEntries(all.map(([k, x]) => [show(String(k)), show(x)]));
					});
				// A Go slice knows whether it is nil.
				if (v.toJSON) return inside(v, () => v.toJSON()?.map(show) ?? null);
				// A channel, see $chan in channels.go of package emit.
				if (typeof v.z == "function" && v.b && v.s && v.r) return { $chan: [v.m, v.n] };
				// A pointer to what is neither a struct nor an array leads to it by its property $.
				if ("$" in v && (v.constructor === Object || !Object.keys(v).includes("$"))) return show(v.$);
				if ("$" in v) {
					// What an interface holds. The page only knows the name of its type if it
					// was built for this.
					const type = v.$name ?? null;
					return type?.startsWith("*json.") ? { $type: type } : { $type: type, $: show(v.$) };
				}
				// A Timer or Ticker of package time has its next moment in r, see $rings in turns.go.
				return inside(v, () => Object.fromEntries(Object.keys(v).filter((k) => k != "r" || !("initTimer" in v || "initTicker" in v)).map((k) => [k, show(v[k])])));
		}
		return v;
	};
	addEventListener("goweb", (e) => steps.push(show(e.detail)));
})();
