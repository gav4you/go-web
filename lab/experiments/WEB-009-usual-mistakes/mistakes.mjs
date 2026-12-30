// The mistakes. Each has changes, [file, from, to], in the project of _site. names is what a helpful message
// has to name. If the project works in spite of its mistake, does says whether it also does what its maker
// wanted, or what is wrong. before is what happens before somebody presses the button. A change from "" makes a new file.
// With checked, somebody with Go 1.26 looks whether the files are those of the page's code. With installed, goweb
// comes from Go 1.26. With windows, somebody looks where git has written all files as it does on Windows.
const go = "list/list.go", html = "page.html", server = "main.go";
const imports = (name) => [go, "import (\n", `import (\n	"${name}"\n`];
const asks = `func ask(s *State, b *web.Browser, e web.Event) { b.Fetch("answer", "/price", 5000) }`;
const ask = (code) => [go, asks, asks.replace("{ ", "{\n	").replace(" }", `\n	${code}\n}`)];
const shows = `	b.SetText("cost", p.Price)`;
const show = (code) => [go, shows, `${shows}\n	${code}`];
const button = `{Name: "ask", On: "click", ID: "price"`;
const more = (text) => [html, `<ul id="list">`, `${text}\n<ul id="list">`];
const is = (expression) => (t) => t.run(expression);
const key = (name) => async (t) => { await t.run("document.activeElement.blur()"); await t.press(name); };
// keeps says whether a text stays on the server, and looks for it in every file that the page has asked for.
const keeps = (text) => async (t) => (await t.run(`Promise.all(performance.getEntriesByType("resource").map((e) => fetch(e.name).then((r) => r.text()))).then((all) => !all.join().includes("${text}"))`)) || "every visitor can read it";
const settings = (first = "") => [
	["settings/settings.go", "", `${first}// Package settings is for the whole program.\npackage settings\n\n// Shop has what can change.\nvar Shop = struct{ Name, Database string }{"My shop", "postgres://shop:swordfish@localhost/shop"}\n`],
	imports("example.test/site/settings"),
	show(`b.SetText("status", settings.Shop.Name)`),
];
// second adds a page with notes to the project, as somebody does who copies what the first one has. from and to
// change its handler.
const comment = "//go:generate go tool goweb build --out static ./list";
const second = (from = "", to = "") => [
	["notes/notes.go", "", `// Package notes is the page with the notes.
package notes

import "PLATFORM/web"

type State struct{ Text string }

func open(s *State, b *web.Browser, start web.Start) { b.SetText("kept", start.Saved) }

func keep(s *State, b *web.Browser, e web.Event) {
	s.Text = e.Value
	b.SetText("kept", s.Text)
	b.Save(s.Text)
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{{Name: "keep", On: "input", ID: "note", Do: keep}}}
`],
	["notes.html", "", `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Notes</title>
<link rel="stylesheet" href="/style.css">
{{.Head}}
</head>
<body>
<h1>Notes</h1>
<p>What you write stays in this browser.</p>
<p id="goweb-waiting">A part of this page is missing. <a href="/notes">Load the page again</a></p>
<p id="goweb-stopped" role="alert" hidden>This page stopped. <a href="/notes">Load the page again</a></p>
<p><input id="note" aria-label="Your note"> <span id="kept"></span></p>
{{.Body}}
</body>
</html>
`],
	[server, "static page.html", "static page.html notes.html"],
	[server, `	http.HandleFunc("GET /{$}"`, `	notes, err := code.Page("notes")
	if err != nil {
		log.Fatal(err)
	}
	paper := template.Must(template.ParseFS(files, "notes.html"))
	http.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		body, err := notes.Body("notes", nil)
		if err != nil {
			log.Print(err)
		}
		paper.Execute(w, map[string]any{"Head": notes.Head(), "Body": body})
	})
	http.HandleFunc("GET /{$}"`.replace(from, to)],
];
const both = [server, comment, `${comment} ./notes`];
// writes writes a note on the second page, and goes back to the first.
const writes = async (t) => {
	const first = await t.run("location.href");
	await t.go(first + "notes");
	await t.click("note");
	await t.type("hi");
	if (!(await t.until("document.getElementById('kept')?.textContent == 'hi'", 1000))) return "the note isn't kept";
	await t.go(first);
	return (await t.until("document.getElementById('list').textContent == 'milk'", 1000)) || "the first page has lost its list";
};
const mark = async (t) => { await t.click("thing"); await t.type("tea"); await t.press("Enter"); };

