package parts

import (
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/web"
)

// The pages in this file show HTML from the server and news that it sends by itself,
// change the order of what stands in a list, wait until something can be seen, and copy
// a text.

// Filled asks for what stands in its field, and shows the answer in the list. "add
// rows.html" puts that file at the end.
var Filled = page{Open: quiet, Actions: []action{
	{Name: "ask", On: "change", ID: "field", Do: asks},
	{Name: "set", Do: filled},
	{Name: "add", Do: filled},
	{Name: "first", Do: filled},
	{Name: "press", On: "click", ID: "fresh", Optional: true, Do: event},
	{Name: "row", On: "click", ID: "list", Do: event},
}}

func asks(s *State, b *web.Browser, e web.Event) {
	action, address, _ := strings.Cut(e.Value, " ")
	b.Fetch(action, address, 5000)
}

func filled(s *State, b *web.Browser, e web.Event) {
	kind := "text"
	if e.HTML {
		kind = "HTML"
	}
	say(s, b, e.Name, strconv.Itoa(e.Status), kind)
	switch e.Name {
	case "set":
		b.SetHTML("list", e)
	case "add":
		b.AddHTML("list", e)
	case "first":
		b.AddHTMLFirst("list", e)
	}
}

// Removed takes two things out of the page.
var Removed = page{Open: removed, Actions: []action{{Name: "press", On: "click", ID: "button", Do: removes}}}

func removed(s *State, b *web.Browser, start web.Start) { b.Remove("old") }

func removes(s *State, b *web.Browser, e web.Event) {
	b.Remove("button")
	say(s, b, "removed")
}

// Ordered changes the order of a list, and moves the field in which somebody writes.
var Ordered = page{Open: ordered, Actions: []action{{Name: "typed", On: "input", ID: "field", Do: moveField}}}

func ordered(s *State, b *web.Browser, start web.Start) {
	for _, id := range []string{"a", "b", "c"} {
		b.Add("list", "li", id)
		b.SetText(id, id)
	}
	b.MoveBefore("c", "old")
	b.MoveBefore("a", "")
	b.MoveBefore("b", "b")
	b.Add("list", "ol", "other")
	b.Add("other", "li", "d")
	b.MoveBefore("old", "d")
}

func moveField(s *State, b *web.Browser, e web.Event) {
	b.MoveBefore("field", "title")
	b.MoveBefore("a", "c")
	say(s, b, e.Value)
}

// Seen says when its title comes into view, and when it goes.
var Seen = page{Open: watches, Actions: []action{
	{Name: "seen", Do: sees},
	{Name: "gone", Do: sees},
	{Name: "never", Do: sees},
}}

func watches(s *State, b *web.Browser, start web.Start) {
	b.WhenVisible("seen", "title")
	b.WhenHidden("gone", "title")
	b.WhenVisible("never", "old")
	b.Cancel("never")
}

func sees(s *State, b *web.Browser, e web.Event) {
	say(s, b, e.Name, e.ID)
	if e.Name == "seen" {
		b.WhenHidden("gone", "title")
	} else {
		b.WhenVisible("seen", "title")
	}
}

// Either waits with one action for two elements, and Both waits with one until an element
// can be seen and until it can't.
var (
	Either = page{Open: either, Actions: []action{{Name: "either", Do: event}}}
	Both   = page{Open: both, Actions: []action{{Name: "both", Do: event}}}
)

func either(s *State, b *web.Browser, start web.Start) {
	b.WhenVisible("either", "title")
	b.WhenVisible("either", "old")
}

func both(s *State, b *web.Browser, start web.Start) {
	b.WhenVisible("both", "title")
	b.WhenHidden("both", "title")
}

// Endless gets more rows as long as the end of its list can be seen.
var Endless = page{Open: endless, Actions: []action{
	{Name: "end", Do: nextRows},
	{Name: "rows", Do: gotRows},
}}

func endless(s *State, b *web.Browser, start web.Start) { b.WhenVisible("end", "title") }

