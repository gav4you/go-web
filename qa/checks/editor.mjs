// An editor with bold text, dialogs, what a computer can do, and WebSockets. The small pages
// are those of internal/conform/parts/editor.go.
import { createHash } from "node:crypto";
import { eventually, is, NotHere, ok, until } from "../lib.mjs";
import { send } from "./events.mjs";
import { compare } from "./parts.mjs";

/** Waits until the editor has told this text and these looks. */
const tells = async (page, text, on) => {
	const now = () => page.evaluate(() => [document.getElementById("text").textContent, document.getElementById("on").textContent]);
	await until(page, `the editor telling ${text} and ${on}`, ([text, on]) => document.getElementById("text").textContent == text && (on == null || document.getElementById("on").textContent == on), [text, on]).catch(async (e) => {
		throw Error(`${e.message}: it tells ${JSON.stringify(await now())}, and has ${await page.evaluate(() => editor.innerHTML)}`);
	});
};

/** Writes at the cursor, as somebody does. */
const write = (page, text) => page.evaluate((text) => void document.execCommand("insertText", false, text), text);

/** Selects these words in the editor. */
const mark = (page, words) =>
	page.evaluate((words) => {
		const all = document.createTreeWalker(editor, NodeFilter.SHOW_TEXT);
		for (let x; (x = all.nextNode()); ) {
			const at = x.data.indexOf(words);
			if (at >= 0) return getSelection().setBaseAndExtent(x, at, x, at + words.length);
		}
		throw Error("the editor doesn't have " + words);
	}, words);

const press = (page, value, where = "looks") => page.click(`#${where} [value="${value}"]`);

const paste = (page, data) =>
	page.evaluate((data) => {
		const clipboardData = new DataTransfer();
		for (const type in data) clipboardData.setData(type, data[type]);
		const e = new ClipboardEvent("paste", { bubbles: true, cancelable: true, clipboardData });
		// Firefox 79 takes what it gets, and older versions of other browsers don't.
		if (!e.clipboardData) Object.defineProperty(e, "clipboardData", { value: clipboardData });
		return editor.dispatchEvent(e);
	}, data);

const evil = `<meta charset="utf-8"><style>p { color: red }</style><p style="position: fixed" onclick="hit = 1"><b style="font-weight: 700">fat</b> <span style="font-style: italic">thin</span><script>hit = 2</script><img src="x:" onerror="hit = 3"></p>
<table><tr><td>a</td><td>b</td></tr></table><ul><li><p>c</p><ul><li>d</li></ul></li></ul><p><a href="javascript:hit=4" onclick="hit = 5">e</a> <a href="https://example.org/">f</a></p>`;

