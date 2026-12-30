// The promises: what the guide or package web says, what a visitor does, and what has to come out. Each has small
// mistakes in the platform that have to make a difference, as [file, text, what stands there with the mistake].
import { sleep } from "../WEB-002-ordinary-pages/chrome.mjs";

const web = "web/web.js", first = "pages/first.js", start = "emit/start.js", media = "web/media/media.js";
const opening = /^static\/page-[0-9a-f]+\.js$/, later = /^static\/page-letter-/, hints = /^static\/hints-/;

const out = (t) => t.text("out");
// until waits for a text in the page that fits, and gives it. Otherwise it gives the last one.
const until = async (t, fits, ms = 6000, id = "out") => {
	let text = "";
	for (const end = Date.now() + ms; Date.now() < end; await sleep(20)) if (fits.test((text = (await t.text(id).catch(() => "")) || ""))) break;
	return text || "nothing";
};
const stopped = (t) => t.run(`!document.getElementById("goweb-stopped").hidden`);
const goes = async (t, text) => ((await stopped(t)) ? text + ", and the page says that it stopped" : text);
const works = (t) => t.until(`document.getElementById("goweb")?.dataset.run > 0`, 10000);
const page = async (t, s, address = "") => (await t.go(s.address + address), await works(t));
const write = (t, text) => t.fill("text", text);
// arrives waits until the server has something.
const arrives = async (list, n = 1, ms = 3000) => {
	for (const end = Date.now() + ms; list.length < n && Date.now() < end; ) await sleep(20);
	return list;
};
// Browsers have words of their own for what went wrong. They must not say that it was the time.
const why = (text) => text.replace(/^(no: \d+) (?!no reply in time).+$/, "$1, and why");
// swap puts the next page into the same document, as Turbo does.
const swap = (t, address) =>
	t.run(`(async () => {
		const next = new DOMParser().parseFromString(await (await fetch(${JSON.stringify(address)})).text(), "text/html");
		history.pushState(null, "", ${JSON.stringify(address)});
		document.body.replaceWith(next.body);
	})()`);

// The page with the film shows the place that it has heard of. stands says whether the film really stands there.
const go = async (t, ms) => (await t.fill("at", String(ms)), await t.click("seek"));
const now = (t) => t.run(`document.getElementById("film").currentTime * 1000`);
const stands = async (t) => {
	const told = Number(await t.text("place")), at = await now(t);
	return at > 200 && Math.abs(told - at) < 50 ? "there" : told ? "somewhere else" : "at the beginning";
};
const starts = async (t, fits = /playing/) => ((await until(t, fits)).includes("playing") ? (await sleep(300), `at ${Math.floor((await now(t)) / 1000)}`) : `not, because: ${await out(t)}`);

const attempts = async (t) => {
	for (let i = 1; i < 4; i++) {
		await t.click("again");
		await until(t, RegExp(`(broken.*){${i}}`));
		await sleep(500);
	}
	return (await out(t)).match(/broken: /g).length + " times in 3 attempts";
};

// closes sends a long text while the page closes. A quick server can get it before the browser gives it up, so this
// looks at what the page asks for, too.
const closes = async (t, s, before) => {
	await write(t, "long");
	await t.run(`(() => { const send = fetch; window.fetch = (address, init) => ((sessionStorage.goes = init.keepalive), send(address, init)); })()`);
	await t.leave(s.address + "empty");
	return `${(await arrives(s.taken, before + 1)).join(" ")}, and the last ${(await t.run("sessionStorage.goes")) == "true" ? "may go on" : "ends"} without the page`;
};

const asks = "What a page asks the server for", forms = "Forms", code = "Code that comes later", films = "A film";
const opens = "While a page opens", does = "What a page does", leaves = "When another script takes the page away", hears = "What the server hears";

