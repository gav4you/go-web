// Takes the place of web.js in the page of package grid: it runs every case and
// compares it with what native Go gave.
export default async (page) => {
	// Where page code may stop earlier than Go, or stop at all. The guide in package
	// emit says why.
	const limits = ["too large for exact arithmetic", "wraps around in Go", "doesn't fit the integer type", "not valid UTF-8", "slicing past the length"];
	const found = { functions: 0, cases: 0, stops: 0, limits: {}, newer: 0, differences: [], different: 0 };
	const bits = new DataView(new ArrayBuffer(8));
	// The same values as in package native. Anything of another type gets its name.
	const note = ({ Kind, Int, Float, Text, Bool }) => {
		const type = typeof [Int, Float, Text, Bool][Kind];
		if (type != ["number", "number", "string", "boolean"][Kind]) return "a value of type " + type;
		if (Kind == 0) return Object.is(Int, -0) ? "integer -0" : Number.isSafeInteger(Int) ? Int : "integer " + Int;
		if (Kind == 2) return "text " + Text;
		if (Kind == 3) return Bool;
		bits.setFloat64(0, Float);
		return "float " + (Number.isNaN(Float) ? "7ff8000000000000" : bits.getBigUint64(0).toString(16).padStart(16, "0"));
	};
	try {
		const { cases, unassigned } = await (await fetch("go.json")).json();
		// Which characters have another case depends on the version of Unicode. So they
		// may differ where Go or the browser doesn't know one of them yet.
		const strange = (x) => [...x].some((c) => /\p{Cn}/u.test(c) || unassigned.some(([from, to]) => from <= c.codePointAt(0) && c.codePointAt(0) <= to));
		const newer = (a, b) => {
			const [here, there] = [new Set(a), new Set(b)];
			const only = [...here.symmetricDifference(there)];
			return only.every(strange) && only.length;
		};
		const { state, browser, actions, event } = page;
		const none = state.Notes;
		let rest = performance.now();
		for (const [name, run] of actions) {
			found.functions++;
			for (const [number, [stops, ...want]] of cases[name].entries()) {
				found.cases++;
				let why = "";
				state.Notes = none;
				try {
					run(state, browser, Object.assign(event(), { Name: name, Num: number }));
				} catch (e) {
					why = e.message || "stopped";
				}
				const { a, o, n } = state.Notes;
				const got = Array.from({ length: n }, (_, i) => note(a[o + i]));
				const begins = got.every((x, i) => x === want[i]);
				const limit = limits.find((text) => why.includes(text));
				if (begins && got.length == want.length && !!why == stops) {
					if (stops) found.stops++;
				} else if (begins && limit) {
					found.limits[limit] = (found.limits[limit] ?? 0) + 1;
				} else if (name == "unicode" && !why && newer(got, want)) {
					found.newer += newer(got, want);
				} else {
					found.different++;
					if (found.differences.length < 50) found.differences.push(`${name} ${number}: Go ${JSON.stringify(want)}${stops ? " and stops" : ""}, here ${JSON.stringify(got)} ${why}`);
				}
			}
			if (performance.now() - rest > 100) {
				await new Promise((done) => setTimeout(done));
				rest = performance.now();
			}
		}
		if (found.functions != Object.keys(cases).length) throw Error("some functions are missing");
	} catch (e) {
		found.differences.push(String(e.stack ?? e));
	}
	globalThis.grid = found;
};