const edit = async (page) => {
	const one = (html) => `<p>Bring ${html} lamps</p>`;
	is(await page.evaluate(() => shown.innerHTML), `<h2>A &amp; B</h2><p>one <a href="https://example.org/?a=1&amp;b=2">two</a> &lt;script&gt;x&lt;/script&gt;</p>`, "a text from the server");
	is(await page.evaluate(() => [editor.getAttribute("role"), editor.isContentEditable]), ["textbox", true], "the editor");
	await page.click("#editor");
	await write(page, "Bring two lamps");
	await tells(page, one("two"), "");
	for (const look of ["strong", "em", "u", "s"]) {
		await mark(page, "two");
		await press(page, look);
		await tells(page, one(`<${look}>two</${look}>`), look);
		is(await page.evaluate(() => [shown.innerHTML, bold.getAttribute("aria-pressed"), document.activeElement.id]), [one(`<${look}>two</${look}>`), `${look == "strong"}`, "editor"], "what the page shows of it");
		await mark(page, "two");
		await press(page, look);
		await tells(page, one("two"), "");
	}
	await mark(page, "two");
	await press(page, "strong");
	await press(page, "em");
	await tells(page, one("<strong><em>two</em></strong>"), "strong em");
	await mark(page, "two");
	await press(page, "plain");
	await tells(page, one("two"), "");
	for (const block of ["h2", "h3", "ul", "ol"]) {
		await mark(page, "lamps");
		await press(page, block);
		await tells(page, /l/.test(block) ? `<${block}><li>Bring two lamps</li></${block}>` : `<${block}>Bring two lamps</${block}>`, block);
		if (block == "h3") await press(page, "ol");
		if (block == "h3") await tells(page, "<ol><li>Bring two lamps</li></ol>", "ol");
		if (block == "h3") await press(page, "h2");
		if (block == "h3") await tells(page, "<h2>Bring two lamps</h2>", "h2");
		await press(page, block == "h3" ? "h2" : block);
		await tells(page, one("two"), "");
	}
	// The cursor is in another field while somebody writes the address.
	const link = async (address) => {
		await page.fill("#address", address);
		await page.click("#lead");
	};
	await mark(page, "two");
	await link("example.org/?a=1&b=2");
	await tells(page, one(`<a href="https://example.org/?a=1&amp;b=2">two</a>`), "a");
	await link("ann@example.org");
	await tells(page, one(`<a href="mailto:ann@example.org">two</a>`), "a");
	await link("");
	await tells(page, one("two"), "");
	await link("javascript:alert(1)");
	await until(page, "refusing this address", () => out.textContent == "no address");
	await page.evaluate(() => getSelection().setBaseAndExtent(editor.firstChild, 0, editor.firstChild, 0));
	await link("/lamps");
	await tells(page, `<p><a href="/lamps">/lamps</a>Bring two lamps</p>`);
	await press(page, "set");
	await until(page, "the new text", () => editor.innerHTML == "<p>new <em>text</em></p>");
	// The next lines.
	await page.evaluate(() => {
		editor.focus();
		getSelection().selectAllChildren(editor.lastChild);
		getSelection().collapseToEnd();
		document.execCommand("insertParagraph");
		document.execCommand("insertText", false, "last");
		document.execCommand("insertLineBreak");
		document.execCommand("insertText", false, "line");
	});
	await eventually("two paragraphs", async () => /^<p>new <em>text<\/em><\/p><p>(<em>last<br>line<\/em>|<em>last<\/em><br><em>line<\/em>|last<br>line)<\/p>$/.test(await page.evaluate(() => document.getElementById("text").textContent)));
	is(await page.evaluate(() => document.getElementById("plain").textContent), "new text\nlast\nline", "the words without their look");
	// What another program has put on the clipboard.
	await page.evaluate(() => void getSelection().selectAllChildren(editor));
	is(await paste(page, { "text/html": evil, "text/plain": "no" }), false, "the browser's own way to paste");
	const pasted = `<p><strong>fat</strong> <em>thin</em></p><p>a b</p><ul><li>c</li><li>d</li></ul><p>e <a href="https://example.org/">f</a></p>`;
	await tells(page, pasted);
	is(await page.evaluate(() => [globalThis.hit, editor.querySelectorAll("script, img, style, table, [onclick], [style*=position]").length, shown.innerHTML]), [null, 0, pasted], "what came with the text");
	await page.evaluate(() => void getSelection().selectAllChildren(editor));
	await paste(page, { "text/plain": "a <b>\r\nc" });
	await eventually("the lines without a look", async () => (await page.evaluate(() => document.getElementById("plain").textContent)) == "a <b>\nc");
	// Words in the middle of a line stay there.
	await press(page, "set");
	await until(page, "the new text", () => editor.innerHTML == "<p>new <em>text</em></p>");
	await mark(page, "new");
	await paste(page, { "text/html": "<b>old</b>" });
	await tells(page, "<p><strong>old</strong> <em>text</em></p>");
	// Nothing is left.
	await page.evaluate(() => {
		getSelection().selectAllChildren(editor);
		document.execCommand("delete");
	});
	await tells(page, "");
	await write(page, "again");
	await eventually("the next text", async () => (await page.evaluate(() => document.getElementById("plain").textContent)) == "again");
};

