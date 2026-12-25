package pages

import (
	"encoding/json"
	"strconv"
	"strings"

	"PLATFORM/web"
	"example.test/build/pages/clip"
)

// The pages for the second round of scenarios.

// value shows the value of a field.
func value(s *State, b *web.Browser, e web.Event) { b.SetText("out", e.Value) }

// id shows where something happened.
func id(s *State, b *web.Browser, e web.Event) { b.SetText("out", e.ID) }

func form(s *State, b *web.Browser, e web.Event) {
	var values []string
	for _, name := range []string{"action", "method", "submit", "elements", "reset", "length", "name", "target", "parentNode", "requestSubmit", "hidden"} {
		values = append(values, e.Form().Get(name))
	}
	b.SetText("out", strings.Join(values, ""))
}
func order(s *State, b *web.Browser, e web.Event) { b.SetText("out", e.ID+" "+e.Form().Get("id")) }

var Names = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "send", On: "submit", Form: "form", Do: form}}}
var Order = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "send", On: "submit", Form: "order", Do: order}}}
var Component = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "input", On: "input", ID: "field", Do: value}}}
var Numbered = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "remove", On: "click", ID: "remove", Do: id}}}
var More = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "more", On: "click", ID: "more", Do: opened}}}
var Details = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "toggle", On: "toggle", ID: "details", Do: say}}}
var Control = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "save", On: "keydown", Keys: "s", Do: saved}}}

// same switches the button off until both fields say the same, so that the browser can send the form.
func same(s *State, b *web.Browser, e web.Event) {
	right := e.Form().Get("one") == e.Form().Get("two")
	b.Enable("send", right)
	b.SetText("out", "")
	if !right {
		b.SetText("out", "not the same")
	}
}

var Same = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "input", On: "input", Form: "form", Do: same}}}

func copies(s *State, b *web.Browser, e web.Event) { clip.Copy(b, "abc") }

var Copy = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "copy", On: "click", ID: "copy", Do: say}}}
var Clip = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "copy", On: "click", ID: "copy", Do: copies}}}

func message(s *State, b *web.Browser, e web.Event) {
	if e.Value != "Enter" {
		return
	}
	s.N++
	id := "new" + strconv.Itoa(s.N)
	b.Add("list", "li", id)
	b.SetText(id, "new")
	b.Focus(id)
	b.Focus("field")
}

var Chat = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "message", On: "keydown", ID: "field", Do: message}}}

func ask(s *State, b *web.Browser, e web.Event)     { b.Fetch("part", "/row", 5000) }
func part(s *State, b *web.Browser, e web.Event)    { b.SetText("list", e.Body) }
func buy(s *State, b *web.Browser, e web.Event)     { b.Post("saved", "/order", "{}", 5000) }
func photo(s *State, b *web.Browser, e web.Event)   { b.PostForm("saved", "/upload", e.Form(), 5000) }
func visitor(s *State, b *web.Browser, e web.Event) { b.Fetch("saved", "/cookie", 5000) }

type Words struct{ Text string }

// text reads the page's data when that is only a text.
func text(data string) string {
	var x Words
	if err := json.Unmarshal([]byte(data), &x); err != nil {
		return err.Error()
	}
	return x.Text
}
func elsewhere(s *State, b *web.Browser, start web.Start) { b.Fetch("saved", text(start.Data), 5000) }

var Part = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "ask", On: "click", ID: "ask", Do: ask}, {Name: "part", Do: part}}}
var Buy = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "send", On: "click", ID: "send", Do: buy}, {Name: "saved", Do: reply}}}
var Photo = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "send", On: "submit", Form: "form", Do: photo}, {Name: "saved", Do: reply}}}
var Visitor = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "send", On: "click", ID: "send", Do: visitor}, {Name: "saved", Do: reply}}}
var Elsewhere = web.Page[State]{Open: elsewhere, Actions: []web.Action[State]{{Name: "saved", Do: reply}}}
var Live = web.Page[State]{Open: nothing}

// noon shows the time as page code knows it.
func noon(s *State, b *web.Browser, start web.Start) {
	ms := 12 * 60 * 60 * 1000
	b.SetText("out", strconv.Itoa(ms/3600000)+":"+strconv.Itoa(ms/600000%6)+strconv.Itoa(ms/60000%10))
}

var Noon = web.Page[State]{Open: noon}

// table makes an address that holds a file.
func table(s *State, b *web.Browser, start web.Start) {
	csv := "Milk;2,50\nTea;#1, 100%\n"
	for _, c := range []string{"%", "\n", "#", " "} {
		csv = strings.ReplaceAll(csv, c, map[string]string{"%": "%25", "\n": "%0A", "#": "%23", " ": "%20"}[c])
	}
	b.SetAttr("save", "href", "data:text/csv;charset=utf-8,"+csv)
}

var Table = web.Page[State]{Open: table}

var Admin = web.Page[State]{Open: nothing, Actions: []web.Action[State]{
	{Name: "count", On: "click", ID: "count", Do: count},
	{Name: "remove", On: "click", ID: "remove", Optional: true, Do: removed},
}}

func first(s *State, b *web.Browser, start web.Start)  { b.SetText("first", text(start.Data)) }
func second(s *State, b *web.Browser, start web.Start) { b.SetText("second", text(start.Data)) }

var First = web.Page[State]{Open: first}
var Second = web.Page[State]{Open: second}

func seen(s *State, b *web.Browser, start web.Start) { b.Post("saved", "/left", "\"seen\"", 5000) }

var Seen = web.Page[State]{Open: seen, Actions: []web.Action[State]{{Name: "saved", Do: reply}}}

func offline(s *State, b *web.Browser, e web.Event) { b.SetText("out", "offline") }
func online(s *State, b *web.Browser, e web.Event)  { b.SetText("out", "online") }

var Offline = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "offline", On: "offline", Do: offline}, {Name: "online", On: "online", Do: online}}}

func asks(s *State, b *web.Browser, start web.Start) { b.After("again", 100) }
func again(s *State, b *web.Browser, e web.Event) {
	if !s.On {
		b.Post("saved", "/left", "\"asked\"", 5000)
	}
	b.After("again", 100)
}
func hides(s *State, b *web.Browser, e web.Event) { s.On = e.Value == "hidden" }

var Asks = web.Page[State]{Open: asks, Actions: []web.Action[State]{
	{Name: "again", Do: again},
	{Name: "hides", On: "visibilitychange", Do: hides},
	{Name: "saved", Do: reply},
}}