func nextRows(s *State, b *web.Browser, e web.Event) {
	s.Count++
	b.Fetch("rows", "rows?page="+strconv.Itoa(s.Count), 30000)
}

func gotRows(s *State, b *web.Browser, e web.Event) {
	say(s, b, strconv.Itoa(s.Count), strconv.Itoa(e.Status))
	if e.OK {
		b.AddHTML("list", e)
		b.WhenVisible("end", "title")
	}
}

// Copied puts a text on the clipboard.
var Copied = page{Open: quiet, Actions: []action{
	{Name: "press", On: "click", ID: "button", Do: copyNow},
	{Name: "copied", Do: copied},
	{Name: "other", On: "change", ID: "field", Do: copyNot},
}}

func copyNow(s *State, b *web.Browser, e web.Event) { b.Copy("copied", "a <b>\n\"ä\" 😀") }

func copyNot(s *State, b *web.Browser, e web.Event) {
	b.Copy("copied", e.Value)
	b.Cancel("copied")
	say(s, b, "cancelled")
}

func copied(s *State, b *web.Browser, e web.Event) {
	if e.OK {
		say(s, b, "copied")
	} else {
		say(s, b, "refused")
	}
}

// Streamed shows a reply while it comes, and Patient only waits for three seconds until there
// is more.
var (
	Streamed = page{Open: streamed, Actions: []action{
		{Name: "part", Do: part},
		{Name: "press", On: "click", ID: "button", Do: stops},
	}}
	Patient = page{Open: patient, Actions: []action{{Name: "part", Do: part}}}
)

func streamed(s *State, b *web.Browser, start web.Start) {
	b.Stream(web.Request{Action: "part", Address: "answer", Body: `"question"`})
}

func patient(s *State, b *web.Browser, start web.Start) {
	b.Stream(web.Request{Action: "part", Address: "answer", Timeout: 3000})
}

func part(s *State, b *web.Browser, e web.Event) {
	what := "end"
	if e.Part {
		what = "part"
	}
	say(s, b, reply(what, e))
	if e.HTML {
		b.SetHTML("list", e)
	}
}

// reply leaves out what the browser says when there is no reply, because each of them
// says something else.
func reply(what string, e web.Event) string {
	if !e.OK {
		what += " failed"
	}
	if e.Status == 0 {
		return what
	}
	return what + " " + strconv.Itoa(e.Status) + " " + e.Body
}

func stops(s *State, b *web.Browser, e web.Event) { b.Cancel("part") }

// News hears what the server sends as long as somebody sees the page, and Always goes on
// when nobody does.
var (
	News = page{Open: listens, Actions: []action{
		{Name: "news", Do: news},
		{Name: "press", On: "click", ID: "button", Do: endsNews},
		{Name: "other", On: "change", ID: "field", Do: otherNews},
	}}
	Always = page{Open: always, Actions: []action{{Name: "news", Do: allNews}}}
)

func listens(s *State, b *web.Browser, start web.Start) {
	b.Listen("news", "news")
	b.Listen("news", "./news") // the same once more
}

func news(s *State, b *web.Browser, e web.Event) {
	say(s, b, reply("("+e.Value+")", e))
	if e.HTML {
		b.AddHTML("list", e)
	}
	if e.Body == "the end" {
		b.Cancel("news")
	}
}

func endsNews(s *State, b *web.Browser, e web.Event) {
	if s.Count++; s.Count == 1 {
		b.Cancel("news")
	} else {
		b.Listen("news", "news")
	}
}

func otherNews(s *State, b *web.Browser, e web.Event) { b.Listen("news", e.Value) }

func always(s *State, b *web.Browser, start web.Start) { b.ListenAlways("news", "news") }

func allNews(s *State, b *web.Browser, e web.Event) {
	say(s, b, reply("("+e.Value+")", e), e.ID, e.Address, e.Header.Get("X-Kind"))
}
