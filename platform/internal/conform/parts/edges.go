package parts

import (
	"strconv"
	"strings"
	"sync"

	"github.com/gav4you/go-web/platform/web"
)

// The pages in this file are about what people and browsers do at the edges of
// package web, and about mistakes that stop a page.

// Order asks for actions that ask for others. Each waits its turn, and Cancel
// drops one that waits.
var Order = page{Open: order, Actions: []action{
	{Name: "first", Do: first},
	{Name: "second", Do: event},
	{Name: "third", Do: event},
	{Name: "never", Do: event},
}}

func order(s *State, b *web.Browser, start web.Start) {
	b.Fire("first")
	b.Fire("never")
	b.Fire("second")
	b.Cancel("never")
}

func first(s *State, b *web.Browser, e web.Event) {
	event(s, b, e)
	b.Fire("third")
}

// Nested causes an event while it is still busy.
var Nested = page{Open: nested, Actions: []action{{Name: "focused", On: "focus", ID: "field", Do: event}}}

func nested(s *State, b *web.Browser, start web.Start) {
	b.Focus("field")
	say(s, b, "open")
}

// Inner listens for keys around elements that use keys themselves.
var Inner = page{Open: quiet, Actions: []action{{Name: "key", On: "keydown", ID: "region", Keys: "Space Enter ArrowLeft Home a ?", Do: event}}}

// Swapped listens on elements that another script replaces, or adds later, and in
// a form with fields that stand elsewhere.
var Swapped = page{Open: quiet, Actions: []action{
	{Name: "press", On: "click", ID: "button", Do: event},
	{Name: "late", On: "click", ID: "later", Do: event, Optional: true},
	{Name: "typed", On: "input", Form: "form", Do: where},
	{Name: "other", On: "change", Form: "extra", Do: where, Optional: true},
}}

// where says which field of a form it was, without the others.
func where(s *State, b *web.Browser, e web.Event) { say(s, b, e.Name+" "+e.ID) }

// Upper writes what people type back in capital letters.
var Upper = page{Open: quiet, Actions: []action{
	{Name: "typed", On: "input", ID: "field", Do: upper},
	{Name: "left", On: "change", ID: "field", Do: event},
}}

func upper(s *State, b *web.Browser, e web.Event) { b.SetValue("field", strings.ToUpper(e.Value)) }

// Price keeps what people type in the form of a price.
var Price = page{Open: quiet, Actions: []action{{Name: "typed", On: "input", ID: "field", Do: price}}}

func price(s *State, b *web.Browser, e web.Event) {
	digits := ""
	for _, c := range e.Value {
		if '0' <= c && c <= '9' {
			digits += string(c)
		}
	}
	text := ""
	for i := range len(digits) {
		if i > 0 && (len(digits)-i)%3 == 0 {
			text += ","
		}
		text += digits[i : i+1]
	}
	b.SetValue("field", text+" €")
}

// Short keeps the first five letters.
var Short = page{Open: quiet, Actions: []action{{Name: "typed", On: "input", ID: "field", Do: short}}}

func short(s *State, b *web.Browser, e web.Event) {
	b.SetValue("field", e.Value[:min(5, len(e.Value))])
}

// Number writes back what it heard, also while a number isn't complete.
var Number = page{Open: quiet, Actions: []action{
	{Name: "typed", On: "input", ID: "number", Do: number},
	{Name: "clear", On: "click", ID: "button", Do: noNumber},
}}

func number(s *State, b *web.Browser, e web.Event) {
	event(s, b, e)
	b.SetValue("number", e.Value)
}

func noNumber(s *State, b *web.Browser, e web.Event) { b.SetValue("number", "") }

// Early has several actions for one click.
var Early = page{Open: quiet, Actions: []action{
	{Name: "anywhere", On: "click", Do: event},
	{Name: "outer", On: "click", ID: "buttons", Do: event},
	{Name: "inner", On: "click", ID: "button", Do: event},
}}

// Once switches its button off, so that it can only be pressed once.
var Once = page{Open: quiet, Actions: []action{{Name: "press", On: "click", ID: "button", Do: once}}}

func once(s *State, b *web.Browser, e web.Event) {
	event(s, b, e)
	b.Enable("button", false)
}

// Written writes into a field when it opens. That is no news for it, whatever
// was there before.
var Written = page{Open: written, Actions: []action{{Name: "typed", On: "input", ID: "field", Do: event}, {Name: "ticked", On: "input", ID: "box", Do: event}}}

func written(s *State, b *web.Browser, start web.Start) { b.SetValue("field", "new") }

