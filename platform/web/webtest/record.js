// Records every step of a page that was built with tracing on. A step is
// [name, input, effects, state], with the values written as Go would show them.
(() => {
	const steps = (globalThis.gowebSteps = []);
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
				if (Array.isArray(v)) return v.map(show);
				if (v instanceof Map) {
					const all = [...v];
					// Several pointers can lead to the same value, and other keys have no name.
					if (v.id || all.some(([k]) => typeof k == "object")) return { $keys: all.map(([k, x]) => [show(k), show(x)]) };
					return Object.fromEntries(all.map(([k, x]) => [show(String(k)), show(x)]));
				}
				// A Go slice knows whether it is nil.
				if (v.toJSON) return v.toJSON()?.map(show) ?? null;
				// A pointer to what is neither a struct nor an array leads to it by its property $.
				if ("$" in v && (v.constructor === Object || !Object.keys(v).includes("$"))) return show(v.$);
				if ("$" in v) {
					// What an interface holds. The page only knows the name of its type if it
					// was built for this.
					const type = v.$name ?? null;
					return type?.startsWith("*json.") ? { $type: type } : { $type: type, $: show(v.$) };
				}
				return Object.fromEntries(Object.keys(v).map((k) => [k, show(v[k])]));
		}
		return v;
	};
	addEventListener("goweb", (e) => steps.push(show(e.detail)));
})();
