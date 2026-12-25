// Runs in the page. It makes random forms, twice each: one for the browser to send, and one for page code.
{
	const names = ["a", "b", "c", "a[]", "", " ", "__proto__", "constructor", "id", "action", "submit", "elements", "length", "1", "0", "ä ö", "x&y=z+%41", "_charset_", "isindex", "line\nbreak", "cr\rhere", "crlf\r\nhere", "🙂"];
	const values = ["", "one", "two words", "a&b=c+d%20", "line\nbreak", "cr\ronly", "crlf\r\nboth", "\n\nstart", "tab\there", "<b>&amp;</b>", "\u2028sep", "日本語", "🙂", "\ud800lone", "\udc00", "0", "nul\0byte", "é e\u0301", "'\"`", " space "];
	const types = ["text", "search", "url", "tel", "email", "password", "number", "range", "date", "month", "week", "time", "datetime-local", "color", "checkbox", "checkbox", "radio", "radio", "hidden", "submit", "image", "reset", "button"];
	// Browsers correct what stands in these.
	const usual = { number: ["1", "-2.5", "1e3", "x"], range: ["7", "500"], date: ["2026-12-25", "x"], month: ["2026-12"], week: ["2026-W52"], time: ["12:30"], "datetime-local": ["2026-12-25T12:30"], color: ["#ff0000", "red"], email: ["a@b.test", " a@b.test "], url: ["http://a.test/", " x "] };

	const escape = (s) => s.replace(/&/g, "&amp;").replace(/"/g, "&quot;").replace(/</g, "&lt;").replace(/\r/g, "&#13;").replace(/\n/g, "&#10;").replace(/\0/g, "");
	const wait = async (ok, ms) => {
		for (const end = Date.now() + ms; Date.now() < end; await new Promise((yes) => setTimeout(yes, 2))) if (ok()) return true;
		return false;
	};
	const title = () => {
		try {
			return frames[0].document.title;
		} catch {
			return ""; // while the frame changes
		}
	};
	const [plain, form, sent] = ["plain", "form", "sent"].map((id) => document.getElementById(id));

	window.tryForms = async (count, seed) => {
		const random = (n) => {
			seed = (Math.imul(seed, 1103515245) + 12345) >>> 0;
			return (seed >>> 8) % n;
		};
		const pick = (list) => list[random(list.length)];
		const list = (n, make) => Array.from({ length: n }, make).join("");
		const one = (n, text) => (random(n) ? "" : text); // one time in n
		const field = () => {
			const name = one(8, " ") ? "" : ` name="${escape(pick(names))}"`;
			const more = name + one(12, " disabled") + one(15, " readonly") + one(15, ' dirname="dir"') + one(20, ' form="other"');
			const option = () => `<option${random(3) ? ` value="${escape(pick(values))}"` : ""}${one(3, " selected")}${one(6, " disabled")}>${escape(pick(values))}</option>`;
			const type = pick(types);
			switch (random(8)) {
				case 0:
					return `<textarea${more}>${escape(pick(values))}</textarea>`;
				case 1:
					return `<select${more}${one(2, " multiple")}>${list(random(5), option)}</select>`;
				case 2:
					return `<button${more} value="${escape(pick(values))}"${one(4, ` type="${pick(["button", "reset", "submit"])}"`)}>${escape(pick(values))}</button>`;
				case 3:
					return `<fieldset${one(3, " disabled")}><legend>${field()}</legend>${field()}${field()}</fieldset>`;
				default:
					return `<input type="${type}"${more}${random(6) ? ` value="${escape(pick(usual[type] || values))}"` : ""}${/checkbox|radio/.test(type) ? one(2, " checked") : ""}>`;
			}
		};
		plain.noValidate = form.noValidate = true;
		const forms = [];
		for (let i = 1; i <= count; i++) {
			const start = Date.now();
			const html = list(1 + random(6), field) + '<button name="last" value="last">Send</button>';
			forms.push(html);
			plain.innerHTML = form.innerHTML = html;
			// A program can write what HTML can't: half of a character, or the number 0 as one.
			const [which, text] = [random(20), pick(values)];
			for (const f of [plain, form]) {
				const fields = f.querySelectorAll("input[type=text], textarea");
				if (fields[which]) fields[which].value = text;
			}
			// Both forms are sent with the same button, or without one. A field can hide what a form has itself.
			const buttons = (f) => [...f.querySelectorAll("button, input")].filter((b) => /^(submit|image)$/.test(b.type) && b.form == f && !b.matches(":disabled"));
			const n = random(buttons(form).length + 1);
			const press = (f) => (buttons(f)[n] ? buttons(f)[n].click() : HTMLFormElement.prototype.requestSubmit.call(f));
			plain.setAttribute("action", "/plain/" + i);
			press(plain);
			await wait(() => title() == i, 5000);
			press(form);
			if (!(await wait(() => sent.textContent == i, 5000))) break;
			// Firefox opens only 200 addresses in 10 seconds.
			await wait(() => Date.now() - start > 60, 1000);
		}
		return forms;
	};
}