/** Answers what would ask a visitor, and notes what the page wanted. */
const answers = () => {
	const asked = (globalThis.asked = []);
	const put = (target, name, value) => Object.defineProperty(target, name, { value, configurable: true });
	const place = (latitude, accuracy) => ({ coords: { latitude, longitude: 34.78, accuracy } });
	put(navigator, "geolocation", {
		getCurrentPosition: (yes, no, { timeout }) => (asked.push("locate " + timeout), (globalThis.nowhere ? no({ code: 1 }) : yes(place(32.085, 12.4)))),
		watchPosition: (yes, no) => (yes(place(1, 1)), no({ code: 2 }), (globalThis.moves = () => yes(place(-2.5, 3))), 7),
		clearWatch: (id) => asked.push("clear " + id),
	});
	class Shown {
		static permission = "default";
		static requestPermission = async () => (Shown.permission = globalThis.nowhere ? "denied" : "granted");
		constructor(title, { body }) {
			asked.push(title + ": " + body);
			globalThis.note = this;
		}
		close() {
			asked.push("closed");
		}
	}
	put(globalThis, "Notification", Shown);
	put(navigator, "share", async ({ title, text, url }) => {
		asked.push([title, text, new URL(url).pathname].join(", "));
		if (globalThis.nowhere) throw new DOMException("", "AbortError");
	});
	put(navigator, "clipboard", { readText: async () => "a\r\nb" });
	put(globalThis, "print", () => asked.push("print"));
	put(navigator, "wakeLock", { request: async (what) => (asked.push("awake"), { release: async () => asked.push("asleep") }) });
	put(Element.prototype, "requestFullscreen", async function () {
		asked.push("full " + this.id);
		put(document, "fullscreenElement", this);
	});
	put(document, "exitFullscreen", async () => asked.push("small"));
	HTMLAnchorElement.prototype.click = function () {
		asked.push("save " + this.download);
		fetch(this.href).then(async (r) => (globalThis.saved = [...new Uint8Array(await r.arrayBuffer())]));
	};
};