export const promises = [
	{
		area: asks, name: "no answer in time: the page hears it, and why", want: "no: 0 no reply in time",
		check: async (t, s) => { await page(t, s); await write(t, "forever"); await t.click("ask"); return until(t, /./); },
		mistakes: [[web, `slow ? "no reply in time"`, `!slow ? "no reply in time"`], [web, "slow = true;\n\t\t\tabort.abort();", "abort.abort();"]],
	},
	{
		area: asks, name: "a connection that breaks isn't an answer", want: "no: 0, and why",
		check: async (t, s) => { await page(t, s); await write(t, "lose"); await t.click("ask"); return why(await until(t, /./)); },
		mistakes: [[web, "reply({ OK: false, Body", "reply({ OK: true, Body"], [web, "let slow = false;", "let slow = true;"]],
	},
	{
		area: asks, name: "an address that is none", want: "no: 0, and why",
		check: async (t, s) => { await page(t, s); await write(t, "http://["); await t.click("ask"); return why(await until(t, /./)); },
		mistakes: [[web, "return address;", "return;"]],
	},
	{
		area: asks, name: "Cancel ends the request, also for the server", want: "ended",
		check: async (t, s) => {
			await page(t, s); await write(t, "forever"); await t.click("ask");
			if (!(await arrives(s.open)).length) return "the server got no request";
			await t.click("stop");
			return (await arrives(s.ended, 1, 900)).length ? "ended" : "it goes on";
		},
		mistakes: [[web, "set.delete(stop);\n\t\t\tstop();", "set.delete(stop);"]],
	},
	{
		area: asks, name: "a text of more than 64 KB arrives while the page is open", want: "yes: 65700",
		check: async (t, s) => { await page(t, s); await t.click("long"); return until(t, /./); },
		mistakes: [[web, ".size + 1000;", ".size - 1000;"]],
	},
	{
		area: asks, name: "two at once that have more than 64 KB together", want: "yes: 40000, yes: 40000",
		check: async (t, s) => { await page(t, s); await t.click("two"); return until(t, /,/); },
		mistakes: [[web, "if (keepalive) kept += size;", ""]],
	},
	{
		area: asks, name: "a long text that a page sends while it closes, after two others", want: "40000 40000 40000, and the last may go on without the page",
		check: async (t, s) => { await page(t, s); await t.click("two"); await until(t, /,/); return closes(t, s, 2); },
		mistakes: [[web, "() => keepalive && (kept -= size)", "() => {}"]],
	},
	{
		area: asks, name: "the same after one", want: "40000 40000, and the last may go on without the page",
		check: async (t, s) => { await page(t, s); await write(t, "one"); await t.click("fire"); await until(t, /yes/); return closes(t, s, 1); },
		mistakes: [[web, "() => keepalive && (kept -= size)", "() => keepalive || (kept -= size)"]],
	},
	{
		area: forms, name: "with Native, and its code is there: the page gets it", want: "starts, the page has the letter of Dana, slow",
		check: async (t, s) => { await page(t, s); await t.click("slow"); return s.letters.length ? "the server got it" : until(t, /has/); },
		mistakes: [[web, "let native = false;", "let native = true;"]],
	},
	{
		area: forms, name: "with Native, and its code is gone: the browser sends it, with the button", want: "name=Dana&how=slow",
		check: async (t, s) => { await page(t, s); s.answer(later, () => ({ status: 404 })); await t.click("slow"); return (await arrives(s.letters)).join(", then ") || "the server got nothing"; },
		mistakes: [[web, "native = true;\n", "\n"], [web, "if (plain) forms.set(name, [here, e.submitter]);", ""], [web, "if (form && status) return submit(form);", ""]],
	},
	{
		area: forms, name: "the same, and the page stays: it gets the next one", want: "starts, the page has the letter of Dana, fast",
		check: async (t, s) => {
			await page(t, s);
			s.stay = true;
			s.answer(later, () => (s.letters.length ? {} : { status: 404 }));
			await t.click("slow");
			if ((await arrives(s.letters)).length != 1) return "the server got nothing";
			await sleep(200); await t.click("fast");
			const said = await until(t, /has/);
			return s.letters.length > 1 ? "the server got this one, too" : said.replace("starts, starts", "starts");
		},
		mistakes: [[web, "native = false;\n\t};", "};"]],
	},
	{
		area: forms, name: "with Native, and the server is gone: nothing is lost", want: "starts, failed, and it's still there",
		check: async (t, s) => {
			await page(t, s); s.answer(later, () => ({ lose: true })); await t.click("slow");
			const said = await until(t, /failed/);
			return said + ((await t.run(`document.getElementById("name")?.value`)) == "Dana" ? ", and it's still there" : ", and the letter is gone");
		},
		mistakes: [[web, "let status = 0;", "let status = 1;"]],
	},
	{
		area: forms, name: "without Native, and its code is gone: the browser doesn't send it", want: "starts, gone, and it's still there",
		check: async (t, s) => {
			await page(t, s); s.answer(later, () => ({ status: 404 })); await t.fill("words", "honey"); await t.click("keep");
			const said = await until(t, /gone|failed/); await sleep(300);
			return said + ((await t.run(`document.getElementById("words")?.value`)) == "honey" ? ", and it's still there" : ", and it's gone");
		},
		mistakes: [[web, "if (plain) forms.set(name, [here, e.submitter]);", "forms.set(name, [here, e.submitter]);"]],
	},
	{
		area: forms, name: "with Native, after the page has stopped: the browser sends it", want: "name=Dana&how=fast",
		check: async (t, s) => { await page(t, s); await t.click("wrong"); await t.click("fast"); return (await arrives(s.letters)).join() || "the server got nothing"; },
		mistakes: [[web, "(native || stopped)", "native"]],
	},
	{
		area: forms, name: "without Native, after the page has stopped: nothing is lost", want: "it's still there, and the page says that it stopped",
		check: async (t, s) => {
			await page(t, s); await t.click("wrong"); await t.fill("thing", "honey"); await t.click("send"); await sleep(300);
			return goes(t, (await t.run("location.search")) ? "the browser has opened the page again" : (await t.run(`document.getElementById("thing").value`)) == "honey" ? "it's still there" : "it's gone");
		},
		mistakes: [[web, "const plain = is & 2;", "const plain = is & 3;"], [web, `(gone || on != "submit")`, "true"]],
	},
	{
		area: forms, name: "a page that hears of a reset doesn't keep the form from it", want: "cleared, milk",
		check: async (t, s) => { await page(t, s); await t.fill("thing", "honey"); await t.click("clear"); return `${await until(t, /./)}, ${await t.run(`document.getElementById("thing").value`)}`; },
		mistakes: [[web, `if (on == "submit") e.preventDefault();`, "e.preventDefault();"]],
	},
	{
		area: forms, name: "a form that the page doesn't have", want: "nothing, and the page says that it stopped",
		check: async (t, s) => { s.html = (html) => html.replace(/<form id="order">[^]*?<\/form>/, ""); await page(t, s); return goes(t, "nothing"); },
		mistakes: [[web, "if (!here && !(is & 4))", "if (!here && !(is & 5))"]],
	},
	{
		area: code, name: "Loading hears of each step, and starts anew after an error", want: "starts, slow, failed, starts, read 3",
		check: async (t, s) => {
			let wrong = true;
			await page(t, s); s.answer(later, (n, method) => (wrong ? { wait: method == "GET" && n == 1 ? 4400 : 0, status: 500 } : {}));
			await t.click("read"); await until(t, /failed/, 9000); wrong = false; await t.click("read");
			return until(t, /read/);
		},
		mistakes: [[web, "f.busy = true;\n\t\tf.slow = false;", "f.busy = true;"], [web, `Failed: false, Gone: false`, `Failed: false, Gone: true`]],
	},
	{
		area: code, name: "Loading asks for it once more by itself, as soon as it failed", want: "starts, failed, starts, read 3",
		check: async (t, s) => { s.answer(later, (n) => (n == 1 ? { status: 500 } : {})); await page(t, s); await write(t, "once more"); await t.click("read"); return until(t, /read|failed.*failed/); },
		mistakes: [],
	},
	{
		area: code, name: "Cancel while it is on its way, and then it doesn't come: the page hears no more", want: "starts",
		check: async (t, s) => {
			await page(t, s); s.answer(later, () => ({ wait: 500, status: 500 })); await write(t, "read"); await t.click("read"); await until(t, /starts/);
			await t.click("cancel"); await sleep(2500); return out(t);
		},
		mistakes: [[web, "if (!waiting.length) return;\n", "\n"]],
	},
	{
		area: code, name: "a server that says 410 doesn't have the file any more", want: "starts, gone",
		check: async (t, s) => { await page(t, s); s.answer(later, () => ({ status: 410 })); await t.click("read"); return until(t, /gone|failed/); },
		mistakes: [[web, "status == 410", "status == 411"]],
	},
	{
		area: code, name: "a server that says nothing for 20 seconds: the page says so then", want: "starts, slow, failed, after 20 seconds",
		check: async (t, s) => {
			await page(t, s); s.answer(later, () => ({ silent: true })); await t.click("read");
			const said = await until(t, /failed/, 26000), seconds = (Date.now() - s.times(later)[0]) / 1000;
			return `${said}, after ${seconds < 22 ? 20 : Math.round(seconds)} seconds`;
		},
		mistakes: [[web, "if (e != limit) await", "await"]],
	},
	{
		area: code, name: "the same, and then it is gone: that is no error of the page", want: "starts, slow, failed",
		check: async (t, s) => {
			s.answer(later, (n, method) => (method == "HEAD" ? { lose: true } : { silent: true })); await page(t, s);
			await t.run(`addEventListener("unhandledrejection", ({ reason }) => (document.getElementById("same").title += ", and nobody handles: " + reason.name))`);
			await t.click("read"); const said = await until(t, /failed/, 26000); await sleep(2000);
			return said + (await t.run(`document.getElementById("same").title`));
		},
		mistakes: [],
	},
	{
		area: opens, name: "an error that comes once costs less than a second", want: "it works, and was asked for again within a second",
		check: async (t, s) => {
			s.answer(opening, (n) => (n == 1 ? { status: 500 } : {}));
			await t.start(s.address);
			if (!(await works(t))) return "it doesn't work";
			const [a, b] = s.times(opening);
			return "it works, and was asked for again " + (b - a < 1000 ? "within a second" : "later");
		},
		mistakes: [[first, "tries ? 2000 : 250", "!tries ? 2000 : 250"]],
	},
	{
		area: opens, name: "what somebody types before the code is there is heard once", want: "ab, heard 1",
		check: async (t, s) => { s.answer(opening, () => ({ wait: 1500 })); await t.start(s.address); await t.until(`document.readyState == "interactive"`); await t.click("text"); await t.type("ab"); return until(t, /./, 6000, "typed"); },
		mistakes: [[web, "if (/^(click|submit|keydown|pagehide)$/.test(on)) heard", "heard"], [web, `if (on == "visibilitychange") {`, "if (true) {"]],
	},
	{
		area: opens, name: "and once when the browser takes the page out of its memory", want: "ab, heard 2",
		check: async (t, s) => { await page(t, s); await sleep(200); await t.click("text"); await t.type("ab"); await until(t, /heard 2/, 3000, "typed"); await t.run(`dispatchEvent(new PageTransitionEvent("pageshow", { persisted: true }))`); return t.text("typed"); },
		mistakes: [[web, "loaded.clear();", ""]],
	},
	{
		area: opens, name: "a press while the page is still on its way", want: "pressed",
		check: async (t, s) => { s.half = 1500; await t.start(s.address); await t.until(`document.readyState == "loading" && !!document.getElementById("clear")`); await t.click("press"); return until(t, /./); },
		mistakes: [[first, `document.readyState != "loading" && !page`, `document.readyState == "loading" && !page`]],
	},
	{
		area: opens, name: "a form that somebody sends while the page is still on its way", want: "order of milk",
		check: async (t, s) => { s.half = 1500; await t.start(s.address); await t.until(`document.readyState == "loading" && !!document.getElementById("clear")`); await t.click("send"); return until(t, /./); },
		mistakes: [[first, `page || document.getElementById("goweb-code") || e.target`, `page && document.getElementById("goweb-code") || e.target`], [first, `page || document.getElementById("goweb-code") || e.target`, `page || document.getElementById("goweb-code") && e.target`]],
	},
	{
		area: opens, name: "a press that another script keeps to itself", want: "pressed",
		check: async (t, s) => {
			s.html = (html) => html.replace("</body>", `<script>box.addEventListener("click", (e) => e.stopPropagation());</script></body>`);
			s.answer(opening, () => ({ wait: 1500 })); await t.start(s.address); await t.until(`document.readyState == "interactive"`); await t.click("press"); return until(t, /./);
		},
		mistakes: [[first, "f(on, keep, true)", "f(on, keep, false)"]],
	},
	{
		area: opens, name: "the first line of a list that shows two", want: "line one",
		check: async (t, s) => { s.answer(opening, () => ({ wait: 1500 })); await t.start(s.address); await t.until(`document.readyState == "interactive"`); await t.click("line", { x: 10, y: 8 }); return until(t, /./); },
		mistakes: [[web, "x.size < 2 ? 0 : -1", "x.size <= 2 ? 0 : -1"]],
	},
	{
		area: opens, name: "a list with several choices, and somebody has changed every one", want: "now salt",
		check: async (t, s) => { s.answer(opening, () => ({ wait: 1500 })); await t.start(s.address); await t.until(`document.readyState == "interactive"`); await t.click("many", { x: 10, y: 8 }); return until(t, /./); },
		mistakes: [[web, "every((o) => o.selected == o.defaultSelected)", "every((o) => o.selected != o.defaultSelected)"]],
	},
	{
		area: opens, name: "the browser's storage is full", want: "nothing can be stored",
		check: async (t, s) => {
			await t.go(s.address + "empty");
			await t.run(`(() => {
				const fill = (name, text) => { try { for (let i = 0; ; i++) localStorage.setItem(name + i, text); } catch {} };
				for (let n = 1 << 22; n; n >>= 1) fill("a" + n + "-", "a".repeat(n));
				for (const name of ["b", "c", "d", ""]) fill(name, "");
				try { for (let i = 97; i < 200; i++) localStorage.setItem(String.fromCharCode(i), ""); } catch {}
			})()`);
			await page(t, s);
			const said = await until(t, /./, 1000);
			await t.run("localStorage.clear()");
			return said;
		},
		mistakes: [[web, `localStorage.setItem("goweb?", "");`, ""]],
	},
	{
		area: opens, name: "a page whose .Body is missing says so", want: "nothing, and the page says that it stopped",
		check: async (t, s) => { s.html = (html) => html.replace(/<script type="application\/json"[^]*?<\/script>\s*/g, ""); await t.go(s.address); await t.until(`!document.getElementById("goweb-stopped").hidden`); return goes(t, "nothing"); },
		mistakes: [[first, "document.goweb = { at: location.href };", ""], [start, `if (document.readyState != "complete" && shared.at == location.href`, `if (document.readyState == "complete" && shared.at == location.href`]],
	},
	{
		area: opens, name: "the hints for whoever builds the page don't come", want: "pressed",
		check: async (t, s) => { s.answer(hints, () => ({ status: 404 })); await page(t, s); if (!(await arrives(s.log, 2)).some(({ name }) => hints.test(name))) return "nobody asked for them"; await sleep(200); await t.click("press"); return goes(t, (await out(t)) || "nothing"); },
		mistakes: [[web, "steps?.push([name, list]);", "steps.push([name, list]);"]],
	},
	{
		area: does, name: "SetValue in a field for numbers while somebody is in it", want: "written, 25",
		check: async (t, s) => { await page(t, s); await t.click("later"); await t.run(`document.getElementById("amount").focus()`); const said = await until(t, /./); return goes(t, said + ", " + (await t.run(`document.getElementById("amount").value`))); },
		mistakes: [[web, "if (selectionStart == null || x", "if (selectionStart == null && x"]],
	},
	{
		area: does, name: "keys with Ctrl, Alt, Cmd or Shift are none of the page's", want: "ArrowLeft, k",
		check: async (t, s) => {
			await page(t, s);
			await t.run(`(() => {
				const press = (key, more) => document.body.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true, ...more }));
				for (const more of ["ctrlKey", "altKey", "metaKey"]) press("k", { [more]: true });
				press("ArrowLeft", { shiftKey: true });
				press("ArrowLeft"); press("k");
			})()`);
			return out(t);
		},
		mistakes: [[web, "e.metaKey || ", ""], [web, "(e.shiftKey && x.Value.length > 1) || ", ""]],
	},
	{
		area: does, name: "SetText with the same text again", want: "1 change",
		check: async (t, s) => {
			await page(t, s);
			await t.run(`(() => { const e = document.getElementById("same"); new MutationObserver((list) => (e.title += list.map(() => "x").join(""))).observe(e, { childList: true, characterData: true, subtree: true }); })()`);
			for (let i = 0; i < 3; i++) await t.click("again");
			const n = await t.run(`document.getElementById("same").title.length`);
			return n == 1 ? "1 change" : n + " changes";
		},
		mistakes: [[web, "if (x.textContent != e.Text) x.textContent", "x.textContent"]],
	},
	{
		area: does, name: "Cancel with a name that no action has", want: "nothing, and the page says that it stopped",
		check: async (t, s) => { await page(t, s); await write(t, "nobody"); await t.click("cancel"); return goes(t, (await out(t)) || "nothing"); },
		mistakes: [[web, "known(e.ID);\n\t\t\tdrop(e.ID);", "drop(e.ID);"]],
	},
	{
		area: does, name: "Fire with a name that no action has", want: "nothing, and the page says that it stopped",
		check: async (t, s) => { await page(t, s); await write(t, "nobody"); await t.click("fire"); return goes(t, (await out(t)) || "nothing"); },
		mistakes: [[web, "known(e.ID);\n\t\t\tfire(e.ID, {});", "fire(e.ID, {});"]],
	},
	{
		area: does, name: "where a video is in its first second", want: "at 500",
		check: async (t, s) => { await page(t, s); await t.run(`(() => { const e = document.getElementById("clip"); e.currentTime = 0.5; e.dispatchEvent(new Event("timeupdate")); })()`); return out(t); },
		mistakes: [[web, "t.currentTime >= 0", "t.currentTime >= 1"]],
	},
	{
		area: does, name: "an adapter tells something that no action asks for", want: "rang",
		check: async (t, s) => { await page(t, s); await t.click("ring"); return goes(t, (await out(t)) || "nothing"); },
		mistakes: [[web, "if (!a) return;", ""]],
	},
	{
		area: leaves, name: "and it stops while it leaves: the next page doesn't say so", want: "The next page",
		check: async (t, s) => { await page(t, s); await write(t, "wrong"); await swap(t, s.address + "next"); await sleep(200); return goes(t, await t.text("next")); },
		mistakes: [[web, `if (!gone) document.getElementById("goweb-stopped")`, `document.getElementById("goweb-stopped")`]],
	},
	{
		area: leaves, name: "and an adapter hears of it", want: "1 bell",
		check: async (t, s) => { await page(t, s); await swap(t, s.address + "next"); return `${(await arrives(s.bells, 1, 1500)).length} bell`; },
		mistakes: [[web, "leaving.forEach((f) => f());\n\t\t//goweb:if on:pagehide", "//goweb:if on:pagehide"]],
	},
	{
		area: leaves, name: "but both are there for a moment: the next page works", want: "pressed",
		check: async (t, s) => {
			await page(t, s);
			await t.run(`(async () => {
				const next = new DOMParser().parseFromString(await (await fetch(location.href)).text(), "text/html"), old = [...document.body.childNodes];
				document.body.append(...next.body.childNodes);
				setTimeout(() => old.forEach((x) => x.remove()), 500);
			})()`);
			await sleep(3000); await t.click("press"); return goes(t, (await out(t)) || "nothing");
		},
		mistakes: [[start, "timer = clearTimeout(timer);\n", "\n"]],
	},
	{
		area: leaves, name: "before its code is there, and the next page has none: the browser sends its form", want: "sent",
		check: async (t, s) => {
			s.answer(opening, () => ({ wait: 2500 })); await t.start(s.address); await t.until(`document.readyState == "interactive"`);
			await swap(t, s.address + "next"); await t.click("send");
			return (await arrives(s.letters, 1, 1500)).length ? "sent" : "nothing";
		},
		mistakes: [[first, `if (document.readyState != "loading" && !page) return;`, ""]],
	},
	{
		area: hears, name: "nothing of a page that works, also after 20 seconds", want: "nothing",
		check: async (t, s) => { await page(t, s, "report"); await sleep(21000); return s.heard.join() || "nothing"; },
		mistakes: [[first, "!page.dataset.run && location.href == at", "!page.dataset.run || location.href == at"]],
	},
	{
		area: hears, name: "once of a field that another script has broken", want: "1 message, and the page says that it stopped",
		check: async (t, s) => {
			s.html = (html) => html.replace("</body>", `<script>document.getElementById("text").addEventListener("focus", ({ target }) => Object.defineProperty(target, "value", { get() { throw Error("a mistake of another script"); } }));</script></body>`);
			await page(t, s, "report"); await sleep(200); await t.click("text"); await t.type("ab"); await arrives(s.heard);
			return goes(t, `${s.heard.length} message`);
		},
		mistakes: [[web, "run(() => {\n\t\t\t\t\tthrow x;\n\t\t\t\t});", ";"]],
	},
	{
		area: hears, name: "once of code that is gone, after three attempts", want: "1 message after 3 attempts",
		check: async (t, s) => { s.answer(opening, () => ({ status: 500 })); await t.start(s.address + "report"); await sleep(22000); return `${s.heard.length} message after ${s.asked(opening)} attempts`; },
		mistakes: [[first, "if (told == location.href) return;", ""], [first, "tries > 1) return;", "tries > 2) return;"]],
	},
	{
		area: hears, name: "nothing of code that comes at the third attempt", want: "nothing",
		check: async (t, s) => { s.answer(opening, (n) => (n < 3 ? { status: 500 } : {})); await t.start(s.address + "report"); const ran = await works(t); await sleep(300); return s.heard.join() || (ran ? "nothing" : "the page doesn't work"); },
		mistakes: [[first, `t.tries > 1) tell`, `t.tries >= 1) tell`]],
	},
	{
		area: films, name: "Pause, and the page hears where the film stands", want: "playing, paused, and there",
		check: async (t, s) => { await page(t, s, "film"); await t.click("play"); await until(t, /playing/); await sleep(700); await t.click("pause"); return (await until(t, /paused/)) + ", and " + (await stands(t)); },
		mistakes: [[media, "Num: Math.round(at * 1000)", "Num: Math.round(at)"]],
	},
	{
		area: films, name: "Play when the browser wants another press first: the page hears where the film stands", want: "refused: Press first, and there",
		check: async (t, s) => {
			s.html = (html) => html.replace("</body>", `<script>const play = HTMLMediaElement.prototype.play; HTMLMediaElement.prototype.play = function () { return this.title ? Promise.reject(new DOMException(this.title, "NotAllowedError")) : play.call(this); };</script></body>`);
			await page(t, s, "film"); await t.click("play"); await until(t, /playing/); await sleep(700); await t.click("pause"); const before = await until(t, /paused/);
			await t.run(`(() => { document.getElementById("film").title = "Press first"; })()`); await t.click("play");
			return (await until(t, /refused/)).slice(before.length + 2) + ", and " + (await stands(t));
		},
		mistakes: [[media, `x.name == "NotAllowedError" ? "refused" : "broken"`, `x.name != "NotAllowedError" ? "refused" : "broken"`]],
	},
	{
		area: films, name: "Seek before the browser knows anything of the film", want: "at 3",
		check: async (t, s) => { await page(t, s, "film"); await go(t, 3000); await t.click("play"); return starts(t); },
		mistakes: [[media, `else v.addEventListener("loadedmetadata", () => seek(0.3), { once: true });`, ""]],
	},
	{
		area: films, name: "the same, and then Load, which starts over", want: "at 0",
		check: async (t, s) => { await page(t, s, "film"); await go(t, 3000); await t.click("again"); return starts(t); },
		mistakes: [],
	},
	{
		area: films, name: "it is over, and Play starts it from the beginning", want: "at 0",
		check: async (t, s) => { await page(t, s, "film"); await go(t, 5000); await t.click("play"); await until(t, /ended/); await t.click("play"); return starts(t, /ended.*playing/); },
		mistakes: [[media, "return begin(v, v.ended ? 0 : v.currentTime);", "return begin(v, v.ended ? 2 : v.currentTime);"]],
	},
	{
		area: films, name: "the file isn't there: the page hears it once at each attempt", want: "3 times in 3 attempts",
		check: async (t, s) => { s.lost = true; await page(t, s, "film"); return attempts(t); },
		mistakes: [],
	},
	{
		area: films, name: "the same, with the file's address in the element <video>", want: "3 times in 3 attempts",
		check: async (t, s) => { s.lost = true; s.html = (html) => html.replace(/<source[^>]*>/, "").replace('<video id="film"', '<video id="film" src="film.webm"'); await page(t, s, "film"); return attempts(t); },
		mistakes: [],
	},
	{
		area: films, name: "the same, and nobody has called Load: the page hears why", want: "broken: no file can be played",
		check: async (t, s) => { s.lost = true; await page(t, s, "film"); await t.click("play"); return until(t, /broken/, 20000); },
		mistakes: [],
	},
	{
		area: films, name: "somebody switches the captions off", want: "playing, no captions",
		check: async (t, s) => { await page(t, s, "film"); await t.click("english"); await t.click("play"); await until(t, /playing/); await t.run(`(() => { document.getElementById("film").textTracks[0].mode = "disabled"; })()`); return until(t, /captions/, 2000); },
		mistakes: [[media, "Value != place.lang", "Value == place.lang"]],
	},
	{
		area: films, name: "the same after Load", want: "playing, no captions",
		check: async (t, s) => { await page(t, s, "film"); await t.click("english"); await t.click("again"); await until(t, /playing/); await t.run(`(() => { document.getElementById("film").textTracks[0].mode = "disabled"; })()`); return until(t, /captions/, 2000); },
		mistakes: [],
	},
];
