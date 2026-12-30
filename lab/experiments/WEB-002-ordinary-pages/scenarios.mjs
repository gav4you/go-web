// The scenarios: what a visitor does on a small page, and what has to come out. The page is made twice.
// "plain" is JavaScript as it is written by hand. "page" names the page code in _pages/scenarios.go or
// _pages/second.go.
import { NotHere, sleep } from "./chrome.mjs";

const out = `<p id="out"></p>`;
const button = (id, text) => `<button id="${id}">${text}</button>`;

// Texts that run code if a page puts them into its HTML without care.
const run = "window.ran=1";
const hostile = [
	`<img src=x onerror=${run}>`, `"><script>${run}</script>`, `</script><script>${run}</script>`, `<!--<script>`, `]]><script>${run}</script>`,
	`' onmouseover='${run}`, `\${${run}}`, `{{constructor.constructor('${run}')()}}`, `\u2028${run}//`, `javascript:void(${run})`,
	`data:text/html,<script>${run}</script>`, `<svg/onload=${run}>`, `\0<b>`, `</title><script>${run}</script>`, `</textarea><script>${run}</script>`, `&lt;script&gt;${run}&lt;/script&gt;`,
];

// says is true when the page shows one of the two messages that the guide asks for, and told waits for that.
const says = `["goweb-waiting", "goweb-stopped"].some((id) => { const e = document.getElementById(id); return e?.offsetHeight > 0 && getComputedStyle(e).visibility == "visible"; })`;
const told = (t) => t.until(says, 6000);

// away does something that opens another page. The driver gets its answer first, because Safari's driver can
// wait forever for one from a page that has gone.
const away = (t, action) => t.run(`void setTimeout(() => { ${action}; }, 0)`);

// andBack opens other pages and comes back, so that the page starts again. It waits for the element id.
const andBack = async (t, site, id) => {
	for (let i = 1; i <= t.far; i++) {
		await t.start(`${site}empty/${i}`);
		await t.until(`location.pathname == "/empty/${i}" && document.readyState == "complete"`);
	}
	await away(t, `history.go(${-t.far})`);
	await t.until(`!!document.getElementById("${id}") && document.readyState == "complete"`);
	await sleep(500);
};

// pressed says what came of a button that the visitor has pressed. When the page has just come back, its code can
// still be on the way.
const pressed = async (t) => {
	await t.until(`!!document.getElementById("out")?.textContent || ${says}`, 6000);
	return (await t.text("out")) || `the button does nothing, ${(await told(t)) ? "and the page says so" : "without a message"}`;
};

// counted presses the button of the counter.
const counted = async (t) => { await t.click("count"); return pressed(t); };

// turbo puts another body in the place of the page's own, as the library Turbo does when somebody opens a page.
// The scripts in the new body run, and what is in the head stays.
const turbo = async (t, body) => {
	await t.run(`(async () => {
		window.put = (body) => {
			document.body.replaceWith(body);
			for (const old of body.querySelectorAll("script")) {
				const script = document.createElement("script");
				for (const a of old.attributes) script.setAttribute(a.name, a.value);
				script.textContent = old.textContent;
				old.replaceWith(script);
			}
			out.textContent = "";
		};
		put(${body});
		window.opened = true;
	})()`);
	await t.until("window.opened");
	await sleep(300);
};

// copied presses the button, and says what the page wants to put into the clipboard.
const copied = async (t) => {
	await t.run(`navigator.clipboard.writeText = async (text) => { window.copied = text; }`);
	await t.click("copy");
	return (await t.run("window.copied")) || "page code has nothing for the clipboard";
};

