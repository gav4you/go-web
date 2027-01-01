package parts

import (
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/device"
	"github.com/gav4you/go-web/platform/web/rich"
	"github.com/gav4you/go-web/platform/web/socket"
)

// The pages in this file have an editor with bold text, dialogs, and what the computer of a
// visitor can do.

// Editor is a text with a look, and buttons for it.
var Editor = page{Open: edits, Actions: []action{
	{Name: "text", Do: edited},
	{Name: "look", On: "click", ID: "looks", Do: looks},
	{Name: "link", On: "submit", Form: "leads", Do: links},
}}

func edits(s *State, b *web.Browser, start web.Start) {
	rich.Edit(b, "text", "editor")
	rich.Set(b, "shown", rich.Clean(`<h2>A &amp; B</h2><p>one <a href="https://example.org/?a=1&amp;b=2">two</a> <script>x</script></p>`))
}

func edited(s *State, b *web.Browser, e web.Event) {
	if e.OK {
		// A browser may tell the same text in other steps, so only the last one counts.
		b.SetText("text", e.Value)
		rich.Set(b, "shown", e.Value)
		b.SetText("plain", rich.Plain(e.Value))
		if rich.Clean(e.Value) != e.Value {
			say(s, b, "not clean:", strconv.Quote(e.Value))
		}
	}
	b.SetText("on", e.Body)
	b.SetAttr("bold", "aria-pressed", strconv.FormatBool(rich.Has(e, rich.Bold)))
}

func looks(s *State, b *web.Browser, e web.Event) {
	if e.Value == "set" {
		rich.Set(b, "editor", "<p>new <em>text</em></p>")
		return
	}
	rich.Format(b, "editor", e.Value)
}

func links(s *State, b *web.Browser, e web.Event) {
	if !rich.Link(b, "editor", e.Form().Get("address")) {
		say(s, b, "no address")
	}
}

// Dialogs opens one in front of the page, and helps with a field.
var Dialogs = page{Open: quiet, Actions: []action{
	{Name: "open", On: "click", ID: "button", Do: helps},
	{Name: "closed", On: "close", ID: "dialog", Do: closed},
	{Name: "shut", On: "click", ID: "shut", Do: helps},
	{Name: "emoji", On: "click", ID: "emoji", Do: helps},
	{Name: "all", On: "click", ID: "all", Do: helps},
	{Name: "check", On: "click", ID: "check", Do: helps},
	{Name: "fine", On: "input", ID: "field", Do: helps},
}}

func helps(s *State, b *web.Browser, e web.Event) {
	switch e.Name {
	case "open":
		b.ShowDialog("dialog")
	case "shut":
		b.CloseDialog("dialog")
	case "emoji":
		b.Insert("field", "😀é")
	case "all":
		b.Select("field")
	case "check":
		b.SetProblem("field", "This name is taken")
	case "fine":
		b.SetProblem("field", "")
	}
}

func closed(s *State, b *web.Browser, e web.Event) { say(s, b, "closed", e.Value) }

// Device uses what the computer can do. The check puts something in the place of what would
// ask a visitor.
var Device = page{Open: hears, Actions: []action{
	{Name: "do", On: "click", ID: "does", Do: does},
	{Name: "here", Do: here},
	{Name: "moves", Do: here},
	{Name: "may", Do: event},
	{Name: "note", Do: event},
	{Name: "shared", Do: event},
	{Name: "pasted", Do: event},
	{Name: "heard", Do: event},
}}

func hears(s *State, b *web.Browser, start web.Start) { device.Hear(b, "heard", "news") }

func here(s *State, b *web.Browser, e web.Event) {
	north, east, meters, ok := device.Place(e)
	say(s, b, e.Name, strconv.FormatFloat(north, 'f', 2, 64), strconv.FormatFloat(east, 'f', 2, 64), strconv.Itoa(meters), strconv.FormatBool(ok), e.Body)
}

func does(s *State, b *web.Browser, e web.Event) {
	switch e.Value {
	case "locate":
		device.Locate(b, "here", 5000)
	case "follow":
		device.Follow(b, "moves")
	case "unfollow":
		b.Cancel("moves")
	case "ask":
		device.AskToNotify(b, "may")
	case "notify":
		device.Notify(b, "note", "Hello", "two\nlines")
	case "share":
		device.Share(b, "shared", "A title", "Some words", "/notes/7")
	case "paste":
		device.Paste(b, "pasted")
	case "print":
		device.Print(b)
	case "full":
		device.FillScreen(b, "area", true)
	case "small":
		device.FillScreen(b, "area", false)
	case "awake":
		device.StayAwake(b, true)
	case "asleep":
		device.StayAwake(b, false)
	case "save":
		device.SaveFile(b, "notes é.csv", "\ufeffa,b\r\né,2\r\n")
	case "tell":
		device.Tell(b, "news", "hello é")
	case "deaf":
		b.Cancel("heard")
	}
}

// Socket talks with a server on one.
var Socket = page{Open: connects, Actions: []action{
	{Name: "talk", Do: talks},
	{Name: "send", On: "change", ID: "field", Do: sends},
}}

func connects(s *State, b *web.Browser, start web.Start) {
	socket.Send(b, "talk", "too early")
	socket.Open(b, "talk", "/talk")
}

func talks(s *State, b *web.Browser, e web.Event) {
	if e.Part {
		say(s, b, "got", strconv.Quote(e.Body))
		return
	}
	say(s, b, e.Value, strconv.FormatBool(e.OK))
}

func sends(s *State, b *web.Browser, e web.Event) {
	if text, ok := strings.CutPrefix(e.Value, "end"); ok {
		b.Cancel("talk")
		socket.Send(b, "talk", text)
		return
	}
	socket.Send(b, "talk", e.Value)
}
