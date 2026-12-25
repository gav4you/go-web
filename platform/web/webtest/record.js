// Records every step of a page that was built with tracing on. A step is
// [name, input, effects, state], with the values written as Go would show them.
(() => {
	const steps = (globalThis.gowebSteps = []);
	const show = (v) => {
		switch (typeof v) {
			case "number":
				return Number.isFinite(v) && !Object.is(v, -0) ? v : Object.is(v, -0) ? "-0" : String(v);
			case "bigint":
				return v + "n";
			case "string":
				if (v.isWellFormed && !v.isWellFormed()) throw Error("the page holds half a character");
				return v;
			case "function":
				return "func";
			case "undefined":
				return "undefined";
			case "object":
				if (v === null) return null;
				if (Array.isArray(v)) return v.map(show);
				if (v instanceof Map) return Object.fromEntries([...v].map(([k, x]) => [String(k), show(x)]));
				// A Go slice knows whether it is nil.
				if (v.toJSON) return v.toJSON()?.map(show) ?? null;
				const keys = Object.keys(v);
				if (keys.length == 1 && keys[0] == "Error") return "error";
				return Object.fromEntries(keys.map((k) => [k, show(v[k])]));
		}
		return v;
	};
	addEventListener("goweb", (e) => steps.push(show(e.detail)));
})();
