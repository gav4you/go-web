package parts

import (
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/web"
)

// The pages in this file send what Fetch, Put, Post and PostForm have no room for,
// read files, keep cookies, and lead to other pages.

// Sent sends one request after the other, each when the one before has its reply.
var Sent = page{Open: sent, Actions: []action{{Name: "reply", Do: sentOne}}}

var requests = []web.Request{
	{Action: "reply", Address: "reply.json"},
	{Action: "reply", Address: "reply.json", Method: "DELETE", Timeout: 5000},
	{Action: "reply", Address: "reply.json", Method: "PUT", Header: web.Header{"X-Token": "abc", "Accept": "text/plain"}, Body: `{"a":"ä"}`},
	{Action: "reply", Address: "reply.json", Method: "patch", Header: web.Header{"content-type": "text/csv"}, Body: "a,b"},
	{Action: "reply", Address: "reply.json", Form: web.Form{"name": {"Ann & Bob"}, "many": {"a", "ä\r\n+"}, "none": nil}},
	{Action: "reply", Address: "reply.json", Form: web.Form{}},
	{Action: "reply", Address: "reply.json?page=2#here", Method: "GET", Form: web.Form{"q": {"tea & milk", "ü"}}},
	{Action: "reply", Address: "reply.json", Method: "GET", Form: web.Form{}},
	// No browser sends these.
	{Action: "reply", Address: "reply.json", Header: web.Header{"X-Name": "two\nlines"}},
	{Action: "reply", Address: "reply.json", Header: web.Header{"two words": "x"}},
	{Action: "reply", Address: "reply.json", Method: "GET", Body: `"text"`},
	{Action: "reply", Address: "http://[", Body: `"text"`},
}

func sent(s *State, b *web.Browser, start web.Start) { b.Send(requests[0]) }

func sentOne(s *State, b *web.Browser, e web.Event) {
	answer := e.Body
	if e.Status == 0 {
		answer = "refused" // each browser has its own words
	}
	say(s, b, e.ID, e.Address, strconv.Itoa(e.Status), answer)
	if s.Count++; s.Count < len(requests) {
		b.Send(requests[s.Count])
	}
}

// Replied looks at the headers of a reply, and at where it came from.
var Replied = page{Open: replied, Actions: []action{{Name: "reply", Do: headers}}}

func replied(s *State, b *web.Browser, start web.Start) { b.Fetch("reply", "../Elements", 5000) }

func headers(s *State, b *web.Browser, e web.Event) {
	say(s, b, e.ID, e.Address, e.Header.Get("Content-Type"), e.Header["content-type"], e.Header.Get("X-Missing"))
	switch e.ID {
	case "../Elements":
		b.Fetch("reply", "data:text/plain,elsewhere", 5000)
	case "data:text/plain,elsewhere":
		b.Fetch("reply", "lost.json", 5000)
	}
}

// Upload sends a form with files, and one file as it is.
var Upload = page{Open: quiet, Actions: []action{
	{Name: "send", On: "submit", Form: "form", Do: upload},
	{Name: "raw", On: "change", ID: "chosen", Do: raw},
	{Name: "gone", On: "click", ID: "press", Do: forgotten},
	{Name: "reply", Do: event},
}}

// Only the browser can write this header, so the page's own has to give way.
var wrongType = web.Header{"Content-Type": "multipart/form-data"}

func upload(s *State, b *web.Browser, e web.Event) {
	say(s, b, strconv.Itoa(len(e.Files)), "files")
	b.Send(web.Request{Action: "reply", Address: "reply.json", Form: e.Form(), Files: e.Files, Header: wrongType})
}

func raw(s *State, b *web.Browser, e web.Event) {
	if e.Restored {
		return
	}
	b.Send(web.Request{Action: "reply", Address: "reply.json", Method: "PUT", BodyFile: e.Files[0]})
}

// Carried sends files while it shows how far they are.
var Carried = page{Open: quiet, Actions: []action{
	{Name: "chosen", On: "change", ID: "chosen", Do: carry},
	{Name: "stop", On: "click", ID: "press", Do: stopped},
	{Name: "reply", Do: carried},
}}

func carry(s *State, b *web.Browser, e web.Event) {
	if e.Restored {
		return
	}
	b.Upload(web.Request{Action: "reply", Address: "reply.json", Form: web.Form{"name": {"Ann"}}, Files: e.Files, Header: web.Header{"X-Token": "abc"}})
}

func stopped(s *State, b *web.Browser, e web.Event) { b.Cancel("reply") }

func carried(s *State, b *web.Browser, e web.Event) {
	if e.Part {
		b.SetAttr("out", "title", e.Value)
		return
	}
	say(s, b, e.ID, e.Address, strconv.Itoa(e.Status), e.Header.Get("Content-Type"), e.Body)
}

// forgotten sends files from an earlier visit.
func forgotten(s *State, b *web.Browser, e web.Event) {
	old := web.File{Field: "file", Name: "old.txt", Address: "blob:nothing"}
	b.Send(web.Request{Action: "reply", Address: "reply.json", BodyFile: old})
	b.Send(web.Request{Action: "reply", Address: "reply.json", Files: []web.File{old}})
}