export const scenarios = [
	// What a visitor does
	{
		area: "What a visitor does", name: "draw where somebody clicks", page: "Place", want: "120,30",
		html: `<div id="area" style="width:300px;height:100px;background:#eee"></div>` + out,
		plain: `area.onclick = (e) => { out.textContent = e.offsetX + "," + e.offsetY; };`,
		check: async (t) => { await t.click("area", { x: 120, y: 30 }); const said = await t.text("out"); return said.includes("120") ? "120,30" : `the page only gets "${said.trim()}"`; },
	},
	{
		area: "What a visitor does", name: "a menu of its own for the right button", page: "Menu", want: "only its own menu",
		html: `<div id="area" style="width:300px;height:100px;background:#eee"></div>` + out,
		plain: `area.oncontextmenu = (e) => { e.preventDefault(); out.textContent = "menu"; };`,
		check: async (t) => {
			await t.run(`addEventListener("contextmenu", (e) => { window.browsers = !e.defaultPrevented; })`);
			await t.click("area", { button: "right" });
			return (await t.run("window.browsers")) ? "the browser's menu opens, too" : "only its own menu";
		},
	},
	{
		area: "What a visitor does", name: "drag a card to another place", page: "Drag", want: "moved",
		html: `<div id="card" draggable="true" style="width:100px;height:50px;background:#eee">Card</div><div id="done" style="width:200px;height:100px;background:#ddd">Done</div>` + out,
		plain: `card.ondragstart = (e) => e.dataTransfer.setData("text/plain", "card"); done.ondragover = (e) => e.preventDefault(); done.ondrop = (e) => { e.preventDefault(); out.textContent = "moved"; };`,
		check: async (t) => {
			await t.drag("card", "done");
			return (await t.text("out")).includes("moved") ? "moved" : "the browser doesn't let the card go there";
		},
	},
	{
		area: "What a visitor does", name: "a letter as a shortcut, and typing in a field", page: "Shortcut", want: "make, then 1",
		html: `<input id="field">` + out,
		plain: `let n = 0; onkeydown = (e) => { if (e.key == "k" && !e.target.matches("input")) { e.preventDefault(); out.textContent = ++n; } };`,
		check: async (t) => {
			await t.click("field"); await t.type("make"); const typed = await t.run("field.value");
			await t.run("field.blur()"); await t.press("k");
			return typed + ", then " + (await t.text("out"));
		},
	},
	{
		area: "What a visitor does", name: "Enter opens a row, and also presses the button in it", page: "Row", want: "opened, removed",
		html: `<div id="row" tabindex="0">Milk ${button("remove", "Remove")}</div>` + out,
		plain: `row.onkeydown = (e) => { if (e.key == "Enter" && e.target == row) out.textContent = "opened"; }; remove.onclick = () => { out.textContent = "removed"; };`,
		check: async (t) => {
			await t.run("row.focus()"); await t.press("Enter"); const first = await t.text("out");
			await t.run("document.getElementById('remove').focus()"); await t.press("Enter");
			return first + ", " + (await t.text("out"));
		},
	},
	{
		area: "What a visitor does", name: "Enter in a field of a list saves it", page: "Edit", want: "saved",
		html: `<ul id="list"><li><input id="field"></ul>` + out,
		plain: `list.onkeydown = (e) => { if (e.key == "Enter") out.textContent = "saved"; };`,
		check: async (t) => { await t.click("field"); await t.type("milk"); await t.press("Enter"); return t.text("out"); },
	},
	{
		area: "What a visitor does", name: "Enter ends a word in Japanese typing, and sends nothing", page: "Enter", want: "nothing sent",
		html: `<input id="field">` + out,
		plain: `field.onkeydown = (e) => { if (e.key == "Enter" && !e.isComposing && e.keyCode != 229) out.textContent = "sent"; };`,
		check: async (t) => {
			await t.click("field");
			await t.compose("日本", "Enter");
			return (await t.text("out")) || "nothing sent";
		},
	},
	{
		area: "What a visitor does", name: "Chrome fills in an address, and nobody presses Enter", page: "Enter", want: "nothing sent",
		html: `<form><input id="field" name="name" autocomplete="name"><input name="email" autocomplete="email"><input name="city" autocomplete="address-level2"><input name="zip" autocomplete="postal-code"></form>` + out,
		plain: `field.onkeydown = (e) => { if (e.key == "Enter") out.textContent = "sent"; };`,
		check: async (t) => {
			await t.autofill("field", { NAME_FULL: "Dana Example", EMAIL_ADDRESS: "dana@example.test", ADDRESS_HOME_CITY: "Haifa", ADDRESS_HOME_ZIP: "12345" });
			if (!(await t.until("field.value == 'Dana Example'"))) throw new NotHere("this browser doesn't fill it in");
			return (await t.text("out")) || "nothing sent";
		},
	},
	{
		area: "What a visitor does", name: "the page turns letters into capitals while somebody types", page: "Capitals", want: "ABXYCD",
		html: `<input id="code">`,
		plain: `code.oninput = () => { const at = code.selectionStart; code.value = code.value.toUpperCase(); code.setSelectionRange(at, at); };`,
		check: async (t) => { await t.click("code"); await t.type("abcd"); await t.press("ArrowLeft"); await t.press("ArrowLeft"); await t.type("xy"); return t.run("code.value"); },
	},
	{
		area: "What a visitor does", name: "a button ticks a box that somebody used before", page: "All", want: "ticked",
		html: button("all", "All") + `<input type="checkbox" id="box">`,
		plain: `let on = false; box.onchange = () => { on = box.checked; }; document.getElementById("all").onclick = () => { on = !on; box.checked = on; };`,
		check: async (t) => { await t.click("box"); await t.click("box"); await t.click("all"); return (await t.run("box.checked")) ? "ticked" : "not ticked, and the page thinks that it is"; },
	},
	{
		area: "What a visitor does", name: "which field of a form was typed in", page: "Which", want: "city Haifa",
		html: `<form id="form"><input name="name" id="name"><input name="city" id="city"></form>` + out,
		plain: `form.oninput = (e) => { out.textContent = e.target.name + " " + e.target.value; };`,
		check: async (t) => { await t.click("city"); await t.type("Haifa"); return t.text("out"); },
	},
	{
		area: "What a visitor does", name: "several choices in one list", page: "Choices", want: "b c",
		html: `<form id="form"><select id="list" name="list" multiple><option>a<option>b<option>c</select></form>` + out,
		plain: `list.onchange = () => { out.textContent = [...list.selectedOptions].map((o) => o.value).join(" "); };`,
		check: async (t) => {
			await t.run(`list.options[1].selected = list.options[2].selected = true, list.dispatchEvent(new Event("change", { bubbles: true }))`);
			return t.text("out");
		},
	},
	{
		area: "What a visitor does", name: "which button sent a form, and what was in it", page: "Pressed", want: "delete Haifa",
		html: `<form id="form"><input name="city" id="city"><button name="do" value="save">Save</button><button name="do" value="delete" id="delete">Delete</button></form>` + out,
		plain: `form.onsubmit = (e) => { e.preventDefault(); const all = new FormData(form); out.textContent = e.submitter.value + " " + all.get("city"); };`,
		check: async (t) => { await t.click("city"); await t.type("Haifa"); await t.click("delete"); return t.text("out"); },
	},
	{
		area: "What a visitor does", name: "the text in a chosen file", page: "File", want: "hello",
		html: `<input type="file" id="file">` + out,
		plain: `file.onchange = async () => { out.textContent = await file.files[0].text(); };`,
		check: async (t, { file }) => {
			await t.choose("file", file);
			await t.until("out.textContent != ''");
			const said = (await t.text("out")).trim(); return said == "hello" ? said : `the page only gets "${said}"`;
		},
	},
	{
		area: "What a visitor does", name: "text with bold letters, written in the page", page: "Rich", want: "texts",
		html: `<div id="rich" contenteditable>text</div>` + out,
		plain: `rich.oninput = () => { out.textContent = rich.innerText; };`,
		check: async (t) => {
			await t.click("rich"); await t.run("getSelection().selectAllChildren(rich), getSelection().collapseToEnd()"); await t.type("s");
			const said = (await t.text("out")).trim(); return said.includes("texts") ? "texts" : `the page only gets "${said}"`;
		},
	},
	{
		area: "What a visitor does", name: "a question before unsaved text is lost", page: "Unsaved", want: "the browser asks",
		html: `<textarea id="text"></textarea>` + out,
		plain: `onbeforeunload = (e) => e.preventDefault();`,
		check: async (t, { site }) => {
			await t.click("text"); await t.type("a");
			return (await t.leave(site + "empty")) ? "the browser asks" : "the text is lost without a question";
		},
	},
	{
		area: "What a visitor does", name: "a field that the browser fills again after Back", page: "Restored", want: "Dana, sent Dana", memory: false,
		html: `<input id="field">` + button("send", "Send") + out,
		plain: `send.onclick = () => { out.textContent = "sent " + field.value; };`,
		check: async (t, { site }) => {
			await t.click("field"); await t.type("Dana");
			await andBack(t, site, "field");
			if (!(await t.run("field.value"))) throw new NotHere("this browser came back to an empty field");
			await t.click("send"); return (await t.run("field.value")) + ", " + (await t.text("out"));
		},
	},
	{
		area: "What a visitor does", name: "a form with a field that is called id", page: "Order", want: "order 42",
		html: `<form id="order"><input type="hidden" name="id" value="42"><button id="send">Save</button></form>` + out,
		plain: `const order = document.getElementById("order"); order.onsubmit = (e) => { e.preventDefault(); out.textContent = "order " + new FormData(order).get("id"); };`,
		check: async (t) => { await t.click("send"); return t.text("out"); },
	},
	{
		area: "What a visitor does", name: "a form with fields that are called submit, elements, reset and so on", page: "Names", want: "abcdefghijk",
		html: `<form id="form">${["action", "method", "submit", "elements", "reset", "length", "name", "target", "parentNode", "requestSubmit", "hidden"].map((name, i) => `<input name="${name}" value="${String.fromCharCode(97 + i)}">`).join("")}<button id="send">Save</button></form>` + out,
		plain: `const form = document.getElementById("form"); form.onsubmit = (e) => { e.preventDefault(); out.textContent = [...new FormData(form).values()].join(""); };`,
		check: async (t) => { await t.click("send"); return t.text("out"); },
	},
	{
		area: "What a visitor does", name: "a field that stands outside of its form", page: "Which", want: "street Haifa",
		html: `<form id="form"><input name="city" id="city"></form><input name="street" id="street" form="form">` + out,
		plain: `document.oninput = (e) => { if (e.target.form == form) out.textContent = e.target.name + " " + e.target.value; };`,
		check: async (t) => { await t.click("street"); await t.type("Haifa"); return (await t.text("out")) || "the page doesn't hear of it"; },
	},
	{
		area: "What a visitor does", name: "a check of two fields, and then the browser sends the form", page: "Same", want: "not the same, then sent",
		html: `<form id="form" action="/signup" method="post"><input type="password" name="one" id="one"><input type="password" name="two" id="two"><button id="send">Send</button></form>` + out,
		plain: `form.oninput = () => { send.disabled = one.value != two.value; out.textContent = send.disabled ? "not the same" : ""; };`,
		check: async (t) => {
			const there = () => t.run(`location.pathname == "/signup"`);
			await t.fill("one", "a"); await t.fill("two", "b"); await t.click("send"); await sleep(200);
			const first = (await there()) ? "sent although it's wrong" : await t.text("out");
			await t.fill("two", "a"); await t.click("send"); await t.until(`location.pathname == "/signup"`);
			return first + ", then " + ((await there()) ? "sent" : "not sent");
		},
	},
	{
		area: "What a visitor does", name: "a field that is somebody else's web component", page: "Component", want: "abc",
		html: `<x-field id="field"></x-field><script>customElements.define("x-field", class extends HTMLElement { constructor() { super(); this.attachShadow({ mode: "open" }).innerHTML = "<input>"; } get value() { return this.shadowRoot.firstChild.value; } });</script>` + out,
		plain: `field.oninput = () => { out.textContent = field.value; };`,
		check: async (t) => { await t.click("field"); await t.type("abc"); return t.text("out"); },
	},
	{
		area: "What a visitor does", name: "a button in a row of a list with numbers", page: "Numbered", want: "remove",
		html: `<ol><li id="row" value="7">Milk ${button("remove", "Remove")}</ol>` + out,
		plain: `remove.onclick = (e) => { out.textContent = e.currentTarget.id; };`,
		check: async (t) => { await t.click("remove"); const said = await t.text("out"); return said == "remove" ? said : `the page only gets "${said}"`; },
	},
	{
		area: "What a visitor does", name: "a link that the page answers itself", page: "More", want: "opened",
		html: `<a id="more" href="/empty/1">More</a>` + out,
		plain: `more.onclick = (e) => { e.preventDefault(); out.textContent = "opened"; };`,
		check: async (t) => { await t.click("more"); await sleep(500); return (await t.text("out")) || "the browser follows the link"; },
	},
	{
		area: "What a visitor does", name: "a section that opens and closes (details)", page: "Details", want: "open, closed",
		html: `<details id="details"><summary id="summary">More</summary>Text</details>` + out,
		plain: `details.ontoggle = () => { out.textContent = details.open ? "open" : "closed"; };`,
		check: async (t) => {
			const said = [];
			for (let i = 0; i < 2; i++) { await t.click("summary"); await sleep(100); said.push((await t.text("out")).trim()); }
			return said.join() == "open,closed" ? "open, closed" : `the page only gets "${said.join('" and "')}"`;
		},
	},
	{
		area: "What a visitor does", name: "a button that copies a text", page: "Copy", want: "abc",
		html: button("copy", "Copy") + out,
		plain: `copy.onclick = () => navigator.clipboard.writeText("abc");`,
		check: copied,
	},
	{
		area: "What a visitor does", name: "a button that copies a text, with an adapter of one line", page: "Clip", want: "abc",
		html: button("copy", "Copy") + out,
		plain: `copy.onclick = () => navigator.clipboard.writeText("abc");`,
		check: copied,
	},
	{
		area: "What a visitor does", name: "Ctrl and S save, and S alone doesn't", page: "Control", want: "saved, and nothing else opens",
		html: out,
		plain: `onkeydown = (e) => { if ((e.ctrlKey || e.metaKey) && e.key == "s") { e.preventDefault(); out.textContent = "saved"; } };`,
		check: async (t) => {
			await t.press("s");
			if (await t.text("out")) return "S alone saves";
			// The test keeps the browser's own window closed, as nothing here could answer it.
			await t.run(`addEventListener("keydown", (e) => { window.browsers = !e.defaultPrevented; e.preventDefault(); })`);
			await t.chord("s");
			return ((await t.text("out")) || "not saved") + ", and " + ((await t.run("window.browsers")) ? "the browser's own window opens" : "nothing else opens");
		},
	},

	// What the page shows
	{
		area: "What a page shows", name: "a circle in a picture (SVG)", page: "Circle", want: "80 wide",
		html: `<svg id="area" width="200" height="200"></svg>`,
		plain: `const c = document.createElementNS("http://www.w3.org/2000/svg", "circle"); c.id = "c"; for (const [name, value] of [["cx", 50], ["cy", 50], ["r", 40]]) c.setAttribute(name, value); area.append(c);`,
		check: async (t) => (await t.run("document.getElementById('c').getBoundingClientRect().width")) + " wide",
	},
	{
		area: "What a page shows", name: "a chart on a canvas", page: "Chart", want: "drawn",
		html: `<canvas id="chart" width="100" height="100"></canvas>`,
		plain: `chart.getContext("2d").fillRect(10, 10, 50, 50);`,
		check: async (t) => ((await t.run("chart.getContext('2d').getImageData(20, 20, 1, 1).data[3]")) ? "drawn" : "page code has nothing to draw with"),
	},
	{
		area: "What a page shows", name: "a price: 3 times 2.50", page: "Price", want: "7.50",
		html: `<input id="price">` + out,
		plain: `price.oninput = () => { out.textContent = (3 * price.value).toFixed(2); };`,
		check: async (t) => { await t.click("price"); await t.fill("price", "2.50"); return t.text("out"); },
	},
	{
		area: "What a page shows", name: "today's date", page: "Today", want: new Date().toISOString().slice(0, 10), shown: "the date",
		html: out,
		plain: `out.textContent = new Date().toISOString().slice(0, 10);`,
		check: (t) => t.text("out"),
	},
	{
		area: "What a page shows", name: "a dice", page: "Dice", want: "1 to 6",
		html: button("roll", "Roll") + out,
		plain: `roll.onclick = () => { out.textContent = 1 + Math.floor(6 * Math.random()); };`,
		check: async (t) => { await t.click("roll"); return /^[1-6]$/.test(await t.text("out")) ? "1 to 6" : "nothing"; },
	},
	{
		area: "What a page shows", name: "a stopwatch, after another tab was in front", page: "Stopwatch", want: "the right time",
		html: button("begin", "Start") + out,
		plain: `begin.onclick = () => { const start = Date.now(); setInterval(() => { out.textContent = ((Date.now() - start) / 1000).toFixed(1); }, 100); };`,
		check: async (t, { browser }) => {
			await t.run(`void (document.addEventListener("visibilitychange", () => { window.hidden ||= document.hidden; }), begin.addEventListener("click", () => { window.began = Date.now(); }))`);
			await t.click("begin");
			const other = await browser.tab(); await sleep(5000); await other.close(); await t.front();
			if (!(await t.run("window.hidden"))) throw new NotHere("this browser goes on showing the tab");
			// A browser lets the timers of a hidden tab wait, up to a minute. What counts is what somebody sees who comes back.
			return (await t.until("Math.abs((Date.now() - window.began) / 1000 - parseFloat(out.textContent)) < 0.5")) ? "the right time" : "another time";
		},
	},
	{
		area: "What a page shows", name: "20 more rows at the end of a list, and not before", page: "Scroll", want: "20, 20, 40",
		html: `<style>.tall { height: 100px }</style><ul id="list"></ul>`,
		plain: `const more = () => { for (let i = 0; i < 20; i++) { const row = document.createElement("li"); row.className = "tall"; row.textContent = "row"; list.append(row); } end.observe(list.lastChild); }; const end = new IntersectionObserver((l) => l.forEach((x) => { if (x.isIntersecting) { end.unobserve(x.target); more(); } })); more();`,
		check: async (t) => {
			const rows = () => t.run("list.children.length"); const seen = [await rows()];
			await t.run("scrollTo(0, 50)"); await sleep(200); seen.push(await rows());
			await t.run("scrollTo(0, 1e6)"); await sleep(200); seen.push(await rows());
			return seen.join(", ");
		},
	},
	{
		area: "What a page shows", name: "another page for a narrow window", page: "Narrow", want: "narrow",
		html: out,
		plain: `const m = matchMedia("(max-width: 600px)"); const show = () => { out.textContent = m.matches ? "narrow" : "wide"; }; m.onchange = show; show();`,
		check: async (t) => {
			await t.resize(500, 800); await sleep(200);
			if ((await t.run("innerWidth")) > 600) throw new NotHere("its window doesn't get that narrow");
			const said = (await t.text("out")).trim(); return said == "narrow" ? said : `the page only gets "${said}"`;
		},
	},
	{
		area: "What a page shows", name: "the part that the address names (#done)", page: "Address", want: "done, open", address: "#done",
		html: out,
		plain: `const show = () => { out.textContent = location.hash.slice(1); }; onhashchange = show; show();`,
		check: async (t) => {
			const first = await t.text("out"); await t.run("location.hash = 'open'"); await sleep(100);
			const said = [first.trim(), (await t.text("out")).trim()]; return said.join() == "done,open" ? "done, open" : `the page only gets "${said.join('" and "')}"`;
		},
	},
	{
		area: "What a page shows", name: "Back returns to page 1 of a list", page: "Back", want: "page 2, page 1",
		html: button("next", "Next") + `<p id="out">page 1</p>`,
		plain: `const show = () => { out.textContent = "page " + (history.state || 1); }; next.onclick = () => { history.pushState(2, "", "?page=2"); show(); }; onpopstate = show;`,
		check: async (t) => { await t.click("next"); const first = await t.text("out"); await away(t, "history.back()"); await sleep(300); return first + ", " + ((await t.text("out")) || "the page is gone"); },
	},
	{
		area: "What a page shows", name: "the newest message at the end of a long chat", page: "Chat", want: "it is seen, and the cursor stays",
		html: `<ul id="list" style="height:100px;overflow:auto">${"<li>old</li>".repeat(20)}</ul><input id="field">` + out,
		plain: `field.onkeydown = (e) => { if (e.key == "Enter") { const li = document.createElement("li"); li.textContent = "new"; list.append(li); li.scrollIntoView({ block: "nearest" }); } };`,
		check: async (t) => {
			await t.click("field"); await t.press("Enter"); await sleep(200);
			const seen = await t.run(`(() => { const a = list.getBoundingClientRect(), last = list.lastElementChild; return last.textContent == "new" && last.getBoundingClientRect().bottom <= a.bottom + 1; })()`);
			return (seen ? "it is seen" : "it stays below the edge") + ", and the cursor " + ((await t.run("document.activeElement.id")) == "field" ? "stays" : "leaves the field");
		},
	},
	{
		area: "What a page shows", name: "a time as the visitor's clock shows it", page: "Noon", want: "as the visitor's clock",
		html: out,
		plain: `const noon = new Date(43200000); out.textContent = noon.getHours() + ":" + String(noon.getMinutes()).padStart(2, "0");`,
		check: async (t) => {
			const [clock, away] = await t.run(`[new Date(43200000).getHours() + ":" + String(new Date(43200000).getMinutes()).padStart(2, "0"), new Date(43200000).getTimezoneOffset()]`);
			if (!away) throw new NotHere("its clock shows UTC");
			const said = await t.text("out"); return said == clock ? "as the visitor's clock" : `the page shows ${said}, as in UTC, and not ${clock}`;
		},
	},
	{
		area: "What a page shows", name: "a table that becomes a file", page: "Table", want: "2 rows",
		html: `<a id="save" download="table.csv">Save</a>`,
		plain: `save.href = URL.createObjectURL(new Blob(["Milk;2,50\\nTea;#1, 100%\\n"], { type: "text/csv" }));`,
		check: async (t) => ((await t.run("fetch(save.href).then((r) => r.text())")) == "Milk;2,50\nTea;#1, 100%\n" ? "2 rows" : "another text"),
	},

	// The server
	{
		area: "What a page sends and gets", name: "data in the page (JSON)", page: "Data", want: "Go: one, two", data: `{"Title":"Go","Lessons":["one","two"]}`,
		html: out,
		plain: `const c = JSON.parse(document.getElementById("goweb-data").textContent); out.textContent = c.Title + ": " + c.Lessons.join(", ");`,
		check: (t) => t.text("out"),
	},
	{
		area: "What a page sends and gets", name: "70,000 letters are saved", page: "Large", want: "200 70002",
		html: button("send", "Save") + out,
		plain: `send.onclick = async () => { const r = await fetch("/length", { method: "PUT", body: JSON.stringify("a".repeat(70000)) }); out.textContent = r.status + " " + (await r.text()); };`,
		check: async (t) => { await t.click("send"); await t.until("out.textContent != ''"); return t.text("out"); },
	},
	{
		area: "What a page sends and gets", name: "five saves of a long text, one after each key, with a slow server", page: "Draft", want: "5 of 5 saved",
		html: `<textarea id="text">${"a".repeat(15000)}</textarea>` + out,
		plain: `let saved = 0; text.oninput = async () => { const r = await fetch("/slowly", { method: "PUT", body: JSON.stringify(text.value) }); if (r.ok) out.textContent = ++saved; };`,
		check: async (t) => { await t.run("text.focus()"); await t.type("quick"); await sleep(1200); return ((await t.text("out")) || 0) + " of 5 saved"; },
	},
	{
		area: "What a page sends and gets", name: "a choice that is sent at once, and then Back", page: "Vote", want: "1 vote", memory: false,
		html: `<select id="vote"><option>choose<option>yes<option>no</select>` + out,
		plain: `vote.onchange = async () => { const r = await fetch("/left", { method: "POST", body: JSON.stringify(vote.value) }); out.textContent = "sent " + r.status; };`,
		check: async (t, { site, left }) => {
			left.length = 0;
			await t.run("vote.focus()"); await t.press("n"); await t.press("Tab"); await t.until("out.textContent != ''");
			await andBack(t, site, "vote");
			return left.length == 1 ? "1 vote" : left.length + " votes";
		},
	},
	{
		area: "What a page sends and gets", name: "a new comment, as a visitor with a token in a header", page: "Comment", want: "201 created",
		html: button("send", "Send") + out,
		plain: `send.onclick = async () => { const r = await fetch("/comments", { method: "POST", headers: { Authorization: "Token abc" }, body: JSON.stringify("hello") }); out.textContent = r.status + " " + (await r.text()); };`,
		check: async (t) => { await t.click("send"); await t.until("out.textContent != ''"); return t.text("out"); },
	},
	{
		area: "What a page sends and gets", name: "a choice that the server knows on the next visit (cookie)", page: "Theme", want: "200 theme=dark",
		html: button("send", "Dark") + out,
		plain: `send.onclick = async () => { document.cookie = "theme=dark; path=/"; const r = await fetch("/cookie"); document.cookie = "theme=; path=/; max-age=0"; out.textContent = r.status + " " + (await r.text()); };`,
		check: async (t) => { await t.click("send"); await t.until("out.textContent != ''"); const said = (await t.text("out")).trim(); return said == "200" ? "the server gets no cookie" : said; },
	},
	{
		area: "What a page sends and gets", name: "answers that come in another order than the questions", page: "Search", want: "200 results for abc",
		html: `<input id="field">` + out,
		plain: `let stop; field.oninput = async () => { stop?.abort(); stop = new AbortController(); try { const r = await fetch("/search?q=" + field.value, { signal: stop.signal }); out.textContent = r.status + " " + (await r.text()); } catch {} };`,
		check: async (t) => { await t.click("field"); await t.type("abc"); await sleep(900); return t.text("out"); },
	},
	{
		area: "What a page sends and gets", name: "a last word when somebody leaves", page: "Left", want: "bye",
		html: out,
		plain: `onpagehide = () => navigator.sendBeacon("/left", JSON.stringify("bye"));`,
		check: async (t, { site, left }) => { left.length = 0; await away(t, `location.href = ${JSON.stringify(site + "empty")}`); await sleep(500); return left[0]?.replaceAll('"', "") || "nothing"; },
	},
	{
		area: "What a page sends and gets", name: "a visitor who is signed in with a cookie", page: "Visitor", want: "200 visitor=dana",
		html: button("send", "Send") + out,
		plain: `send.onclick = async () => { const r = await fetch("/cookie"); out.textContent = r.status + " " + (await r.text()); };`,
		check: async (t) => { await t.run(`document.cookie = "visitor=dana; path=/"`); await t.click("send"); await t.until("out.textContent != ''"); await t.run(`document.cookie = "visitor=; path=/; max-age=0"`); return t.text("out"); },
	},
	{
		area: "What a page sends and gets", name: "data from another website", page: "Elsewhere", want: "200 for everybody", data: `{"Text":"ELSEWHERE/public"}`,
		html: out,
		plain: `fetch(JSON.parse(document.getElementById("goweb-data").textContent).Text).then(async (r) => { out.textContent = r.status + " " + (await r.text()); });`,
		check: async (t) => { await t.until("out.textContent != ''"); return t.text("out"); },
	},
	{
		area: "What a page sends and gets", name: "a row that the server has made with a template (HTML)", page: "Part", want: "Milk",
		html: button("ask", "Ask") + `<ul id="list"></ul>`,
		plain: `ask.onclick = async () => { const r = await fetch("/row"); list.innerHTML = await r.text(); };`,
		check: async (t) => { await t.click("ask"); await t.until("list.textContent != ''"); return (await t.run("list.querySelector('b')?.textContent")) || `the page shows "${await t.text("list")}"`; },
	},
	{
		area: "What a page sends and gets", name: "an order, and then the page that the server names", page: "Buy", want: "/empty/42",
		html: button("send", "Buy") + out,
		plain: `send.onclick = async () => { const r = await fetch("/order", { method: "POST" }); location.href = r.url; };`,
		check: async (t) => { await t.click("send"); return (await t.until(`location.pathname == "/empty/42"`, 1500)) ? "/empty/42" : "the page stays"; },
	},
	{
		area: "What a page sends and gets", name: "a photo in a form", page: "Photo", want: "200 the photo is there",
		html: `<form id="form"><input type="file" name="photo" id="photo"><button id="send">Send</button></form>` + out,
		plain: `form.onsubmit = async (e) => { e.preventDefault(); const r = await fetch("/upload", { method: "POST", body: new FormData(form) }); out.textContent = r.status + " " + (await r.text()); };`,
		check: async (t, { file }) => { await t.choose("photo", file); await t.click("send"); await t.until("out.textContent != ''"); return t.text("out"); },
	},
	{
		area: "What a page sends and gets", name: "news that the server sends by itself", page: "Live", want: "news",
		html: out,
		plain: `new EventSource("/live").onmessage = (e) => { out.textContent = e.data; };`,
		check: async (t) => { await t.until("out.textContent != ''", 2000); return (await t.text("out")) || "page code has nothing for it"; },
	},

	// Conditions
	{
		area: "What happens to a page", name: "opened from the disk, without a server", page: "Counter", want: "1", from: "disk",
		html: button("count", "Count") + out,
		plain: `let n = 0; count.onclick = () => { out.textContent = ++n; };`,
		check: counted,
	},
	{
		area: "What happens to a page", name: "shown in a frame with sandbox", page: "Counter", want: "1", from: "frame",
		html: button("count", "Count") + out,
		plain: `let n = 0; count.onclick = () => { out.textContent = ++n; };`,
		check: (t) => t.inFrame(counted),
	},
	{
		area: "What happens to a page", name: "its code never arrives", page: "Counter", want: "the page says so", from: "missing",
		html: button("count", "Count") + out,
		plain: `const waiting = document.createElement("p"); waiting.id = "goweb-waiting"; waiting.textContent = "A part of this page is missing."; document.body.append(waiting);`,
		check: async (t) => ((await told(t)) ? "the page says so" : "the visitor isn't told"),
	},
	{
		area: "What happens to a page", name: "a new release comes while somebody fills in its form", page: "release", want: "sent",
		html: `<form id="form"><input name="name" id="name"><button id="send">Send</button></form>` + out,
		plain: `form.onsubmit = (e) => { e.preventDefault(); out.textContent = "sent"; };`,
		check: async (t) => {
			await t.run(`fetch("/deploy")`); await t.click("name"); await t.type("Dana");
			for (let i = 0; i < 3; i++) { await t.click("send"); await sleep(500); }
			const said = await t.text("out"); return said.startsWith("sent") ? "sent" : `after three tries, the page says "${said}"`;
		},
	},
	{
		area: "What happens to a page", name: "two clicks before its code has arrived", page: "Counter", want: "2", from: "slow",
		html: button("count", "Count") + out,
		plain: `let n = 0; count.onclick = () => { out.textContent = ++n; };`,
		check: async (t) => { await t.click("count"); await t.click("count"); await sleep(1500); return (await t.text("out")) || "both are lost, without a message"; },
	},
	{
		area: "What happens to a page", name: "a form is sent before its code has arrived", page: "Pressed", want: "save Haifa", from: "slow",
		html: `<form id="form"><input name="city" id="city"><button name="do" value="save" id="save">Save</button></form>` + out,
		plain: `form.onsubmit = (e) => { e.preventDefault(); const all = new FormData(form); out.textContent = e.submitter.value + " " + all.get("city"); };`,
		check: async (t) => {
			await t.run(`city.value = "Haifa"`); await t.click("save"); await t.until("!!out.textContent");
			return (await t.text("out")) || ((await t.run("location.search")) ? "the browser sends it to the page's own address, and what was written is gone" : "nothing happens");
		},
	},
	{
		area: "What happens to a page", name: "translated by the browser", page: "Counter", want: "1",
		html: button("count", "Count") + `<p id="out">0</p>`,
		plain: `let n = 0; count.onclick = () => { out.textContent = ++n; };`,
		check: async (t) => {
			// Google Translate puts each text into two <font> elements.
			await t.run(`(() => { const w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT), l = []; while (w.nextNode()) if (w.currentNode.data.trim() && !w.currentNode.parentElement.closest("script")) l.push(w.currentNode); for (const x of l) { const a = document.createElement("font"), b = document.createElement("font"); a.append(b); x.replaceWith(a); b.append(x.data); } })()`);
			await t.click("count"); return t.text("out");
		},
	},
	{
		area: "What happens to a page", name: "left and opened again with Back", page: "Counter", want: "2, from memory",
		html: button("count", "Count") + out,
		plain: `let n = 0; count.onclick = () => { out.textContent = ++n; };`,
		check: async (t, { site }) => {
			// Now and then, Firefox doesn't keep a page. Then it starts again, and gets another chance.
			for (let i = 0; i < 3; i++) {
				await t.click("count"); await t.run(`addEventListener("pageshow", (e) => { window.kept = e.persisted; })`);
				await away(t, `location.href = ${JSON.stringify(site + "empty")}`); await t.until("location.pathname == '/empty' && document.readyState == 'complete'");
				await away(t, "history.back()"); await t.until("!!document.getElementById('count')");
				if (await t.until("window.kept", 1000)) { await t.click("count"); return (await t.text("out")) + ", from memory"; }
			}
			throw new NotHere("this browser doesn't keep the page");
		},
	},
	{
		area: "What happens to a page", name: "open in two tabs", page: "Tabs", want: "dark",
		html: button("send", "Dark") + out,
		plain: `send.onclick = () => localStorage.setItem("theme", "dark"); onstorage = (e) => { out.textContent = e.newValue; };`,
		check: async (t, { browser, address }) => {
			const other = await browser.tab(address); await other.click("send"); await t.until("out.textContent != ''"); await other.close();
			await t.run("localStorage.clear()"); return (await t.text("out")).replace(" 0 ", "").trim();
		},
	},
	{
		area: "What happens to a page", name: `gets ${hostile.length} texts from strangers that try to run code`, page: "Hostile", want: `${hostile.length} are shown, none runs`,
		data: JSON.stringify({ Texts: hostile }).replaceAll("<", "\\u003c"),
		html: out,
		plain: `JSON.parse(document.getElementById("goweb-data").textContent).Texts.forEach((text, i) => { for (const tag of ["p", "input", "img", "option"]) { const e = document.createElement(tag); e.id = "text" + i + tag; e.textContent = text; for (const name of ["title", "class", "alt", "placeholder", "data-text"]) e.setAttribute(name, text); if (tag == "input") e.value = text; out.append(e); } });`,
		check: async (t) => {
			await sleep(200);
			const shown = await t.run(`JSON.parse(document.getElementById("goweb-data").textContent).Texts.filter((text, i) => document.getElementById("text" + i + "p")?.textContent === text).length`);
			return `${shown} are shown, ${(await t.run("window.ran")) ? "and one runs" : "none runs"}`;
		},
	},
	{
		area: "What happens to a page", name: "a mistake in its code: the visitor is told", page: "Mistake", want: "told",
		html: button("send", "Send") + out,
		plain: `send.onclick = () => { [].five.six = 1; }; onerror = () => { document.getElementById("goweb-stopped").hidden = false; };`,
		check: async (t) => { await t.click("send"); return (await t.run("!document.getElementById('goweb-stopped').hidden")) ? "told" : "not told"; },
	},
	{
		area: "What happens to a page", name: "a mistake in its code: a program that collects errors is told", page: "Mistake", want: "told",
		html: button("send", "Send") + out,
		plain: `send.onclick = () => { [].five.six = 1; };`,
		check: async (t) => {
			await t.run(`window.heard = [], addEventListener("error", (e) => heard.push(e.message)), addEventListener("unhandledrejection", (e) => heard.push(e.reason))`);
			await t.click("send"); await sleep(50); return (await t.run("heard.length")) ? "told" : "not told";
		},
	},
	{
		area: "What happens to a page", name: "a click during a long calculation", page: "Busy", want: "at once",
		html: button("busy", "Calculate") + button("other", "Other") + out,
		plain: `document.getElementById("busy").onclick = () => { const code = "let n = 0; for (let i = 0; i < 9e8; i++) n ^= i; postMessage(n)"; new Worker(URL.createObjectURL(new Blob([code]))).onmessage = () => {}; }; other.onclick = () => { out.textContent = "opened"; };`,
		check: async (t) => {
			await t.click("other"); const once = await t.text("out"); await t.run("out.textContent = ''"); if (once != "opened") return "the button doesn't work";
			const ms = await t.run(`new Promise((yes) => { const start = performance.now(); new MutationObserver(() => yes(performance.now() - start)).observe(out, { childList: true }); document.getElementById("busy").click(); setTimeout(() => other.click(), 10); })`);
			return ms < 300 ? "at once" : "only after the calculation";
		},
	},
	{
		area: "What happens to a page", name: "used for a long time: 100,000 clicks", page: "Counter", want: "100000, and no memory is lost",
		html: button("count", "Count") + out,
		plain: `let n = 0; count.onclick = () => { out.textContent = ++n; };`,
		check: async (t) => {
			const clicks = (n) => t.run(`(() => { for (let i = 0; i < ${n}; i++) count.click(); })()`);
			await clicks(50000); const before = await t.memory(); await clicks(50000); const grown = (await t.memory()) - before;
			return (await t.text("out")) + (grown < 100000 ? ", and no memory is lost" : `, and ${Math.round(grown / 50000)} bytes for each click`);
		},
	},
	{
		area: "What happens to a page", name: "a button that only some visitors get", page: "Admin", want: "1",
		html: button("count", "Count") + out,
		plain: `let n = 0; count.onclick = () => { out.textContent = ++n; }; document.getElementById("remove")?.addEventListener("click", () => { out.textContent = "removed"; });`,
		check: counted,
	},
	{
		area: "What happens to a page", name: "another script puts a button there anew, as HTMX and Turbo do", page: "Counter", want: "2",
		html: `<div id="part">${button("count", "Count")}</div>` + out,
		plain: `let n = 0; document.addEventListener("click", (e) => { if (e.target.id == "count") out.textContent = ++n; });`,
		check: async (t) => { await t.click("count"); await t.run("part.innerHTML = part.innerHTML"); await t.click("count"); const said = await t.text("out"); return said == "2" ? said : "the new button does nothing, without a message"; },
	},
	{
		area: "What happens to a page", name: "two parts with code of their own", page: ["First", "Second"], want: "one, two", data: [`{"Text":"one"}`, `{"Text":"two"}`],
		html: `<p id="first"></p><p id="second"></p>`,
		plain: `first.textContent = "one"; second.textContent = "two";`,
		check: async (t) => { const said = [await t.text("first"), await t.text("second")].filter(Boolean).join(", "); return said || `both stay empty, ${(await told(t)) ? "and the page says so" : "without a message"}`; },
	},
	{
		area: "What happens to a page", name: "another script brings a button that wasn't there", page: "Admin", want: "removed",
		html: button("count", "Count") + `<div id="part"></div>` + out,
		plain: `document.addEventListener("click", (e) => { if (e.target.id == "remove") out.textContent = "removed"; });`,
		check: async (t) => { await t.run(`part.innerHTML = '<button type="button" id="remove">Remove</button>'`); await t.click("remove"); return pressed(t); },
	},
	{
		area: "What happens to a page", name: "Turbo opens the page again without loading it", page: "Counter", want: "1",
		html: button("count", "Count") + out,
		plain: `var n = 0; count.onclick = () => { out.textContent = ++n; };`,
		check: async (t) => {
			await t.click("count");
			await turbo(t, `new DOMParser().parseFromString(await (await fetch("")).text(), "text/html").body`);
			return counted(t);
		},
	},
	{
		area: "What happens to a page", name: "Turbo shows its copy of the page after Back", page: "Counter", want: "1",
		html: button("count", "Count") + out,
		plain: `var n = 0; count.onclick = () => { out.textContent = ++n; };`,
		check: async (t) => {
			await t.click("count");
			await t.run(`window.copy = document.body.cloneNode(true), history.pushState(0, "", "?other"), addEventListener("popstate", () => put(copy)), 0`);
			await turbo(t, `new DOMParser().parseFromString('<p id="out"></p>', "text/html").body`);
			await away(t, "history.back()");
			await t.until("location.search != '?other' && document.readyState == 'complete' && !!document.getElementById('count')");
			await sleep(500);
			return counted(t);
		},
	},
	{
		area: "What happens to a page", name: "prepared by the browser before somebody opens it", page: "Seen", want: "it says so when somebody opens it",
		html: out,
		plain: `const seen = () => fetch("/left", { method: "POST", body: '"seen"' }); document.prerendering ? document.addEventListener("prerenderingchange", seen, { once: true }) : seen();`,
		check: async (t, { browser, site, left, address }) => {
			if (!browser.open) throw new NotHere("this test can't let it prepare a page");
			await sleep(200);
			left.length = 0;
			// Another page asks the browser to prepare this one, says "opening" after two seconds, and opens it.
			await browser.open(`${site}prepare/?${address}`);
			for (let i = 0; i < 60 && !(left.includes("opening") && left.includes('"seen"')); i++) await sleep(100);
			const seen = left.indexOf('"seen"');
			return seen < 0 ? "it never says that somebody sees it" : seen < left.indexOf("opening") ? "it tells the server that somebody sees it, and nobody does" : "it says so when somebody opens it";
		},
	},
	{
		area: "What happens to a page", name: "it asks the server again and again, but not in a hidden tab", page: "Asks", want: "it asks, stops and asks",
		html: out,
		plain: `setInterval(() => { if (!document.hidden) fetch("/left", { method: "POST", body: '"asked"' }); }, 100);`,
		check: async (t, { browser, left }) => {
			const asks = async () => { await sleep(300); left.length = 0; await sleep(1000); return left.length > 0; };
			await t.run(`document.addEventListener("visibilitychange", () => { window.hidden ||= document.hidden; })`);
			const said = [await asks()];
			const other = await browser.tab(); said.push(await asks()); await other.close();
			await t.front(); said.push(await asks());
			if (!(await t.run("window.hidden"))) throw new NotHere("this browser goes on showing the tab");
			return "it " + ["asks", "stops", "asks"].map((right, i) => (said[i] == (right == "asks") ? right : said[i] ? "goes on" : "stands still")).join(", ").replace(/, (?=[^,]*$)/, " and ");
		},
	},
	{
		area: "What happens to a page", name: "the connection goes away and comes back", page: "Offline", want: "offline, online",
		html: out,
		plain: `for (const what of ["offline", "online"]) addEventListener(what, () => { out.textContent = what; });`,
		check: async (t) => { const said = []; for (const what of ["offline", "online"]) { await t.run(`dispatchEvent(new Event("${what}"))`); said.push(await t.text("out")); } return said.join(", "); },
	},
];
