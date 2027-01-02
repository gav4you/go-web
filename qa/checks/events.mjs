// What people do with a mouse, a finger, keys that are pressed together, the
// clipboard and the window. The small pages are those of
// internal/conform/parts/events.go.
import { eventually, is, NotHere, ok, sleep, until } from "../lib.mjs";
import { choose } from "./requests.mjs";
import { compare } from "./parts.mjs";

/** Where an element stands in the window. */
const corner = (page, id) =>
	page.evaluate((id) => {
		const e = document.getElementById(id);
		e.scrollIntoView({ block: "center" });
		const { left, top } = e.getBoundingClientRect();
		return [left, top];
	}, id);

/** Sends an event that a script has made to an element, and returns whether the
 * browser goes on with what it does itself. Texts and files are in data. The place
 * counts from the corner of the element, or of another one. */
export const send = (page, id, kind, type, init = {}, data, from = id) =>
	page.evaluate(
		([id, kind, type, init, data, from]) => {
			const e = id ? document.getElementById(id) : document.activeElement || document.body;
			let all;
			const { left, top } = (document.getElementById(from) || e).getBoundingClientRect();
			for (const [name, start] of [["clientX", left], ["clientY", top]]) if (name in init) init[name] = Math.round(init[name] + start);
			if (data) {
				all = new DataTransfer();
				if (data.text) all.setData("text/plain", data.text);
				for (const [name, content] of data.files || []) all.items.add(new File([content], name));
				// Firefox 79 only says so when somebody drags files.
				if (data.files && !all.types.length) Object.defineProperty(all, "types", { value: ["Files"] });
			}
			const event = new globalThis[kind](type, { bubbles: true, cancelable: true, composed: true, ...init });
			// Firefox takes no clipboardData from a script.
			if (data) Object.defineProperty(event, kind == "ClipboardEvent" ? "clipboardData" : "dataTransfer", { value: all });
			return e.dispatchEvent(event);
		},
		[id, kind, type, init, data, from],
	);

/** A mouse. Where nobody can move one, scripts send its events to the element where it
 * went down, as browsers do for a finger. */
const mouse = (page) => {
	if (page.mouse) return page.mouse;
	let at;
	const tell = (type, buttons, button = -1) =>
		page.evaluate(
			([[x, y], type, buttons, button]) => {
				if (type == "pointerdown") globalThis.pulled = document.elementFromPoint(x, y);
				(globalThis.pulled || document.elementFromPoint(x, y)).dispatchEvent(new PointerEvent(type, { bubbles: true, cancelable: true, composed: true, clientX: x, clientY: y, buttons, button }));
				if (type == "pointerup") globalThis.pulled = undefined;
			},
			[at, type, buttons, button],
		);
	let down = 0;
	return {
		move: (x, y) => ((at = [x, y]), tell("pointermove", down)),
		down: () => tell("pointerdown", (down = 1), 0),
		up: () => tell("pointerup", (down = 0), 0),
	};
};

/** Scrolls an element or the window, and waits until the page says how far. */
const scroll = async (page, id, y, text) => {
	await page.evaluate(([id, y]) => void (id ? (document.getElementById(id).scrollTop = y) : scrollTo(0, y)), [id, y]);
	await until(page, text, (text) => out.textContent.endsWith(text), text);
};

