// Runs the pages of this website in JavaScriptCore, the engine of Safari, without a browser: cd DIR && jsc -m jsc.js
// On Linux, jsc is in the package libjavascriptcoregtk-bin. A page may ask for two things that only a browser has,
// and gets them from here.
class TextEncoder {
	encode(s) {
		const bytes = [];
		for (const c of s.toWellFormed()) {
			const p = c.codePointAt(0), more = p < 0x80 ? 0 : p < 0x800 ? 1 : p < 0x10000 ? 2 : 3;
			bytes.push(more ? 0xff00 >> more + 1 & 0xff | p >> 6 * more : p);
			for (let i = more - 1; i >= 0; i--) bytes.push(0x80 | p >> 6 * i & 0x3f);
		}
		return Uint8Array.from(bytes);
	}
}

class TextDecoder {
	constructor(name, { fatal, ignoreBOM }) {
		if (!fatal || !ignoreBOM) throw new Error("this one is always strict, and keeps a mark at the beginning");
	}
	decode(bytes) {
		const strict = (ok) => { if (!ok) throw new TypeError("not UTF-8"); };
		let s = "";
		for (let i = 0; i < bytes.length;) {
			const b = bytes[i++], more = b < 0x80 ? 0 : b >> 5 == 6 ? 1 : b >> 4 == 14 ? 2 : b >> 3 == 30 ? 3 : -1;
			strict(more >= 0 && i + more <= bytes.length);
			let p = more ? b & 0x3f >> more : b;
			for (const end = i + more; i < end; i++) {
				strict(bytes[i] >> 6 == 2);
				p = p << 6 | bytes[i] & 0x3f;
			}
			strict(p >= [0, 0x80, 0x800, 0x10000][more] && p <= 0x10ffff && p >> 11 != 27);
			s += String.fromCodePoint(p);
		}
		return s;
	}
}

for (const [name, value] of Object.entries({ TextEncoder, TextDecoder })) globalThis[name] ??= value;
const { all } = await import("./all.js");
const answer = await all((file) => JSON.parse(readFile(file)), (file) => import(file), () => {});
for (const text of answer.differences) print(text);
print(`${answer.pages} pages, ${answer.notes} values, ${answer.stops} stops, ${answer.differences.length} differences`);
