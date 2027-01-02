package parts

import (
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/web"
)

// Usual makes mistakes that no browser speaks of. On the computer of whoever
// makes a page, the console names them. Its values stand in variables, because
// goweb build refuses such constants.
var Usual = page{Open: usual, Actions: []action{
	{Name: "double", On: "click", ID: "double", Do: quietly},
	{Name: "add", On: "click", ID: "add", Do: quietly},
	{Name: "help", On: "click", ID: "help", Do: help},
	{Name: "send", On: "submit", Form: "other", Do: quietly},
	{Name: "typed", On: "input", ID: "heard", Do: quietly},
	{Name: "reply", Do: quietly},
	{Name: "write", On: "input", Form: "later", Do: quietly, Optional: true},
	{Name: "photos", On: "submit", Form: "photos", Do: photos},
	{Name: "picture", On: "change", ID: "picture", Do: quietly},
	{Name: "down", On: "pointerdown", ID: "heard", Do: quietly}, // nothing follows the finger, so it may scroll
}}

func usual(s *State, b *web.Browser, start web.Start) {
	off, seconds, form, shop := "false", 5, "kind=milk", "https://shop.example/"
	b.SetText("thing", "tea")
	b.SetText("bar", "half")
	b.Empty("thing")
	b.SetValue("tick", "true")
	b.SetValue("choice", "three")
	b.SetValue("many", "a lot")
	b.SetAttr("tick", "checked", off)
	b.SetAttr("long", "value", "text")
	b.Show("styled", true)
	b.Show("flexible", false)
	b.Show("dialog", true)
	b.Focus("styled")
	b.Fetch("reply", "reply.json", seconds)
	b.Post("reply", "reply.json", form, 5000)
	b.Send(web.Request{Action: "reply", Address: "reply.json", Timeout: seconds})
	b.Send(web.Request{Action: "reply", Address: "reply.json", Body: form})
	header := "cookie"
	b.Send(web.Request{Action: "reply", Address: "reply.json", Header: web.Header{header: "a=b"}})
	b.OpenPage(shop)
	b.OpenWebsite("mailto:shop.example")
	b.OpenWebsite("https://[")
	b.SetCookie("large", strings.Repeat("a", 5000), 1)
	b.SetText("double", "A")
}

func quietly(s *State, b *web.Browser, e web.Event) {}

// Missed waits for events in places where they never come, or where the browser
// does something, too.
var Missed = page{Open: missed, Actions: []action{
	{Name: "away", On: "click", ID: "away", Do: quietly},
	{Name: "word", On: "click", ID: "word", Do: quietly},
	{Name: "top", On: "click", ID: "top", Do: quietly},
	{Name: "boosted", On: "click", ID: "boosted", Do: quietly, Prevent: true},
	{Name: "both", On: "click", ID: "both", Do: quietly, Prevent: true},
	{Name: "menu", On: "contextmenu", Do: quietly},
	{Name: "press", On: "keydown", ID: "sheet", Do: quietly},
	{Name: "carry", On: "dragstart", ID: "sheet", Do: quietly},
	{Name: "typed", On: "input", ID: "sheet", Do: quietly},
	{Name: "looked", On: "focus", ID: "sheet", Do: quietly},
	{Name: "opened", On: "toggle", ID: "sheet", Do: quietly},
	{Name: "closed", On: "close", ID: "sheet", Do: quietly},
	{Name: "rolled", On: "scroll", ID: "sheet", Do: quietly},
	{Name: "down", On: "pointerdown", ID: "sheet", Do: quietly},
	{Name: "move", On: "pointermove", Do: quietly},
	{Name: "hold", On: "mousedown", ID: "sheet", Do: quietly},
	{Name: "turn", On: "mousemove", Do: quietly},
	{Name: "rows", On: "dragstart", ID: "rows", Do: quietly},
	{Name: "is", Do: quietly},

	// These are right, although they look a little like the mistakes.
	{Name: "fill", On: "click", ID: "fill", Do: fill, Prevent: true},
	{Name: "place", On: "click", ID: "place", Do: quietly},
	{Name: "tab", On: "click", ID: "tab", Do: quietly},
	{Name: "file", On: "click", ID: "file", Do: quietly},
	{Name: "mail", On: "click", ID: "mail", Do: quietly},
	{Name: "own menu", On: "contextmenu", ID: "board", Do: quietly, Prevent: true},
	{Name: "press board", On: "keydown", ID: "board", Do: quietly},
	{Name: "look at board", On: "focus", ID: "board", Do: quietly},
	{Name: "down board", On: "pointerdown", ID: "board", Do: quietly},
	{Name: "roll board", On: "scroll", ID: "board", Do: quietly},
	{Name: "press form", On: "keydown", ID: "within", Do: quietly},
	{Name: "typed form", On: "input", ID: "within", Do: quietly},
	{Name: "carry cards", On: "dragstart", ID: "cards", Do: quietly},
	{Name: "open more", On: "toggle", ID: "more", Do: quietly},
	{Name: "close dialog", On: "close", ID: "dialog", Do: quietly},
	{Name: "choose", On: "click", ID: "choices", Do: quietly},
}}