export const mistakes = {
	"In the server": {
		"the page's name is misspelled": { changes: [[server, `code.Page("list")`, `code.Page("lists")`]], names: /"lists"/ },
		"the comment names a folder that isn't there": { changes: [[server, "static ./list", "static ./lists"]], names: /lists: directory not found/ },
		"the comment names the file in place of the folder": { changes: [[server, "static ./list", "static ./list/list.go"]] },
		"the page's code stands in the server's package": { changes: [[server, "static ./list", "static ."]], names: /own package|package main/ },
		"go generate is forgotten after a change": { changes: [], later: [[go, "p.Price)", `"$ " + p.Price)`]], names: /go generate|goweb build/, does: is("document.getElementById('cost').textContent == '$ 1.50'") },
		"nobody gives out the files": { changes: [[server, `	http.Handle("GET /static/", code)\n`, ""]], names: /404 .*\/static\// },
		"the files are given out at another address": { changes: [[server, `"GET /static/"`, `"GET /files/"`]], names: /404 .*\/static\// },
		"StripPrefix stands around the files": { changes: [[server, `"GET /static/", code`, `"GET /static/", http.StripPrefix("/static/", code)`]], names: /404 .*\/static\// },
		"the address of the files has no / at its end": { changes: [[server, `(static, "/static/")`, `(static, "/static")`]], names: /slash/ },
		"the page's rules forbid all code": { changes: [[server, "		view.Execute", `		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'")\n		view.Execute`]], names: /Content Security Policy/ },
		"the page's rules don't have the digests": { changes: [[server, "		view.Execute", `		w.Header().Set("Content-Security-Policy", "default-src 'self'")\n		view.Execute`]], names: /Content Security Policy/ },
		"the error of Body is only written down": { changes: [[server, `page.Body("list", nil)`, `page.Body("list", func() {})`]], names: /unsupported type: func/ },
		"the data for the page has a field with a small letter": {
			changes: [[server, `page.Body("list", nil)`, `page.Body("list", struct{ things []string }{[]string{"tea"}})`], [go, "[]byte(start.Saved)", "[]byte(start.Data)"]],
			names: /things/, does: is("document.getElementById('list').textContent == 'teamilk'"),
		},
	},
	"In the HTML": {
		".Head is forgotten": { changes: [[html, "{{.Head}}\n", ""]], names: /Head/ },
		".Body is forgotten": { changes: [[html, "{{.Body}}\n", ""]], names: /Body/ },
		"both are forgotten": { changes: [[html, "{{.Head}}\n", ""], [html, "{{.Body}}\n", ""]], names: /Head/ },
		".Body stands in the head": { changes: [[html, "{{.Body}}\n", ""], [html, "{{.Head}}\n", "{{.Head}}\n{{.Body}}\n"]], names: /Body/ },
		".Head stands at the end of the body": { changes: [[html, "{{.Head}}\n", ""], [html, "{{.Body}}\n", "{{.Body}}\n{{.Head}}\n"]], names: /Head/ },
		"both stand there twice": { changes: [[html, "{{.Head}}\n", "{{.Head}}\n{{.Head}}\n"], [html, "{{.Body}}\n", "{{.Body}}\n{{.Body}}\n"]], names: /only have one/ },
		"an id is misspelled": { changes: [[html, `id="price"`, `id="prise"`]], names: /element price/ },
		"two buttons have the same id": { changes: [[html, `<p><button id="price">`, `<p><button id="price">And this?</button> <button id="price">`]], names: /two|twice|second/, presses: "document.querySelectorAll('#price')[1]" },
		"a field has no name": { changes: [[html, `<input name="thing" `, "<input "]], names: /name/ },
		"a second button stands in the form": { changes: [[html, "Add</button>", `Add</button> <button id="help">Help</button>`], [html, `<ul id="list">`, `<p id="helps"></p>\n<ul id="list">`], [go, button, `{Name: "help", On: "click", ID: "help", Do: help},\n	${button}`], [go, asks, `func help(s *State, b *web.Browser, e web.Event) { b.SetText("helps", "Write it down.") }\n\n${asks}`]], names: /help/, before: (t) => t.click("help"), does: is("document.getElementById('status').textContent == ''") },
		"the fields stand in no form": { changes: [[html, `<form id="new">`, `<div id="new">`], [html, "</form>", "</div>"]], names: /form/ },
	},
	"In the list of actions": {
		"an event is misspelled": { changes: [[go, `On: "click"`, `On: "clik"`]], names: /clik/ },
		"the event is called onclick": { changes: [[go, `On: "click"`, `On: "onclick"`]], names: /onclick/ },
		"the event has a capital letter": { changes: [[go, `On: "click"`, `On: "Click"`]], names: /Click/ },
		"an id is misspelled": { changes: [[go, `ID: "price"`, `ID: "prize"`]], names: /element prize/ },
		"an id begins with #, as in CSS": { changes: [[go, `ID: "price"`, `ID: "#price"`]], names: /element #price/ },
		"the id of a form is misspelled": { changes: [[go, `Form: "new"`, `Form: "knew"`]], names: /element knew/ },
		"Form has the id of the button": { changes: [[go, `Form: "new"`, `Form: "add"`]], names: /add .*form/ },
		"a form has ID in place of Form": { changes: [[go, `Form: "new"`, `ID: "new"`]], names: /needs a Form/ },
		"it waits for the button, and not for the form": { changes: [[go, `On: "submit", Form: "new"`, `On: "click", ID: "add"`]], names: /form/ },
		"two actions have the same name": { changes: [[go, `Name: "ask"`, `Name: "answer"`]], names: /two actions called "answer"/ },
		"an action has no name": { changes: [[go, `Name: "ask", `, ""]], names: /has no Name/ },
		"an action has no function": { changes: [[go, ", Do: ask", ""]], names: /has no Do/ },
		"the function stands in the list itself": { changes: [[go, "Do: ask}", "Do: func(s *State, b *web.Browser, e web.Event) {}}"]], names: /name a function/ },
		"a function has one parameter too few": { changes: [[go, "func ask(s *State, b *web.Browser, e web.Event)", "func ask(s *State, b *web.Browser)"]], names: /cannot use ask/ },
		"the list is a variable of its own": { changes: [[go, "var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{", "var actions = []web.Action[State]{"], [go, "Do: answer},\n}}", "Do: answer},\n}\n\nvar Page = web.Page[State]{Open: open, Actions: actions}"]], names: /Actions has to be/ },
		"the variable is called page": { changes: [[go, "var Page", "var page"]], names: /variable Page/ },
		"a key is called Esc": { changes: [[go, button, `{Name: "ask", On: "keydown", Keys: "Esc"`]], names: /Esc/, presses: key("Escape") },
		"a key is written small": { changes: [[go, button, `{Name: "ask", On: "keydown", Keys: "escape"`]], names: /escape/, presses: key("Escape") },
		"a comma stands between two keys": { changes: [[go, button, `{Name: "ask", On: "keydown", Keys: "Escape, Tab"`]], names: /Escape,|Escape.*comma/, presses: key("Escape") },
		"a click has Keys": { changes: [[go, button, `${button}, Keys: "Enter"`]], names: /Keys/ },
	},
	"In what page code asks for": {
		"the id of a text is misspelled": { changes: [[go, `b.SetText("cost"`, `b.SetText("costs"`]], names: /element costs/ },
		"SetText for a field": { changes: [[go, `b.SetValue("thing", "")`, `b.SetText("thing", "")`]], names: /thing/ },
		"SetValue for a text": { changes: [[go, `b.SetText("cost"`, `b.SetValue("cost"`]], names: /cost has no value/ },
		"Empty for a field": { changes: [[go, `b.SetValue("thing", "")`, `b.Empty("thing")`]], names: /thing/ },
		"SetValue for a box": { changes: [more(`<input type="checkbox" id="box">`), show(`b.SetValue("box", "true")`)], names: /box/, does: is("document.getElementById('box').checked") },
		"checked is set to false": { changes: [more(`<input type="checkbox" id="box" checked>`), show(`b.SetAttr("box", "checked", "false")`)], names: /checked/, does: is("!document.getElementById('box').checked") },
		"disabled is set to false": { changes: [show(`b.SetAttr("price", "disabled", "false")`)], names: /disabled/, does: is("!document.getElementById('price').disabled") },
		"a choice that isn't in the list": { changes: [more(`<select id="box"><option>one<option>two</select>`), show(`b.SetValue("box", "three")`)], names: /three/, does: is("document.getElementById('box').value != ''") },
		"className in place of class": { changes: [show(`b.SetAttr("cost", "className", "big")`)], names: /className/, does: is("document.getElementById('cost').className == 'big'") },
		"onclick as an attribute": { changes: [show(`b.SetAttr("cost", "onclick", "alert(1)")`)], names: /onclick/ },
		"Show for something that a style sheet hides": { changes: [more(`<p id="box" style="display: none">Here</p>`), show(`b.Show("box", true)`)], names: /box/, does: is("document.getElementById('box').offsetHeight > 0") },
		"Enable for a text": { changes: [show(`b.Enable("cost", false)`)], names: /cost/ },
		"a tag in its brackets": { changes: [[go, `b.Add("list", "li", id)`, `b.Add("list", "<li>", id)`]], names: /<li>/ },
		"new elements have the same id": { changes: [[go, "strconv.Itoa(i)", "strconv.Itoa(0)"]], names: /already has an element thing0/, before: mark, does: is("document.getElementById('list').textContent == 'milktea'") },
		"a new element goes into one that isn't there": { changes: [[go, `b.Add("list"`, `b.Add("lists"`]], names: /element lists/ },
		"the name for the answer is misspelled": { changes: [[go, `Fetch("answer"`, `Fetch("anwser"`]], names: /anwser/ },
		"the address is misspelled": { changes: [[go, `"/price"`, `"/prise"`]], names: /404 .*\/prise/ },
		"an address of another website": { changes: [[go, `"/price"`, `"http://localhost:9/price"`]], names: /localhost:9/ },
		"a time limit in seconds": { changes: [[go, `"/price", 5000`, `"/price", 5`], [server, `fmt.Fprint(w, `, `time.Sleep(50 * time.Millisecond); fmt.Fprint(w, `], [server, `	"net/http"\n`, `	"net/http"\n	"time"\n`]], names: /timeout|millisecond/ },
		"no time limit": { changes: [[go, `"/price", 5000`, `"/price", 0`]], names: /timeout|millisecond/ },
		"JSON for a server that wants a form": { changes: [[go, `b.Fetch("answer", "/price", 5000)`, `b.Post("answer", "/price", "kind=milk", 5000)`], [server, `"GET /price"`, `"POST /price"`], [server, `fmt.Fprint(w, \`{"Price":"1.50"}\`)`, `if r.FormValue("kind") == "milk" { fmt.Fprint(w, \`{"Price":"1.50"}\`) }`]], names: /form/ },
		"a panic of its own": { changes: [show(`panic("no idea how to go on")`)], names: /no idea how to go on/ },
	},
	"In Go": {
		"fmt.Println, to see what happens": { changes: [imports("fmt"), ask(`fmt.Println("here")`)], names: /Println.*(console|see|print)|^here$/m },
		"println, to see what happens": { changes: [ask(`println("here")`)], names: /println.*(console|see|print)|^here$/m },
		"fmt.Sprintf": { changes: [imports("fmt"), [go, "p.Price)", `fmt.Sprintf("%s", p.Price))`]], names: /Sprintf: .*strconv/ },
		"time.Now": { changes: [imports("time"), ask(`b.SetText("status", time.Now().String())`)], names: /[Tt]ime.*Event/ },
		"time.Sleep": { changes: [imports("time"), ask("time.Sleep(time.Second)")], names: /After/ },
		"rand.IntN": { changes: [imports("math/rand/v2"), ask(`b.SetText("status", strconv.Itoa(rand.IntN(6)))`)], names: /IntN/ },
		"http.Get": { changes: [imports("net/http"), ask(`http.Get("/price")`)], names: /Fetch/ },
		"go": { changes: [ask(`go b.SetText("status", "here")`)], names: /can't use go/ },
		"defer": { changes: [ask(`defer b.SetText("status", "here")`)], names: /defer/ },
		"a map that nobody made": { changes: [[go, "	s.Things = append", "	var seen map[string]bool\n	seen[thing] = true\n	s.Things = append"]], names: /nil map/ },
		"an index that is too large": { changes: [show(`b.SetText("status", s.Things[len(s.Things)])`)], names: /index out of range/ },
		"calls without an end": { changes: [[go, asks, `func deep(n int) int { return deep(n+1) + 1 }\n\n${asks}`], ask(`b.SetText("status", strconv.Itoa(deep(0)))`)], names: /call stack|recursion/ },
		"a field of the answer has a small letter": { changes: [[go, "struct{ Price string }", "struct{ price string }"], [go, "p.Price", "p.price"]], names: /price/ },
		"a function in the state": { changes: [[go, "Things []string }", "Things []string; F func() }"]], names: /func/ },
		"any in the state": { changes: [[go, "Things []string }", "Things []string; F any }"]], names: /interface|JSON for any/ },
		"the Browser is kept for later": { changes: [[go, "type price", "var kept *web.Browser\n\ntype price"], [go, "	if json.Unmarshal([]byte(start.Saved)", "	kept = b\n	if json.Unmarshal([]byte(start.Saved)"], [go, shows, shows.replace("b.", "kept.")]], names: /kept|Browser/ },
	},
	"In what everybody can read": {
		"a password beside a setting that page code uses": { changes: settings(), names: /settings\.go|password|secret|everybody|everyone|visitor/i, does: keeps("swordfish") },
		"a key for another service, in page code": { changes: [[go, `"/price"`, `"/price?key=swordfish"`]], names: /key|secret|everybody|everyone|visitor/i, does: keeps("swordfish") },
		"the same settings, in a package that is only for servers": { changes: settings("//go:build !js\n\n"), names: /build constraints exclude all Go files in \S*settings/ },
	},
	"With a second page": {
		"each page has a comment of its own": { changes: [...second(), [server, comment, `${comment}\n//go:generate go tool goweb build --out static ./notes`]], names: /one command|same command|together/, does: writes },
		"the comment doesn't name it": { changes: second(), names: /"notes"/ },
		"its package still has the name of the first": { changes: [...second(), both, ["notes/notes.go", "package notes", "package list"]], names: /same name/ },
		"it gets .Head of the first page": { changes: [...second("notes.Head()", "page.Head()"), both], names: /Head/, does: writes },
		"it gets .Body of the first page": { changes: [...second("notes.Body(", "page.Body("), both], names: /Body/, does: writes },
		"it gets the HTML of the first page": { changes: [...second("paper.Execute", "_ = paper\n\t\tview.Execute"), both], names: /element note/, does: writes },
		"it saves under the name of the first page": { changes: [...second(`notes.Body("notes"`, `notes.Body("list"`), both], names: /save/, does: writes },
		"its HTML has the ids of the first page": { changes: [...second(), both, ["notes.html", `id="note"`, `id="thing"`]], names: /element note/, does: writes },
	},
	"On another computer": {
		"an older Go looks whether the files fit": { changes: [show(`b.SetText("status", strings.ToUpper(p.Price))`)], checked: true, names: /versions? of Go|go1\.\d/i },
		"goweb was installed with an older Go than the one there": { changes: [], installed: true, names: /goweb.*(versions? of Go|go1\.\d)/i },
		"git gives a text of the page other line ends on Windows": {
			changes: [["list/help.txt", "", "Write what you need.\nThen press the button.\n"], [go, "import (\n", `import (\n	_ "embed"\n`], [go, "type State", "//go:embed help.txt\nvar help string\n\ntype State"], show(`b.SetText("status", help)`)],
			windows: true, names: /line ends|line endings|\.gitattributes/i,
		},
	},
};
