// Package parts holds small pages that each use one thing of package web. A
// page only gets the JavaScript for what it uses, and these pages show that
// every part works without the others.
package parts

import (
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/web"
)

// State is what every one of these pages remembers.
type State struct {
	Log    []string
	Fields string
	Count  int
}

type (
	page   = web.Page[State]
	action = web.Action[State]
)

func say(s *State, b *web.Browser, words ...string) {
	s.Log = append(s.Log, strings.Join(words, " "))
	b.SetText("out", strings.Join(s.Log, "|"))
}

func quiet(s *State, b *web.Browser, start web.Start) {}

func event(s *State, b *web.Browser, e web.Event) {
	ok := "no"
	if e.OK {
		ok = "ok"
	}
	if e.Restored {
		ok += " again"
	}
	say(s, b, e.Name, e.ID, e.Value, ok, strconv.Itoa(e.Status), e.Body)
}

// Elements only uses what every page has.
var Elements = page{Open: elements}

func elements(s *State, b *web.Browser, start web.Start) {
	b.SetAttr("out", "title", start.Data)
	b.RemoveAttr("out", "class")
	b.Show("list", false)
	b.Enable("button", false)
	say(s, b, start.Data)
}

var Value = page{Open: value}

func value(s *State, b *web.Browser, start web.Start) { b.SetValue("field", "new") }

var Focus = page{Open: focus}

func focus(s *State, b *web.Browser, start web.Start) { b.Focus("field") }

var Add = page{Open: add}

func add(s *State, b *web.Browser, start web.Start) {
	b.Add("list", "li", "item")
	b.SetText("item", "new")
}

var Empty = page{Open: empty}

func empty(s *State, b *web.Browser, start web.Start) { b.Empty("list") }

var Save = page{Open: save, Actions: []action{{Name: "saved", Do: event}}}

func save(s *State, b *web.Browser, start web.Start) { b.Save("kept") }

// Torn has texts that begin or end in the middle of a letter. Whatever leaves page code
// has whole letters.
var Torn = page{Open: torn, Actions: []action{{Name: "reply", Do: event}}}

func torn(s *State, b *web.Browser, start web.Start) {
	first, second := "é"[:1], "é"[1:]
	b.SetAttr("out", "title", second+first)
	b.Add("list", "li", "item"+first)
	b.SetText("item"+first, first+second+first)
	b.Save(first)
	b.SetCookie("torn", first, 0)
	b.Put("reply", "reply.json#"+second, `"`+first+`"`, 5000)
	say(s, b, "a"+first+first+"b")
}

var Forget = page{Open: forget}

func forget(s *State, b *web.Browser, start web.Start) { b.Forget() }

var Saved = page{Open: saved}

func saved(s *State, b *web.Browser, start web.Start) {
	say(s, b, start.Saved)
	if start.Blocked {
		say(s, b, "blocked")
	}
}

// PassedOn reads what was saved in another function.
var PassedOn = page{Open: passOn}

func passOn(s *State, b *web.Browser, start web.Start) { read(s, b, &start) }

func read(s *State, b *web.Browser, start *web.Start) { say(s, b, start.Saved) }

var Fetch = page{Open: fetch, Actions: []action{{Name: "reply", Do: event}}}

func fetch(s *State, b *web.Browser, start web.Start) { b.Fetch("reply", "reply.json", 5000) }

var Put = page{Open: put, Actions: []action{{Name: "reply", Do: event}}}

func put(s *State, b *web.Browser, start web.Start) { b.Put("reply", "reply.json", `{"a":1}`, 5000) }

var Post = page{Open: post, Actions: []action{{Name: "reply", Do: event}}}

func post(s *State, b *web.Browser, start web.Start) { b.Post("reply", "reply.json", `{"a":1}`, 5000) }

var PostForm = page{Open: postForm, Actions: []action{{Name: "reply", Do: event}}}

func postForm(s *State, b *web.Browser, start web.Start) {
	b.PostForm("reply", "reply.json", web.Form{"name": {"Ann & Bob"}, "many": {"a", "ä\r\n+"}, "none": nil}, 5000)
}

// PostNothing sends a form without any field.
var PostNothing = page{Open: postNothing, Actions: []action{{Name: "reply", Do: event}}}

func postNothing(s *State, b *web.Browser, start web.Start) {
	b.PostForm("reply", "reply.json", nil, 5000)
}

var After = page{Open: after, Actions: []action{{Name: "later", Do: event}}}

func after(s *State, b *web.Browser, start web.Start) { b.After("later", 20) }

var Cancel = page{Open: cancel, Actions: []action{{Name: "never", Do: event}, {Name: "later", Do: event}}}

func cancel(s *State, b *web.Browser, start web.Start) {
	b.After("never", 20)
	b.After("later", 200)
	b.Cancel("never")
}

var Fire = page{Open: fire, Actions: []action{{Name: "next", Do: event}}}

func fire(s *State, b *web.Browser, start web.Start) { b.Fire("next") }

// Asked and Handed don't name the browser where they ask for something.
var Asked = page{Open: asked, Actions: []action{{Name: "reply", Do: event}}}

type asker interface {
	Fetch(action, url string, timeout int)
}

func asked(s *State, b *web.Browser, start web.Start) {
	var a asker = b
	a.Fetch("reply", "reply.json", 5000)
}

var Handed = page{Open: handed, Actions: []action{{Name: "later", Do: event}}}

func handed(s *State, b *web.Browser, start web.Start) {
	wait := b.After
	wait("later", 20)
}

// Unknown asks for something that only shows when it runs, so the page has to
// have everything.
var Unknown = page{Open: unknown, Actions: []action{{Name: "reply", Do: event}}}

func unknown(s *State, b *web.Browser, start web.Start) {
	op := strings.ReplaceAll(start.Data, `"`, "")
	b.Do(web.Effect{Op: op, ID: "reply", Name: "reply.json", Num: 5000})
}

var Click = page{Open: quiet, Actions: []action{
	{Name: "click", On: "click", ID: "buttons", Do: event},
	{Name: "counted", On: "click", ID: "counted", Do: event}, // inside of an element with a value
}}

var Keys = page{Open: quiet, Actions: []action{{Name: "key", On: "keydown", ID: "field", Keys: "Space Enter", Do: event}}}

var AnyKey = page{Open: quiet, Actions: []action{
	{Name: "down", On: "keydown", ID: "field", Do: event},
	{Name: "up", On: "keyup", ID: "field", Do: event},
}}

var Input = page{Open: quiet, Actions: []action{{Name: "input", On: "input", ID: "field", Do: event}}}

var Box = page{Open: quiet, Actions: []action{{Name: "box", On: "change", ID: "box", Do: event}}}

var Storage = page{Open: quiet, Actions: []action{{Name: "other", On: "storage", Do: event}}}

var Hidden = page{Open: quiet, Actions: []action{{Name: "sight", On: "visibilitychange", Do: event}}}

// Form writes down every field of a form.
var Form = page{Open: quiet, Actions: []action{
	{Name: "send", On: "submit", Form: "form", Do: form},
	{Name: "typed", On: "input", Form: "form", Do: form},
	{Name: "changed", On: "change", Form: "form", Do: form},
}}

func form(s *State, b *web.Browser, e web.Event) {
	f := e.Form()
	say(s, b, e.Name, e.ID, strconv.Itoa(len(f)), f.Get("text"), f.Get("long"), strings.Join(f["many"], ","), f.Get("missing"))
	if f.Has("one") {
		say(s, b, "one", f.Get("one"))
	}
	s.Fields = e.Value
}