/** Talks with a page on a WebSocket. It answers each text, and hangs up after "bye". */
const sockets = (site) => {
	site.tries = 0;
	site.socket = (request, socket) => {
		if (++site.tries == 1) return socket.destroy();
		const key = createHash("sha1").update(request.headers["sec-websocket-key"] + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11").digest("base64");
		socket.write(`HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: ${key}\r\n\r\n`);
		const say = (text, kind = 1) => {
			const body = Buffer.from(text);
			socket.write(Buffer.concat([Buffer.from([0x80 | kind, body.length]), body]));
		};
		say(request.url);
		let rest = Buffer.alloc(0);
		socket.on("data", (data) => {
			rest = Buffer.concat([rest, data]);
			while (rest.length >= 6 && rest.length >= 6 + (rest[1] & 127)) {
				const [kind, size] = [rest[0] & 15, rest[1] & 127];
				const body = Buffer.from(rest.subarray(6, 6 + size).map((x, i) => x ^ rest[2 + (i % 4)]));
				rest = rest.subarray(6 + size);
				if (kind == 8) site.ended = true;
				if (kind == 8 || body == "bye") return socket.end(Buffer.from([0x88, 0]));
				if (kind == 1) say(body + "!");
				if (kind == 1) say(body, 2);
			}
		});
	};
};

const pages = {
	Editor: { act: edit, shows: "no address" },
	Dialogs: {
		act: async (page) => {
			const front = await page.evaluate(() => !!dialog.showModal);
			for (const [button, n] of [["yes", 1], ["shut", 2]]) {
				await page.click("#button");
				await until(page, "the dialog", () => dialog.open);
				if (front) is(await page.evaluate(() => [dialog.matches(":modal") || "old", dialog.contains(document.activeElement)]).catch(() => [true, true]), [true, true], "the dialog in front of the page");
				else if (button == "yes") throw new NotHere("this browser knows no dialogs");
				await page.click("#" + button);
				await until(page, "the dialog closing", (n) => !dialog.open && out.textContent.split("|").length == n && out.textContent, n);
			}
			is(await page.evaluate(() => document.activeElement.id), "button", "the focus after the dialog");
			await page.evaluate(() => {
				field.focus();
				field.setSelectionRange(1, 2);
			});
			await page.click("#emoji");
			await until(page, "the emoji", () => field.value == "o😀éd");
			is(await page.evaluate(() => [field.selectionStart, field.selectionEnd]), [4, 4], "the cursor behind it");
			await page.click("#all");
			await until(page, "the selected field", () => document.activeElement == field && field.selectionStart == 0 && field.selectionEnd == 5);
			await page.click("#check");
			await until(page, "the problem", () => field.validationMessage == "This name is taken");
			await page.fill("#field", "new");
			await until(page, "a field without a problem", () => field.checkValidity());
		},
		shows: "closed yes|closed yes",
	},
	Device: {
		scripts: [answers],
		act: async (page, open) => {
			const does = (name) => press(page, name, "does");
			const says = (last) => until(page, `the page saying ${last}`, (last) => out.textContent.split("|").pop() == last, last);
			const asked = (last) => until(page, `the page asking for ${last}`, (last) => globalThis.asked[globalThis.asked.length - 1] == last, last);
			await does("locate");
			await says("here 32.09 34.78 12 true ");
			await does("follow");
			await says("moves 0.00 0.00 0 false unavailable");
			await page.evaluate(() => moves());
			await says("moves -2.50 34.78 3 true ");
			await does("unfollow");
			await asked("clear 7");
			await page.evaluate(() => moves());
			await does("notify");
			await says("note   no 0 refused");
			await does("ask");
			await says("may   ok 0 ");
			await does("notify");
			await asked("Hello: two\nlines");
			await page.evaluate(() => note.onclick());
			await says("note   ok 0 ");
			await does("share");
			await says("shared   ok 0 ");
			await does("paste");
			await says("pasted  a\nb ok 0 ");
			await does("print");
			await asked("print");
			await does("full");
			await asked("full area");
			await does("small");
			await asked("small");
			await does("awake");
			await asked("awake");
			await does("asleep");
			await asked("asleep");
			await does("save");
			await until(page, "the file", () => globalThis.saved);
			is(await page.evaluate(() => [globalThis.asked[globalThis.asked.length - 1], saved]), ["save notes é.csv", [...Buffer.from("\ufeffa,b\r\né,2\r\n")]], "the file");
			await page.evaluate(() => (globalThis.nowhere = true));
			await does("locate");
			await says("here 0.00 0.00 0 false refused");
			await does("share");
			await says("shared   no 0 refused");
			await does("ask");
			await says("may   no 0 refused");
			// Another page of this website, where somebody presses the button.
			if (!(await page.evaluate(() => !!globalThis.BroadcastChannel))) throw new NotHere("this browser has no way to talk with other tabs");
			const other = await open("Device");
			await press(other, "tell", "does");
			await says("heard  hello é ok 0 ");
			await does("deaf");
			await press(other, "tell", "does");
			await does("ask");
			await until(page, "one more answer", () => out.textContent.split("may ").length == 4);
		},
		shows: [
			"here 32.09 34.78 12 true ", "moves 1.00 34.78 1 true ", "moves 0.00 0.00 0 false unavailable", "moves -2.50 34.78 3 true ",
			"note   no 0 refused", "may   ok 0 ", "note   ok 0 ", "shared   ok 0 ", "pasted  a\nb ok 0 ",
			"here 0.00 0.00 0 false refused", "shared   no 0 refused", "may   no 0 refused", "heard  hello é ok 0 ", "may   no 0 refused",
		].join("|"),
	},
	Socket: {
		serve: sockets,
		act: async (page, _, site) => {
			const says = (n) => until(page, `${n} lines`, (n) => out.textContent.split("|").length >= n, n);
			const enters = (what) =>
				page.evaluate((what) => {
					field.value = what;
					field.dispatchEvent(new Event("change", { bubbles: true }));
				}, what);
			await says(4);
			await enters("é");
			await says(6);
			await enters("bye");
			await says(9);
			await enters("end");
			await says(10);
			await eventually("the page hanging up", () => site.ended);
			is(site.tries, 3, "the connections");
		},
		shows: 'closed false|closed false|opened true|got "/talk"|got "é!"|got "é"|closed false|opened true|got "/talk"|closed false',
	},
};

export default [
	{
		id: "editor",
		area: "Correctness",
		name: "An editor with bold text, lists and links gives the same clean text in all browsers, and nothing harmful comes in with what somebody pastes",
		run: (t) => compare(t, { Editor: pages.Editor }),
	},
	{
		id: "device",
		area: "Correctness",
		name: "Dialogs, places, notifications, sharing, saving, other tabs and WebSockets do the same as native Go",
		run: async (t) => {
			const { Editor, ...rest } = pages;
			await compare(t, rest);
		},
	},
];