// Fields knows what is in a form, and says which field changed.
var Fields = page{Open: quiet, Actions: []action{
	{Name: "typed", On: "input", Form: "form", Do: typed},
	{Name: "changed", On: "change", Form: "form", Do: changed},
}}

func typed(s *State, b *web.Browser, e web.Event) {
	s.Fields = e.Value
	say(s, b, e.ID)
}

func changed(s *State, b *web.Browser, e web.Event) { s.Fields = e.Value }

// Odd hears of every field that people change, or that a browser fills in again.
var Odd = page{Open: quiet, Actions: []action{{Name: "any", On: "input", Do: event}}}

// Vote sends each choice once, although a browser may make the last one again.
var Vote = page{Open: quiet, Actions: []action{
	{Name: "vote", On: "change", ID: "single", Do: vote},
	{Name: "reply", Do: event},
}}

func vote(s *State, b *web.Browser, e web.Event) {
	event(s, b, e)
	if !e.Restored {
		b.Post("reply", "reply.json", `"`+e.Value+`"`, 5000)
	}
}

// Pressed says which button sent a form.
var Pressed = page{Open: quiet, Actions: []action{{Name: "send", On: "submit", Form: "form", Do: pressed}}}

func pressed(s *State, b *web.Browser, e web.Event) { say(s, b, strings.Join(e.Form()["button"], ",")) }

// Attr sets attributes that people may have changed by using the page.
var Attr = page{Open: quiet, Actions: []action{{Name: "set", On: "click", ID: "button", Do: set}}}

func set(s *State, b *web.Browser, e web.Event) {
	b.SetAttr("field", "value", "set")
	b.RemoveAttr("box", "checked")
	b.SetAttr("one", "checked", "")
	b.SetAttr("s1", "selected", "")
	b.SetAttr("video", "muted", "")
	b.SetAttr("link", "href", " java\tscript:alert(1)")
	b.SetAttr("there", "href", "/javascript:")
}

// Draw adds to a picture, and pictures and a formula to a list.
var Draw = page{Open: draw}

func draw(s *State, b *web.Browser, start web.Start) {
	b.Add("drawing", "circle", "dot")
	b.SetAttr("dot", "r", "5")
	b.Show("dot", false)
	b.Show("dot", true)
	b.Show("label", false)
	b.Add("drawing", "foreignObject", "hole")
	b.Add("hole", "p", "words")
	b.Add("list", "svg", "small")
	b.Add("small", "path", "line")
	b.Add("list", "math", "formula")
	b.Add("formula", "mi", "letter")
	b.Add("list", "li", "")
}

// Heading moves the focus to something that can't have it by itself.
var Heading = page{Open: heading}

func heading(s *State, b *web.Browser, start web.Start) {
	b.Show("button", false)
	b.Focus("button") // can't work, and must not change how Tab gets there later
	b.Show("button", true)
	b.Add("list", "img", "picture")
	b.SetText("list", "") // it has no words already, but a picture
	b.Add("list", "a", "plain")
	b.SetText("plain", "a link without an address")
	b.Focus("plain")
	b.Focus("title")
}

// Video says at which place a video was when something happened.
var Video = page{Open: quiet, Actions: []action{{Name: "paused", On: "pause", ID: "video", Do: place}}}

func place(s *State, b *web.Browser, e web.Event) { say(s, b, e.Name, e.ID, strconv.Itoa(e.Num)) }

// Big sends more at once than browsers go on sending after the page is closed,
// and once more when all of it has arrived.
var Big = page{Open: big, Actions: []action{{Name: "reply", Do: count}}}

func big(s *State, b *web.Browser, start web.Start) {
	for range 3 {
		much(b)
	}
}

func much(b *web.Browser) { b.Put("reply", "reply.json", `"`+strings.Repeat("a", 30000)+`"`, 5000) }

func count(s *State, b *web.Browser, e web.Event) {
	if e.OK {
		s.Count++
	}
	b.SetText("out", strconv.Itoa(s.Count))
	if s.Count == 3 {
		much(b)
	}
}

// Leave sends its last word when someone leaves the page.
var Leave = page{Open: quiet, Actions: []action{{Name: "leave", On: "pagehide", Do: leave}, {Name: "reply", Do: event}}}

func leave(s *State, b *web.Browser, e web.Event) { b.Put("reply", "reply.json", `"last"`, 5000) }

// Full saves something when the browser has no room for it.
var Full = page{Open: quiet, Actions: []action{
	{Name: "save", On: "click", ID: "button", Do: tooMuch},
	{Name: "saved", Do: refused},
}}

func tooMuch(s *State, b *web.Browser, e web.Event) { b.Save(strings.Repeat("a", 1000)) }