// Chosen says what it knows of the files that somebody chose, reads their text one
// after the other, and links to the first one.
var Chosen = page{Open: quiet, Actions: []action{
	{Name: "chosen", On: "change", ID: "chosen", Do: chosen},
	{Name: "typed", On: "change", Form: "form", Do: inForm},
	{Name: "none", On: "input", ID: "field", Do: inForm},
	{Name: "text", Do: content},
}}

var (
	unread []web.File
	known  = map[string]bool{}
)

func chosen(s *State, b *web.Browser, e web.Event) {
	inForm(s, b, e)
	if len(e.Files) == 0 {
		return
	}
	b.SetAttr("out", "title", e.Files[0].Address)
	b.OpenPage(e.Files[0].Address) // a file could hold a page with anything in it
	unread = append(e.Files, web.File{Address: "blob:nothing"})
	b.ReadText("text", unread[0])
	b.Cancel("text")
	b.ReadText("text", unread[0])
}

func inForm(s *State, b *web.Browser, e web.Event) {
	kind := "a list"
	if e.Files == nil {
		kind = "no list"
	}
	say(s, b, e.Name, kind)
	for _, f := range e.Files {
		again := ""
		if known[f.Address] {
			again = "again"
		}
		known[f.Address] = true
		say(s, b, f.Field, f.Name, f.Type, strconv.Itoa(f.Size), strconv.Itoa(f.Time), again)
	}
}

func content(s *State, b *web.Browser, e web.Event) {
	if e.ID != unread[0].Address {
		say(s, b, "another file")
	}
	if e.OK {
		say(s, b, "text", e.Body)
	} else {
		say(s, b, "failed:", e.Body)
	}
	if unread = unread[1:]; len(unread) > 0 {
		b.ReadText("text", unread[0])
	}
}

// Cookies keeps something for the server.
var Cookies = page{Open: cookies, Actions: []action{{Name: "saved", Do: noCookie}, {Name: "press", On: "click", ID: "button", Do: removeCookies}}}

func cookies(s *State, b *web.Browser, start web.Start) {
	b.SetCookie("theme", "dark", 30)
	b.SetCookie("visit", "", 0)
	b.SetCookie("name", "50% \"ä\"; a,b\\😀", 1)
	b.SetCookie("last", "x", 1)
	b.SetCookie("last", "", -1)
	for _, name := range []string{"a;b", "a b", "", "ä"} {
		b.SetCookie(name, "x", 1)
	}
	b.SetCookie("large", strings.Repeat("a", 5000), 1)
}

func noCookie(s *State, b *web.Browser, e web.Event) {
	if !e.OK {
		say(s, b, e.Body)
	}
}

func removeCookies(s *State, b *web.Browser, e web.Event) {
	for _, name := range []string{"theme", "visit", "name"} {
		b.SetCookie(name, "", -1)
	}
}

// Opens leads to other pages, but not to what could be a trap.
var Opens = page{Open: opens, Actions: []action{
	{Name: "press", On: "click", ID: "button", Do: opensPage},
	{Name: "typed", On: "input", ID: "field", Do: opensWebsite},
}}

func opens(s *State, b *web.Browser, start web.Start) {
	for _, address := range []string{"javascript:document.title='ran'", " JaVaScRiPt:document.title='ran'", "java\nscript:document.title='ran'", "data:text/html,ran", "http://another.test/", "//another.test/", "http://["} {
		b.OpenPage(address)
	}
	for _, address := range []string{"javascript:document.title='ran'", "data:text/html,ran", "http://["} {
		b.OpenWebsite(address)
	}
	say(s, b, "still here")
}

func opensPage(s *State, b *web.Browser, e web.Event) { b.OpenPage("../Elements/?from=here#there") }

func opensWebsite(s *State, b *web.Browser, e web.Event) {
	b.OpenPage(e.Value) // stays, because it's another website
	b.OpenWebsite(e.Value)
}

// Elsewhere asks another website, without cookies and with them.
var Elsewhere = page{Open: quiet, Actions: []action{{Name: "typed", On: "input", ID: "field", Do: elsewhere}, {Name: "reply", Do: fromElsewhere}}}

func elsewhere(s *State, b *web.Browser, e web.Event) {
	if e.Restored {
		return
	}
	s.Fields = e.Value
	b.Send(web.Request{Action: "reply", Address: s.Fields, Header: web.Header{"X-Token": "abc"}})
}

func fromElsewhere(s *State, b *web.Browser, e web.Event) {
	where := "another address"
	if e.Address == s.Fields {
		where = "the whole address"
	}
	say(s, b, where, strconv.Itoa(e.Status), e.Body)
	if s.Count++; s.Count == 1 {
		b.Send(web.Request{Action: "reply", Address: s.Fields, Cookies: true})
	}
}

// Last sends its last word when someone leaves the page, and keeps a cookie.
var Last = page{Open: quiet, Actions: []action{{Name: "leave", On: "pagehide", Do: last}, {Name: "reply", Do: event}}}

func last(s *State, b *web.Browser, e web.Event) {
	b.SetCookie("last", "yes", 1)
	b.Send(web.Request{Action: "reply", Address: "reply.json", Method: "PATCH", Body: `"last"`})
}