func missed(s *State, b *web.Browser, start web.Start) {
	for _, condition := range []string{
		"(min-width: 600)", "print, (min-widht: 600px)", "screen and (hover: maybe)",
		"print", "not print", "(max-width: 1px)", "not (min-width: 1px)", "screen and (min-width: 99999px)",
		"only screen and (max-width: 1px)", "(max-width: 1px), print", "(max-width: 1px) and (hover: none)", "all",
	} {
		b.Match("is", condition)
	}
	b.SetText("sheet", "Sheet")
	b.SetAttr("sheet", "style", "color: red; left: "+strconv.Itoa(len(start.Data))+"; top: 5px")
	b.SetAttr("within", "style", "--wide: 5; color: red !important; background: url(data:image/png;base64,AAAA); left: calc(1px + 2em);")
}

// Astray gives its page addresses that lead nobody back to it.
var Astray = page{Open: astray, Actions: []action{
	{Name: "typed", On: "input", ID: "words", Do: strays},
	{Name: "chosen", On: "input", ID: "kind", Do: strays},
	{Name: "now", On: "popstate", Do: strays},
	{Name: "go", On: "click", ID: "menu", Links: true, Do: strays},
	{Name: "also", On: "input", ID: "words", Do: right},
	{Name: "still", On: "popstate", Do: right},
	{Name: "reply", Do: quietly},
}}

func astray(s *State, b *web.Browser, start web.Start) {
	b.ReplaceAddress("?" + web.Form{"q": {"red & blue"}}.Encode())
}

func strays(s *State, b *web.Browser, e web.Event) {
	switch e.Name {
	case "typed":
		b.PushAddress("?q=" + e.Value)
	case "chosen":
		b.PushAddress(e.Value)
		b.Reveal("menu")
	case "now":
		b.PushAddress("?q=<b>")
		b.ScrollTo("gone")
	case "go":
		b.Fetch("reply", "reply.json?q=50%", 5000)
		b.ReplaceAddress(e.Address)
	}
}

// Unheard shows HTML and news from a server that makes the usual mistakes.
var Unheard = page{Open: quiet, Actions: []action{
	{Name: "ask", On: "change", ID: "words", Do: unheard},
	{Name: "set", Do: puts},
	{Name: "more", Do: puts},
	{Name: "whole", Do: quietly},
	{Name: "news", Do: quietly},
	{Name: "end", Do: ends},
}}

func unheard(s *State, b *web.Browser, e web.Event) {
	action, address, _ := strings.Cut(e.Value, " ")
	switch action {
	case "news":
		b.Listen("news", address)
	case "always":
		b.ListenAlways("news", address)
	case "whole":
		b.Stream(web.Request{Action: "whole", Address: address})
	case "end":
		s.Count = len(address)
		b.WhenVisible("end", "words")
	case "stop":
		b.Cancel("news")
	default:
		b.Fetch(action, address, 5000)
	}
}

func puts(s *State, b *web.Browser, e web.Event) {
	if e.Name == "set" {
		b.SetHTML("list", e)
	} else {
		b.AddHTML("list", e)
	}
}

func ends(s *State, b *web.Browser, e web.Event) {
	if s.Count--; s.Count > 0 {
		b.WhenVisible("end", "words")
	}
}

// right gives its page another address in the place of the one it has.
func right(s *State, b *web.Browser, e web.Event) {
	b.ReplaceAddress("?" + e.Name)
}

// fill puts something into a list, and nobody can drag it.
func fill(s *State, b *web.Browser, e web.Event) {
	b.Add("rows", "li", "row")
	b.SetText("row", "Row")
}

// help does what is right, although it looks a little like the mistakes, and then
// three more of them.
func help(s *State, b *web.Browser, e web.Event) {
	b.SetValue("choice", "three")
	b.SetValue("choice", "two")
	b.SetValue("tick", "milk")
	b.SetAttr("many", "value", "7")
	b.SetAttr("many", "title", "no")
	b.Show("flexible", false)
	b.Show("flexible", true)
	b.Add("list", "li", "more")
	b.SetText("more", "more")
	b.Focus("styled")
	b.Focus("help")
	b.Post("reply", "reply.json", "{}", 5000)
	b.Send(web.Request{Action: "reply", Address: "reply.json", Body: "{}", Header: web.Header{"X-Kind": "milk"}})
	b.Send(web.Request{Action: "reply", Address: "reply.json", Body: "kind=milk", Header: web.Header{"content-type": "text/plain"}})
	b.SetCookie("small", "", 1)
	b.SetCookie("small", "", -1)
	soon := 5
	b.PostForm("reply", "reply.json", e.Form(), soon)
	b.Add("list", "li", "later")
	b.Save("tea")
	b.Empty("long")
}

// photos sends a form, but not the files in it.
func photos(s *State, b *web.Browser, e web.Event) {
	b.PostForm("reply", "reply.json", e.Form(), 5000)
}