func refused(s *State, b *web.Browser, e web.Event) {
	if !e.OK && e.Body != "" {
		say(s, b, "refused")
	}
}

// Wrong makes the mistake that was saved before.
var Wrong = page{Open: wrong, Actions: []action{{Name: "later", Do: event}}}

func wrong(s *State, b *web.Browser, start web.Start) {
	b.After("later", 50)
	say(s, b, "open")
	switch start.Saved {
	case "element":
		b.SetText("nobody", "x")
	case "value":
		b.SetValue("list", "x")
	case "switch":
		b.Enable("list", false)
	case "twice":
		b.Add("list", "li", "old")
	case "script":
		b.Add("list", "script", "code")
	case "handler":
		b.SetAttr("link", "onclick", "alert(1)")
	case "document":
		b.SetAttr("frame", "srcdoc", "text")
	case "name":
		b.SetAttr("out", "not a name", "text")
	case "action":
		b.Do(web.Effect{Op: "after", ID: "nobody"})
	case "measure":
		b.Do(web.Effect{Op: "measure", ID: "nobody", Name: "out"})
	case "match":
		b.Do(web.Effect{Op: "match", ID: "nobody", Name: "print"})
	case "operation":
		b.Do(web.Effect{Op: "nothing"})
	case "code":
		panic("on purpose")
	case "wait": // for its own end
		var itself func()
		itself = sync.OnceFunc(func() { itself() })
		itself()
	}
	b.SetAttr("out", "title", "went on")
}

// Careful makes a mistake while it saves something. That is more than browsers go
// on sending by themselves.
var Careful = page{Open: quiet, Actions: []action{
	{Name: "save", On: "click", ID: "button", Do: careful},
	{Name: "slip", Do: slip},
	{Name: "reply", Do: event},
}}

func careful(s *State, b *web.Browser, e web.Event) {
	b.Put("reply", "reply.json", `"`+strings.Repeat("a", 70000)+`"`, 5000)
	b.Fire("slip")
}

func slip(s *State, b *web.Browser, e web.Event) { panic("on purpose") }

// Halted has a form that the browser can send itself, and makes a mistake.
var Halted = page{Open: quiet, Actions: []action{
	{Name: "slip", On: "click", ID: "button", Do: slip},
	{Name: "key", On: "keydown", ID: "field", Keys: "Space", Do: event},
	{Name: "send", On: "submit", Form: "form", Native: true, Do: pressed},
}}

// Stuck is the same with a form that only page code can send.
var Stuck = page{Open: quiet, Actions: []action{
	{Name: "slip", On: "click", ID: "button", Do: slip},
	{Name: "send", On: "submit", Form: "form", Do: pressed},
}}

// Again stands in a website whose scripts put the next page into the same
// document. All variables start anew then, although the browser runs the file of
// this page only once. A timer is still going when somebody leaves, and then the
// page saves and sends what it has, although it can't show anything any more.
var Again = page{Open: again, Actions: []action{
	{Name: "press", On: "click", ID: "button", Do: press},
	{Name: "send", On: "submit", Form: "ask", Do: press},
	{Name: "typed", On: "input", ID: "text", Do: event},
	{Name: "tick", Do: tick},
	{Name: "sent", Do: tick},
	{Name: "leave", On: "pagehide", Do: keep},
}}

// Other does the same with a file of its own.
var Other = page{Open: again, Actions: []action{
	{Name: "press", On: "click", ID: "button", Do: press},
	{Name: "tick", Do: tick},
	{Name: "sent", Do: tick},
	{Name: "leave", On: "pagehide", Do: keep},
}}

var times int

func again(s *State, b *web.Browser, start web.Start) {
	times++
	say(s, b, "open", start.Data, strconv.Itoa(times), "after", start.Saved)
	s.Fields = start.Data
	b.SetAttr("out", "class", "new")
	b.After("tick", 800)
}

func press(s *State, b *web.Browser, e web.Event) {
	s.Count++
	say(s, b, e.Name, strconv.Itoa(s.Count))
}

func tick(s *State, b *web.Browser, e web.Event) { b.SetAttr("out", "title", "tick") }

func keep(s *State, b *web.Browser, e web.Event) {
	b.SetText("out", "gone")
	b.Save(s.Fields + " " + strconv.Itoa(s.Count))
	b.Post("sent", "log", s.Fields, 5000)
	b.Fire("tick")
}

// Missing waits for clicks on something that isn't in the page.
var Missing = page{Open: quiet, Actions: []action{{Name: "click", On: "click", ID: "nobody", Do: event}}}

// NoForm waits for the fields of a form, and names something else.
var NoForm = page{Open: quiet, Actions: []action{{Name: "send", On: "submit", Form: "button", Do: event}}}
