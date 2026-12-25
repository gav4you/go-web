// Well-known test apps, made with Go Web in _pages. Their descriptions say what has to come out:
// 7GUIs (https://7guis.github.io/7guis/tasks/), TodoMVC (https://todomvc.com/app-spec) and the
// patterns of the W3C (https://www.w3.org/WAI/ARIA/apg/patterns/). Two of the 7GUIs are not here: the
// counter is in scenarios.mjs, and so is what the timer and the circle drawer need.
import { sleep } from "./chrome.mjs";

const texts = (t, selector) => t.run(`JSON.stringify([...document.querySelectorAll(${JSON.stringify(selector)})].map((e) => e.textContent))`);
const focused = (t) => t.run("document.activeElement.id");

export const apps = [
	{
		name: "7GUIs, temperature converter", page: "temperature",
		html: `<input id="c"> Celsius = <input id="f"> Fahrenheit`,
		check: async (t, is) => {
			await t.fill("c", "37"); is("37 Celsius", await t.run("f.value"), "98.6");
			await t.fill("c", "abc"); is("a word changes nothing", await t.run("f.value"), "98.6");
			await t.fill("f", "-40"); is("-40 Fahrenheit", await t.run("c.value"), "-40");
		},
	},
	{
		name: "7GUIs, flight booker", page: "flight",
		html: `<select id="kind"><option value="one-way">one-way flight</option><option value="return">return flight</option></select><input id="start"><input id="back"><button id="book">Book</button><p id="message" role="status"></p>`,
		check: async (t, is) => {
			is("one way: the second date is off", await t.run("back.disabled"), true);
			await t.run(`kind.value = "return", kind.dispatchEvent(new Event("change", { bubbles: true }))`);
			await t.fill("back", "03.04.2014"); is("back before the start: no booking", await t.run("book.disabled"), true);
			await t.fill("back", "31.02.2015"); is("31 February is marked", await t.run("back.getAttribute('aria-invalid')"), "true");
			await t.fill("back", "05.04.2014"); await t.click("book");
			is("the message", await t.text("message"), "You have booked a return flight on 04.04.2014 and 05.04.2014.");
		},
	},
	{
		name: "7GUIs, list of names", page: "crud",
		html: `<input id="prefix"><select id="list" size="5"></select><input id="name"><input id="surname"><button id="create">Create</button><button id="update">Update</button><button id="delete">Delete</button>`,
		check: async (t, is) => {
			const list = () => texts(t, "#list option");
			await t.fill("prefix", "M"); is("filter", await list(), `["Mustermann, Max"]`);
			await t.run(`prefix.value = "", prefix.dispatchEvent(new Event("input", { bubbles: true }))`);
			await t.fill("name", "Ada"); await t.fill("surname", "Lovelace"); await t.click("create");
			is("create", JSON.parse(await list()).at(-1), "Lovelace, Ada");
			await t.run(`list.value = "1", list.dispatchEvent(new Event("input", { bubbles: true })), list.dispatchEvent(new Event("change", { bubbles: true }))`);
			await t.click("update"); is("update", JSON.parse(await list())[0], "Lovelace, Ada");
			await t.click("delete"); is("delete", JSON.parse(await list()).length, 3);
			is("nothing chosen: the button is off", await t.run("document.getElementById('delete').disabled"), true);
		},
	},
	{
		name: "7GUIs, spreadsheet with 2,600 cells", page: "cells",
		html: `<style>td button { width: 5em; height: 1.6em }</style><table><tbody id="body"></tbody></table>`,
		check: async (t, is) => {
			const put = async (id, text) => { await t.click(id, { count: 2 }); await t.fill("field", text); await t.press("Enter"); };
			await put("A1", "5"); await put("A2", "7"); await put("B1", "=sum(A1:A2)"); await put("C1", "=add(A1,B1)");
			is("a sum", await t.text("B1"), "12"); is("a sum of a sum", await t.text("C1"), "17");
			await put("A1", "6"); is("a change goes on to other cells", await t.text("C1"), "19");
			await t.click("B1", { count: 2 }); is("the field shows the formula", await t.run("field.value"), "=sum(A1:A2)");
		},
	},
	{
		name: "TodoMVC", page: "todo",
		html: `<input id="new" autofocus><section id="main"><input type="checkbox" id="all"><ul id="list"></ul><span id="count"></span><span id="filters"><button value="">All</button><button value="active">Active</button><button value="completed" id="completed">Completed</button></span><button id="clear">Clear completed</button></section>`,
		check: async (t, is, { address }) => {
			const titles = () => t.run(`JSON.stringify([...list.children].map((o) => (o.querySelector("button") || o).textContent))`);
			const add = async (text) => { await t.fill("new", text); await t.press("Enter"); };
			// Presses an element of a row, by its number.
			const row = async (n, selector, count) => { await t.run(`list.children[${n}].querySelector(${JSON.stringify(selector)}).id ||= "row${n}"`); await t.click(await t.run(`list.children[${n}].querySelector(${JSON.stringify(selector)}).id`), { count }); };
			await add("  buy milk "); await add("write"); await add("   ");
			is("add, without spaces around it and without empty ones", await titles(), `["buy milk","write"]`);
			is("count", await t.text("count"), "2 items left");
			await row(0, "input"); is("one is done", await t.text("count"), "1 item left");
			await t.click("completed"); is("filter", await titles(), `["buy milk"]`);
			await t.go(address); is("everything is there after a reload", await titles(), `["buy milk","write"]`);
			await t.click("completed"); await t.go(address); is("the filter, too, because it is in the address", await titles(), `["buy milk"]`);
			await row(1, "button", 2); is("a double click opens a field", await focused(t), "edit");
			await t.type("s"); await t.press("Enter"); is("Enter keeps the change", await titles(), `["buy milk","writes"]`);
			await row(1, "button", 2); await t.type("s"); await t.press("Escape"); is("Escape doesn't", await titles(), `["buy milk","writes"]`);
			await t.click("all"); is("the box for all", await t.text("count"), "0 items left");
			await row(0, "input"); is("it goes off when one isn't done any more", await t.run("all.checked"), false);
			await t.run(`list.children[0].querySelectorAll("button")[1].focus()`); await t.press("Enter"); is("Enter on the button that removes one", JSON.parse(await titles()).length, 1);
			await t.run("localStorage.clear()");
		},
	},
	{
		name: "7 of the W3C's 30 patterns", page: "widgets",
		html: `<div id="rest">
<div id="tabs" role="tablist"><button id="tab0" role="tab" value="0" aria-selected="true">A</button><button id="tab1" role="tab" value="1" tabindex="-1">B</button><button id="tab2" role="tab" value="2" tabindex="-1">C</button></div>
<div id="panel0" role="tabpanel">pa</div><div id="panel1" role="tabpanel" hidden>pb</div><div id="panel2" role="tabpanel" hidden>pc</div>
<button id="ask">Delete…</button>
<button id="menubutton" value="menu" aria-haspopup="menu">Menu</button>
<div id="menu" role="menu" hidden style="padding:20px;background:#eee"><button role="menuitem" id="m0" value="0">Cut</button><button role="menuitem" id="m1" value="1">Copy</button><button role="menuitem" id="m2" value="2">Paste</button></div><p id="where"></p>
<input id="combo" role="combobox" aria-controls="suggestions"><ul id="suggestions" role="listbox" hidden></ul>
<ul id="listbox" role="listbox" tabindex="0"></ul>
<input type="range" id="low" value="0"><input type="range" id="high" value="100"><output id="range"></output>
</div>
<dialog id="dialog" aria-modal="true">Sure? <button id="yes">Yes</button><button id="no">No</button></dialog>`,
		check: async (t, is) => {
			const press = async (...list) => { for (const key of list) await t.press(key); };
			const visible = (id) => t.run(`document.getElementById("${id}").checkVisibility()`);
			await t.run("tab0.focus()"); await press("ArrowRight"); is("tabs: arrow", (await focused(t)) + " " + (await visible("panel1")), "tab1 true");
			await press("ArrowRight", "ArrowRight"); is("tabs: from the last to the first", await focused(t), "tab0");
			await t.click("ask"); is("dialog: the focus goes into it", await focused(t), "yes");
			await press("Tab"); is("dialog: Tab stays in it", await t.run("!!document.activeElement.closest('dialog')"), true);
			await press("Escape"); is("dialog: Escape closes it, and the focus goes back", (await visible("dialog")) + " " + (await focused(t)), "false ask");
			await t.click("menubutton"); is("menu: opens with the focus in it", await focused(t), "m0");
			await press("ArrowDown", "ArrowDown", "ArrowDown", "ArrowUp"); is("menu: arrows", await focused(t), "m2");
			await press("Escape"); is("menu: Escape", (await visible("menu")) + " " + (await focused(t)), "false menubutton");
			await t.click("menubutton"); await t.click("menu", { x: 3, y: 3 }); is("menu: a click on its edge leaves it open", await visible("menu"), true);
			await t.click("combo"); await t.type("ap"); is("suggestions while somebody types", await texts(t, "#suggestions li"), `["Apple","Apricot"]`);
			await press("ArrowDown", "ArrowDown", "Enter"); is("suggestions: Enter takes one", await t.run("combo.value"), "Apricot");
			await t.run("listbox.focus()"); await press("ArrowDown", "f"); is("list: a letter goes to the first word with it", await t.run("listbox.getAttribute('aria-activedescendant')"), "opt5");
			const slide = (id, value) => t.run(`${id}.value = ${value}, ${id}.dispatchEvent(new Event("input", { bubbles: true }))`);
			await slide("low", 30); await slide("high", 20); is("two handles don't cross", await t.text("range"), "30 to 30");
		},
	},
];
