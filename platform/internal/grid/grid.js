// Takes the place of web.js in the page of package grid: it runs every case and
// compares it with what native Go gave.
export default async (page) => {
	// Where page code may stop earlier than Go, or stop at all. The guide in package
	// emit says why.
	const limits = ["doesn't fit the integer type", "how much room there is", "the bits of NaN"];
	const found = { functions: 0, cases: 0, stops: 0, limits: {}, differences: [], different: 0 };
	const bits = new DataView(new ArrayBuffer(8));
	let full; // whether go.json has long texts, and not only their sums
	const sum = (text) => {
		let sum = 2166136261;
		for (let i = 0; i < text.length; i++) sum = Math.imul(sum ^ text.charCodeAt(i), 16777619);
		return text.length + " letters with the sum " + (sum >>> 0);
	};
	// The same values as in package native. Anything of another type gets its name.
	const note = ({ Kind, Int, Float, Text, Bool, Any }) => {
		if (Kind == 4) return "type " + (Any === null ? "nil" : Any.$name);
		const type = typeof [Int, Float, Text, Bool][Kind];
		// Only an integer that doesn't fit a number may be a BigInt.
		if (Kind == 0 && type == "bigint") return (Number.isSafeInteger(Number(Int)) ? "small integer " : "integer ") + Int;
		if (Kind == 5) return full ? "text " + Text : sum(Text);
		if (type != ["number", "number", "string", "boolean"][Kind]) return "a value of type " + type;
		if (Kind == 0) return Int === 0 && 1 / Int < 0 ? "integer -0" : Number.isSafeInteger(Int) ? Int : "rounded integer " + Int;
		if (Kind == 2) return "text " + Text;
		if (Kind == 3) return Bool;
		bits.setFloat64(0, Float);
		return "float " + (Number.isNaN(Float) ? "7ff8000000000000" : bits.getBigUint64(0).toString(16).padStart(16, "0"));
	};
	// Leaves only the lines of long texts that differ.
	const lines = (want, got) => {
		for (const [i, text] of got.entries()) {
			const a = String(want[i]).split("\n"), b = String(text).split("\n");
			if (a.length < 3 || a.length != b.length) continue;
			const other = a.map((_, n) => n).filter((n) => a[n] !== b[n]);
			want[i] = other.map((n) => n + ": " + a[n]).join("\n");
			got[i] = other.map((n) => n + ": " + b[n]).join("\n");
		}
	};
	try {
		const go = await (await fetch("go.json")).json();
		const { cases } = go;
		full = go.full;
		const { state, browser, actions, event } = page;
		page.start();
		const none = state.Notes;
		const { turn } = page;
		// On a page with goroutines, a case can wait for others, and some wait for good. This gives
		// what the case stopped with in a list.
		const asleep = "all goroutines are asleep";
		const wait = (f, stops) =>
			new Promise((done) => {
				let late;
				const end = (...list) => (clearTimeout(late), (late = 0), done(list));
				turn.go = () => turn();
				turn(function* () {
					try {
						yield* f() ?? [];
						end();
					} catch (e) {
						end(e);
					}
				});
				if (late !== 0) late = setTimeout(end, stops == asleep ? 0 : 5000, asleep);
			});
		let rest = performance.now();
		for (const [name, run] of actions) {
			found.functions++;
			for (const [number, [stops, ...want]] of cases[name].entries()) {
				found.cases++;
				let why, words;
				state.Notes = none;
				try {
					const go = () => run(state, browser, Object.assign(event(), { Name: name, Num: number }));
					if (!turn) go();
					else for (const e of await wait(go, stops)) throw e;
				} catch (e) {
					e.say?.(); // web.js asks for the text of a panic, too
					// JavaScript has words of its own for a nil pointer.
					why = words = String(e.message ?? e).replace(/^runtime error: /, "");
					if (e instanceof TypeError) why = "invalid memory address or nil pointer dereference";
				}
				const { a, o, n } = state.Notes;
				const got = Array.from({ length: n }, (_, i) => note(a[o + i]));
				const begins = got.every((x, i) => x === want[i]);
				const limit = limits.find((text) => why?.includes(text));
				const stopped = why !== undefined;
				if (begins && got.length == want.length && (typeof stops == "string" ? why === stops : stopped == stops)) {
					if (stopped) found.stops++;
				} else if (begins && limit) {
					found.limits[limit] = (found.limits[limit] ?? 0) + 1;
				} else {
					found.different++;
					if (full) lines(want, got);
					if (found.differences.length < 50) found.differences.push(`${name} ${number}: Go ${JSON.stringify(want)}${stops === false ? "" : " and stops " + stops}, here ${JSON.stringify(got)}${stopped ? " and stops " + words : ""}`);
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