const pages = {
	Pulled: {
		act: async (page) => {
			const [x, y] = await corner(page, "area");
			const hand = mouse(page);
			await hand.move(x + 5, y + 5);
			await hand.move(x + 40, y + 50);
			await hand.down();
			await hand.move(x + 100, y + 60);
			await hand.move(x + 260, y + 130);
			await hand.up();
			await hand.move(x + 40, y + 50);
		},
		shows: "down spot 40,50,220,120 1|move spot 100,60,220,120 1|move spot 260,130,220,120 1|up spot 260,130,220,120 1",
		check: async (page) => {
			// A script can send an event of a finger that isn't there.
			await send(page, "area", "PointerEvent", "pointerdown", { pointerId: 77 });
			await until(page, "hearing of it", () => out.textContent.split("|").length == 5);
			ok(await page.evaluate(() => document.getElementById("goweb-stopped").hidden), "the page stopped");
		},
	},
	Touched: {
		// Without Prevent, the browser scrolls and doesn't wait for page code.
		scripts: [
			() => {
				globalThis.waits = {};
				const real = EventTarget.prototype.addEventListener;
				EventTarget.prototype.addEventListener = function (type, f, options) {
					if (/^touch/.test(type) && this.id == "area") globalThis.waits[type] = !options?.passive;
					real.call(this, type, f, options);
				};
			},
		],
		act: async (page) => {
			is(await page.evaluate(() => globalThis.waits), { touchstart: false, touchend: true }, "events for which the browser waits");
			await corner(page, "area");
			const lets = await page.evaluate(() => {
				try {
					new Touch({ identifier: 1, target: spot });
				} catch {
					// WebKit on Linux has this name and nothing behind it.
					return;
				}
				const { left, top } = area.getBoundingClientRect();
				const at = (x, y) => new Touch({ identifier: 1, target: spot, clientX: left + x, clientY: top + y });
				const send = (type, touches, changedTouches) => spot.dispatchEvent(new TouchEvent(type, { bubbles: true, cancelable: true, touches, changedTouches }));
				return [send("touchstart", [at(30, 31)], [at(30, 31)]), send("touchend", [], [at(35, 36)])];
			});
			if (!lets) throw new NotHere("this browser knows no fingers");
			is(lets, [true, false], "what the browser may do after a finger");
		},
		shows: "touch spot 30,31|lift spot 35,36",
	},
	Held: {
		act: async (page) => {
			const menu = () => page.evaluate(() => addEventListener("contextmenu", (e) => (globalThis.prevented = e.defaultPrevented)) && undefined);
			await corner(page, "area");
			await menu();
			if (page.mouse && !page.phone) {
				await page.click("#spot");
				await page.click("#spot", { modifiers: ["Shift", "Alt"] });
				await page.dblclick("#spot");
				await page.click("#spot", { button: "right" });
			} else {
				const click = (type, init) => send(page, "spot", "MouseEvent", type, init);
				await click("click");
				await click("click", { shiftKey: true, altKey: true });
				for (const type of ["click", "click", "dblclick"]) await click(type);
				await click("contextmenu", { button: 2 });
			}
			await send(page, "spot", "MouseEvent", "click", { ctrlKey: true });
			await send(page, "spot", "MouseEvent", "click", { metaKey: true, button: 1 });
			await send(page, "title", "MouseEvent", "click");
			await send(page, "inner", "MouseEvent", "click"); // a part of the button
			await send(page, "form", "MouseEvent", "click"); // which has a field with the name id
			await page.evaluate(() => void field.dispatchEvent(new FocusEvent("focusin", { bubbles: true })));
		},
		shows: "click spot 1|click spot Shift Alt 1|click spot 1|click spot 1|twice spot 1|menu spot 2|click spot Ctrl 1|click spot Ctrl 4|click title 1|click button 1|click form 1|focus 0 true",
		check: async (page) => is(await page.evaluate(() => globalThis.prevented), true, "keeping the browser's menu closed"),
	},
	Within: {
		act: async (page) => {
			await page.click("#inside");
			await page.keyboard.press("a");
			await page.click("#press");
			await page.evaluate(() => press.focus()); // on a Mac, a click in Safari doesn't do this
			await page.keyboard.press("b");
		},
		shows: "typed inside a|key inside a|key press b",
	},
	Link: {
		act: async (page) => {
			await page.click("#more");
			await page.click("#jump");
			await page.click("#word");
			// Nobody follows these. WebKit would do it in this window when only a script has pressed.
			await page.evaluate(() => addEventListener("click", (globalThis.stays = (e) => ((stays.free = !e.defaultPrevented), e.preventDefault()))));
			for (const id of ["more", "word"]) {
				await send(page, id, "MouseEvent", "click", { ctrlKey: true });
				ok(await page.evaluate(() => stays.free), `leaving the link ${id} to the browser when somebody opens it in a new tab`);
			}
			await page.evaluate(() => removeEventListener("click", stays));
		},
		shows: "more more |jump jump |drawn drawn ",
		check: async (page) => {
			is(await page.evaluate(() => [location.pathname, location.hash]), ["/parts/Link/", ""], "where the page is after clicks on its links");
			if (!page.context().waitForEvent || page.phone) return;
			for (const [what, act] of [
				["with Ctrl", () => page.click("#more", { modifiers: ["ControlOrMeta"] })],
				// A browser only opens one when somebody has really pressed, and not long ago.
				["to another window", () => page.evaluate(() => void (more.target = "_blank")).then(() => page.click("#more"))],
			]) {
				const [other] = await Promise.all([page.context().waitForEvent("page"), act()]);
				await until(other, "the page that opens " + what, () => /\/parts\/Elements\/$/.test(location.pathname));
				await other.close();
				is(await page.evaluate(() => out.textContent.split("|").length), 3, "events after a click " + what);
			}
			// The page has stopped, and its links still work.
			await page.evaluate(() => void ((more.target = ""), more.removeAttribute("target"), document.getElementById("goweb-stopped").remove()));
		},
	},
	// The code of this link doesn't come, so the browser follows it.
	Later: {
		serve: (site) => (site.fault = ({ path }) => (/constructor/.test(path) ? { status: 500 } : {})),
		act: async (page) => {
			await page.click("#there");
			await until(page, "following the link", () => location.hash == "#there");
		},
		shows: "loading constructor|",
	},
	Together: {
		act: async (page) => {
			const key = (init, id = "") => send(page, id, "KeyboardEvent", "keydown", init);
			// Safari's driver scrolls with this one where nothing has the focus, and tells nobody.
			const press = (keys) => (page.safari && keys == "Alt+ArrowUp" ? page.evaluate(() => document.activeElement.id).then((id) => key({ key: "ArrowUp", altKey: true }, id)) : page.keyboard.press(keys));
			for (const keys of ["s", "Shift+s", "Control+s", "Control+Shift+Z", "Alt+ArrowUp", "Shift+ArrowUp", "Shift+Enter", "Enter", "Control+1", "F2", "Shift+?"]) await press(keys);
			is(await key({ key: "+", ctrlKey: true, shiftKey: true }), false, "Ctrl and +");
			await page.click("#inside");
			// The field needs the first three.
			for (const keys of ["Control+z", "Control+Shift+Z", "Alt+ArrowUp", "Control+s", "Control+Enter"]) await press(keys);
			await page.click("#lines");
			// This one begins a new line there.
			for (const keys of ["Shift+Enter", "Control+b", "Control+a"]) await press(keys);
			await page.click("#press");
			await page.evaluate(() => press.focus()); // on a Mac, a click in Safari doesn't do this
			is(await key({ key: "ы", keyCode: 83, ctrlKey: true }), false, "the key S on a Russian keyboard, with Ctrl");
			is(await key({ key: "s", keyCode: 83, metaKey: true }), false, "Command and S");
			is(await key({ key: "≈", keyCode: 88, altKey: true }), false, "Option and X on a Mac");
			is(await key({ key: "≈", keyCode: 88, altKey: true }, "lines"), true, "writing ≈ in a field on a Mac");
			is(await key({ key: "S", keyCode: 83, ctrlKey: true }), false, "Ctrl and S with Caps Lock");
			is(await key({ key: "s", keyCode: 83, ctrlKey: true, metaKey: true }), true, "Ctrl, Command and S");
			is(await key({ key: "S", ctrlKey: true }), false, "Ctrl and S from a program that has no number for the key");
			is(await key({ key: "k", keyCode: 75, ctrlKey: true, altKey: true }), false, "Ctrl, Alt and K");
			// In WebKit, a script can't say that somebody holds AltGr.
			const held = await page.evaluate(() => new KeyboardEvent("keydown", { modifierAltGraph: true }).getModifierState("AltGraph"));
			if (held) is(await key({ key: "k", keyCode: 75, ctrlKey: true, altKey: true, modifierAltGraph: true }), true, "AltGr and K");
			is(await key({ key: "Enter", keyCode: 13, ctrlKey: true }, "there"), true, "opening a link in a new tab");
		},
		shows: ["all  Ctrl+s", "all  Ctrl+Shift+z", "all  Alt+ArrowUp", "all  Shift+Enter", "all  Ctrl+1", "all  F2", "all  ?", "all  Ctrl++", "all inside Ctrl+s", "all inside Ctrl+Enter", "field lines Ctrl+b", "field lines Ctrl+a", "all press Ctrl+s", "all press Ctrl+s", "all press Alt+x", "all press Ctrl+s", "all press Ctrl+s", "all press Ctrl+Alt+k"].join("|"),
	},
	Wheel: {
		act: async (page) => {
			const [x, y] = await corner(page, "area");
			const from = await page.evaluate(() => Math.round(scrollY));
			if (page.mouse) {
				await page.mouse.move(x + 50, y + 50);
				await page.mouse.wheel(0, 120);
			} else is(await send(page, "spot", "WheelEvent", "wheel", { deltaY: 120 }), false, "scrolling with a wheel");
			await until(page, "hearing of the wheel", () => /120/.test(out.textContent));
			await send(page, "spot", "WheelEvent", "wheel", { deltaY: -3, deltaMode: 1 });
			await send(page, "spot", "WheelEvent", "wheel", { deltaX: 7 });
			await sleep(300);
			is(await page.evaluate(() => Math.round(scrollY)), from, "how far the page is scrolled");
		},
		shows: "turn 120|turn -60|turn 7",
	},
	Dropped: {
		act: async (page) => {
			await corner(page, "done");
			const drag = (id, type, init, data) => send(page, id, "DragEvent", type, init, data, "done");
			if (page.dragAndDrop) {
				const to = { sourcePosition: { x: 5, y: 5 }, targetPosition: { x: 6, y: 3 } };
				await page.dragAndDrop("#one", "#done", to);
				await page.dragAndDrop("#cards li:last-child", "#done", to);
			} else {
				await page.evaluate(() => void (cards.lastElementChild.id = "two"));
				for (const id of ["one", "two"]) {
					if (id == "two") await page.evaluate(() => void two.removeAttribute("id"));
					await page.evaluate((id) => {
						const from = document.getElementById(id) || cards.lastElementChild;
						const dataTransfer = new DataTransfer();
						const { left, top } = done.getBoundingClientRect();
						const send = (e, type) => e.dispatchEvent(new DragEvent(type, { bubbles: true, cancelable: true, composed: true, dataTransfer, clientX: left + 6, clientY: top + 3 }));
						send(from, "dragstart");
						if (!send(last, "dragover")) send(last, "drop");
						send(from, "dragend");
					}, id);
				}
			}
			const at = { clientX: 6, clientY: 3 };
			const [text, files] = [{ text: "from\r\nelsewhere" }, { files: [["cat.txt", "miaou"], ["dog.txt", "wuff"]] }];
			is(await drag("done", "dragover", at, text), false, "letting a text go here");
			is(await drag("done", "drop", at, text), false, "the browser's own way with a text");
			is(await drag("done", "drop", at, files), false, "the browser's own way with files");
			is(await drag("title", "dragover", at, text), true, "a text that goes somewhere else");
			is([await drag("title", "dragover", at, files), await drag("title", "drop", at, files)], [false, false], "files that miss the place");
			is([await drag("note", "dragover", at, text), await drag("note", "drop", at, text)], [true, true], "a text for a field");
			is([await drag("attach", "dragover", at, files), await drag("attach", "drop", at, files)], [true, true], "files for a field");
			is(await drag("note", "drop", at, files), false, "files for a field that takes none");
			// Other scripts can send such events without anything in them.
			await drag("done", "drop", at);
			// Somebody drags a text, and in Firefox the event comes from the text itself.
			const starts = (what, text) =>
				page.evaluate(
					([what, text]) => {
						const dataTransfer = new DataTransfer();
						if (text) dataTransfer.setData("text/plain", text);
						const card = document.getElementById("one");
						(what == "text" ? card.firstChild : card).dispatchEvent(new DragEvent("dragstart", { bubbles: true, dataTransfer }));
						return [...dataTransfer.types].join();
					},
					[what, text],
				);
			is(await starts("text", "One"), "text/plain", "what the browser drags with a text");
			// Firefox drags nothing without any data.
			is(await starts("card"), "text/x-goweb", "what the browser drags with a card");
			is([await drag("note", "dragover", at), await drag("note", "drop", at)], [false, false], "a card for a field, which would only take a text");
			// The browser doesn't say that a drag is over when the card has gone with it, or it
			// ends elsewhere.
			await drag("done", "drop", at, text);
			await starts("card");
			await send(page, "one", "DragEvent", "dragend");
			await drag("done", "drop", at, text);
			// The mouse shows that nobody can let go of files, unless another script takes them.
			const says = () =>
				page.evaluate(() => {
					const e = new DragEvent("dragover", { bubbles: true, cancelable: true });
					Object.defineProperty(e, "dataTransfer", { value: { types: ["Files"], dropEffect: "copy" } });
					document.getElementById("title").dispatchEvent(e);
					return e.dataTransfer.dropEffect;
				});
			is(await says(), "none", "what the mouse shows for files");
			await page.evaluate(() => document.getElementById("title").addEventListener("dragover", (e) => e.preventDefault()) && undefined);
			is(await says(), "copy", "what the mouse shows where another script takes them");
		},
		shows: [
			"start one one|drop last one 6,3|start cards |drop last  6,3",
			"drop done from\nelsewhere 6,3|drop done  6,3|file cat.txt 5|file dog.txt 4|drop note  6,3|file cat.txt 5|file dog.txt 4|drop done  6,3",
			"start one One|start one one|drop note one 6,3|drop done from\nelsewhere 6,3|start one one|drop done from\nelsewhere 6,3",
		].join("|"),
	},
	Pasted: {
		act: async (page) => {
			is(await send(page, "field", "ClipboardEvent", "paste", {}, { text: "a\r\nb\rc" }), true, "putting the text into the field as well");
			await send(page, "title", "ClipboardEvent", "paste", {}, { files: [["image.png", "x"]] });
			await send(page, "title", "ClipboardEvent", "paste");
		},
		shows: 'paste field "a\\nb\\nc" 0|paste title "" 1|paste title "" 0',
	},
	Opened: {
		act: async (page) => {
			const count = (n) => until(page, `hearing ${n} times`, (n) => out.textContent.split("|").filter(Boolean).length == n, n);
			await page.click("#summary");
			await count(1);
			await page.click("#summary");
			await count(2);
			// Older browsers don't say what is new, and know no popovers.
			await page.evaluate(() => {
				Object.defineProperty(details, "open", { value: true });
				details.dispatchEvent(new Event("toggle"));
				if (popover.showPopover) popover.showPopover();
				else popover.dispatchEvent(Object.assign(new Event("toggle"), { newState: "open" }));
			});
			await count(4);
			if (!(await page.evaluate(() => dialog.showModal && (dialog.showModal(), true)))) throw new NotHere("this browser knows no dialogs");
			await page.click("#yes");
		},
		shows: "section details  ok 0 |section details  no 0 |section details  ok 0 |popover popover  ok 0 |dialog dialog yes ok 0 ",
	},
	Rich: {
		act: async (page) => {
			await page.click("#rich");
			const write = (text) => page.evaluate((text) => void document.execCommand(text ? "insertText" : "delete", false, text), text);
			await page.evaluate(() => void getSelection().selectAllChildren(rich));
			await write("new");
			await page.evaluate(() => void document.execCommand("insertParagraph"));
			await write("line");
			await page.evaluate(() => void getSelection().selectAllChildren(rich));
			await write("");
			await page.click("#field");
		},
		shows: 'typed rich "new"|typed rich "new\\n"|typed rich "new\\nline"|typed rich ""|left rich ""',
	},
	Scrolled: {
		act: async (page) => {
			await scroll(page, "pane", 1e6, "box at the end");
			await scroll(page, "pane", 90, "box between");
			await scroll(page, "pane", 0, "box at the start");
			// On a computer that shows all things larger, a part of a pixel can be missing at the end.
			await page.evaluate(() => {
				const { scrollHeight, clientHeight } = pane;
				Object.defineProperty(pane, "scrollTop", { value: scrollHeight - clientHeight - 0.6, configurable: true });
				pane.dispatchEvent(new Event("scroll"));
				delete pane.scrollTop;
			});
			// In a text from right to left, browsers count below zero.
			await page.evaluate(() => {
				pane.dir = "rtl";
				pane.scrollLeft = -30;
			});
			await until(page, "scrolling to the left", () => out.textContent.endsWith("30"));
			await scroll(page, "", 1e6, "page at the end");
			await scroll(page, "", 0, "page at the start");
		},
		shows: "box at the end|box between|box at the start|box at the end|box at the start 30|page at the end|page at the start",
		// On a page without a doctype, browsers scroll another element.
		check: async (page, open, site) => {
			const html = await page.evaluate(() => fetch("./").then((r) => r.text()));
			for (const [name, start] of [["old", ""], ["new", "<!doctype html>"]]) {
				site.extra[`/parts/Scrolled/${name}.html`] = html.replace("<!doctype html>", start);
				await page.goto(new URL(name + ".html", await page.url()).href);
				await until(page, `opening the ${name} page`, () => globalThis.gowebSteps.length > 0);
				await scroll(page, "", 1e6, "page at the end");
			}
		},
	},
	Sized: {
		shows: "area 0,0,220,120|area 0,0,120,120",
		check: async (page) => {
			is(await page.evaluate(() => qa.problems), [], "what the browser says when the action changes the size once more");
			// Another script puts a new element in the place of the old one, which is still there.
			await page.evaluate(() => {
				globalThis.old = area;
				const next = old.cloneNode(true);
				old.removeAttribute("id");
				old.after(next);
			});
			const third = "area 0,0,220,120|area 0,0,120,120|area 0,0,120,120";
			await until(page, "the size of the new element", (text) => out.textContent == text, third);
			await page.evaluate(() => void (old.style.width = "50px"));
			await sleep(200);
			is(await page.evaluate(() => out.textContent), third, "sizes after a change of the old element");
		},
	},
	Resized: {
		act: (page) => {
			if (!page.setViewportSize || page.phone) throw new NotHere("nobody can make the window of this browser smaller");
		},
		check: async (page) => {
			await page.setViewportSize({ width: 500, height: 400 });
			await until(page, "hearing of the window's new size", () => out.textContent == `window 0,0,${document.documentElement.clientWidth},${document.documentElement.clientHeight}`);
		},
	},
	Matched: {
		shows: "wide (min-width: 1px)  ok 0 |other (max-width: 1px)  no 0 |other print  no 0 ",
		check: async (page) => {
			if (!page.emulateMedia) return;
			await page.emulateMedia({ media: "print" });
			await until(page, "hearing that the page is printed", () => out.textContent.endsWith("|other print  ok 0 "));
			await page.evaluate(() => button.click()); // in Firefox, nobody can press a printed button
			await page.emulateMedia({ media: "screen" });
			await sleep(300);
			is(await page.evaluate(() => out.textContent.split("|").length), 4, "events after Cancel");
		},
	},
	Measured: {
		scripts: [() => document.addEventListener("readystatechange", () => document.readyState == "interactive" && top == self && (area.style.marginLeft = "0.4px"))],
		shows: "area shown 220,120|area hidden 0,0|missing hidden 0,0",
		check: async (page) => {
			const place = await page.evaluate(() => {
				area.hidden = false;
				const { left, top } = area.getBoundingClientRect();
				return [Math.round(left + scrollX), Math.round(top + scrollY)].join();
			});
			is(await page.evaluate(() => out.className), place, "where the element stands");
		},
	},
	// The rules of this page refuse every style that stands in it.
	Placed: {
		serve: (site) => (site.fault = ({ path }) => (path.endsWith("/Placed/") ? { headers: { "Content-Security-Policy": "style-src 'self'" } } : {})),
		act: (page) => send(page, "title", "MouseEvent", "contextmenu", { button: 2, clientX: 30, clientY: 7 }),
		shows: "menu 30,7",
		check: async (page) =>
			is(
				await page.evaluate(() => {
					const { position, left, top } = getComputedStyle(none);
					return [position, left, top, getComputedStyle(label).fill, button.style.length];
				}),
				["absolute", "30px", "7px", "rgb(255, 0, 0)", 0],
				"what page code has placed and painted",
			),
	},
	Asking: {
		act: async (page) => {
			// Browsers before 2023 only look at the value.
			const asks = () =>
				page.evaluate(() => {
					const e = document.createEvent("BeforeUnloadEvent");
					e.initEvent("beforeunload", false, true);
					dispatchEvent(e);
					if (e.defaultPrevented != !!e.returnValue) throw Error(`the question has the value "${e.returnValue}"`);
					return e.defaultPrevented;
				});
			is(await asks(), false, "asking before anything was written");
			await page.fill("#field", "x");
			is(await asks(), true, "asking with something that isn't saved");
			await page.click("#button");
			is(await asks(), false, "asking when it's saved");
			await page.fill("#field", "xy");
		},
		check: async (page, open) => {
			if (!page.mouse) return;
			let asked = "";
			page.on("dialog", async (d) => ((asked = d.type()), await d.dismiss()));
			await page.goto(page.url().replace("Asking", "Elements")).catch(() => {});
			is([asked, new URL(page.url()).pathname], ["beforeunload", "/parts/Asking/"], "what happens when somebody leaves the page");
			// The next page in this document has nothing to ask.
			await page.evaluate(() => void (document.body.textContent = ""));
			await eventually("asking no more", () => page.evaluate(() => dispatchEvent(new Event("beforeunload", { cancelable: true }))));
		},
	},
};

export default [
	{
		id: "events",
		area: "Correctness",
		name: `Page code hears of a mouse, fingers, keys that are pressed together, dragging, the clipboard and the window, in ${Object.keys(pages).length} small pages, with the same steps as native Go`,
		run: (t) => compare(t, pages),
	},
];
