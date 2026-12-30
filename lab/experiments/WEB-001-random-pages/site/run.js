// Runs one page, in Node.js or in a browser, and returns what it wrote down until it was done or stopped.
const bits = new DataView(new ArrayBuffer(8));
const hex = (at) => bits.getUint32(at).toString(16).padStart(8, "0");
const say = ({ Kind, Int, Float, Text, Bool }) => {
	const type = typeof [Int, Float, Text, Bool][Kind];
	if (Kind == 0 && type == "bigint" && !Number.isSafeInteger(Number(Int))) return String(Int); // since version 0673984
	if (type != ["number", "number", "string", "boolean"][Kind]) return "a value of type " + type;
	// Firefox 79 sometimes says that Object.is(0, -0), see WEB-030.
	if (Kind == 0) return Int === 0 && 1 / Int < 0 ? "integer -0" : Number.isSafeInteger(Int) ? String(Int) : "integer " + Int;
	// A byte that is no part of a letter is 0xDC00 and the byte. JSON would hide it.
	if (Kind == 2) return /\p{Cs}/u.test(Text) ? "broken text " + Text.replace(/\p{Cs}/gu, (c) => "⟪" + (c.charCodeAt() - 0xdc00).toString(16) + "⟫") : "text " + Text;
	if (Kind == 3) return String(Bool);
	bits.setFloat64(0, Float);
	return "float " + (Number.isNaN(Float) ? "NaN" : hex(0) + hex(4));
};

export const run = async (load) => {
	const result = { Notes: [], Stopped: "" };
	const stop = (e) => { e?.say?.(); result.Stopped = e?.constructor == Error ? e.message || "stopped" : "JavaScript: " + e; };
	const later = {}; // the modules that load later, by the names of their packages
	let state;
	globalThis["a module"] = (name, module) => (later[name] = { module });
	globalThis["a page"] = (page) => { // no page can change something with this name
		state = page.state;
		try {
			page.start?.();
			for (const [name, run] of page.actions) {
				if (typeof run == "string") (later[run].actions ??= later[run].module(page.shared).actions)[name](state, page.browser, page.event());
				else run(state, page.browser, page.event());
			}
		} catch (e) {
			stop(e);
		}
	};
	await load().catch(stop);
	if (state) {
		const { a, o, n } = state.Notes;
		result.Notes = Array.from({ length: n }, (_, i) => say(a[o + i]));
	}
	return result;
};
