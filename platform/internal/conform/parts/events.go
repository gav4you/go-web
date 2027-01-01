package parts

import (
	"strconv"

	"github.com/gav4you/go-web/platform/web"
)

// The pages in this file hear of what people do with a mouse, a finger, keys that
// are pressed together, the clipboard and the window.

func numbers(list ...int) string {
	text := ""
	for i, n := range list {
		if i > 0 {
			text += ","
		}
		text += strconv.Itoa(n)
	}
	return text
}

// Pulled follows a mouse that pulls something, also out of the element.
var Pulled = page{Open: quiet, Actions: []action{
	{Name: "down", On: "pointerdown", ID: "area", Do: pulled},
	{Name: "move", On: "pointermove", ID: "area", Do: pulled},
	{Name: "up", On: "pointerup", ID: "area", Do: pulled},
}}

func pulled(s *State, b *web.Browser, e web.Event) {
	if e.Name == "move" && e.Buttons == 0 {
		return
	}
	say(s, b, e.Name, e.Target, numbers(e.X, e.Y, e.Width, e.Height), strconv.Itoa(e.Buttons))
}

// Touched hears of fingers in browsers that only send the older events for them.
var Touched = page{Open: quiet, Actions: []action{
	{Name: "touch", On: "touchstart", ID: "area", Do: touched},
	{Name: "lift", On: "touchend", ID: "area", Prevent: true, Do: touched},
}}

func touched(s *State, b *web.Browser, e web.Event) { say(s, b, e.Name, e.Target, numbers(e.X, e.Y)) }

// Held says in which element of the page somebody clicks, and with which keys.
var Held = page{Open: quiet, Actions: []action{
	{Name: "click", On: "click", Do: held},
	{Name: "twice", On: "dblclick", ID: "area", Do: held},
	{Name: "menu", On: "contextmenu", ID: "area", Prevent: true, Do: held},
	{Name: "focus", On: "focusin", ID: "field", Do: without},
}}

// without hears of an event that has nothing to do with a mouse or keys.
func without(s *State, b *web.Browser, e web.Event) {
	say(s, b, e.Name, strconv.Itoa(e.Buttons), strconv.FormatBool(e.Ctrl == e.Alt && e.Alt == e.Shift))
}

func held(s *State, b *web.Browser, e web.Event) {
	with := ""
	if e.Ctrl {
		with += "Ctrl "
	}
	if e.Shift {
		with += "Shift "
	}
	if e.Alt {
		with += "Alt "
	}
	say(s, b, e.Name, e.Target, with+strconv.Itoa(e.Buttons))
}

// Within says which field in a list was changed, and where a key was pressed.
var Within = page{Open: quiet, Actions: []action{
	{Name: "typed", On: "input", ID: "region", Do: within},
	{Name: "key", On: "keyup", Do: within},
}}

func within(s *State, b *web.Browser, e web.Event) { say(s, b, e.Name, e.Target, e.Value) }

// Link answers a click on a link itself.
var Link = page{Open: quiet, Actions: []action{
	{Name: "more", On: "click", ID: "more", Prevent: true, Do: within},
	{Name: "jump", On: "click", ID: "jump", Prevent: true, Do: within},
	{Name: "drawn", On: "click", ID: "drawn", Prevent: true, Do: within},
}}

// Together waits for keys that are pressed together.
var Together = page{Open: quiet, Actions: []action{
	{Name: "all", On: "keydown", Keys: "Ctrl+s Ctrl+Shift+z Ctrl+z Alt+ArrowUp Alt+x Ctrl+Alt+k Shift+Enter Ctrl+Enter Ctrl++ Ctrl+1 F2 ?", Do: within},
	{Name: "field", On: "keydown", ID: "lines", Keys: "Ctrl+b Ctrl+a", Do: within},
}}

// Wheel zooms with a wheel in place of scrolling.
var Wheel = page{Open: quiet, Actions: []action{{Name: "turn", On: "wheel", ID: "area", Prevent: true, Do: wheel}}}

func wheel(s *State, b *web.Browser, e web.Event) { say(s, b, e.Name, strconv.Itoa(e.Num)) }

// Dropped puts cards, texts and files somewhere else.
var Dropped = page{Open: quiet, Actions: []action{
	{Name: "drop", On: "drop", ID: "done", Do: dropped},
	{Name: "start", On: "dragstart", ID: "cards", Do: within},
}}

func dropped(s *State, b *web.Browser, e web.Event) {
	say(s, b, e.Name, e.Target, e.Value, numbers(e.X, e.Y))
	for _, f := range e.Files {
		say(s, b, f.Field, f.Name, strconv.Itoa(f.Size))
	}
}

// Pasted hears of what somebody puts in with the clipboard.
var Pasted = page{Open: quiet, Actions: []action{{Name: "paste", On: "paste", Do: pasted}}}

func pasted(s *State, b *web.Browser, e web.Event) {
	say(s, b, e.Name, e.Target, strconv.Quote(e.Value), strconv.Itoa(len(e.Files)))
}

// Opened hears of sections, dialogs and popovers that open and close.
var Opened = page{Open: quiet, Actions: []action{
	{Name: "section", On: "toggle", ID: "details", Do: event},
	{Name: "dialog", On: "close", ID: "dialog", Do: event},
	{Name: "popover", On: "toggle", ID: "popover", Do: event},
}}

// Rich reads a text that somebody writes into the page itself.
var Rich = page{Open: quiet, Actions: []action{
	{Name: "typed", On: "input", ID: "rich", Do: inPlace},
	{Name: "left", On: "focusout", ID: "rich", Do: inPlace},
}}

func inPlace(s *State, b *web.Browser, e web.Event) {
	say(s, b, e.Name, e.Target, strconv.Quote(e.Value))
}

// Scrolled says how far something is scrolled.
var Scrolled = page{Open: quiet, Actions: []action{
	{Name: "box", On: "scroll", ID: "pane", Do: scrolled},
	{Name: "page", On: "scroll", Do: scrolled},
}}

func scrolled(s *State, b *web.Browser, e web.Event) {
	where := "between"
	switch {
	case e.Y == 0:
		where = "at the start"
	case e.Y == e.Height && e.Height > 0:
		where = "at the end"
	}
	if e.X > 0 {
		where += " " + strconv.Itoa(e.X)
	}
	if text := e.Name + " " + where; len(s.Log) == 0 || s.Log[len(s.Log)-1] != text {
		say(s, b, text)
	}
}

// Sized hears of the new size of an element, and Resized of that of the window.
var (
	Sized   = page{Open: quiet, Actions: []action{{Name: "area", On: "resize", ID: "area", Do: sized}}}
	Resized = page{Open: quiet, Actions: []action{{Name: "window", On: "resize", Do: sized}}}
)

func sized(s *State, b *web.Browser, e web.Event) {
	say(s, b, e.Name, numbers(e.X, e.Y, e.Width, e.Height))
	if e.Name == "area" && e.Width == 220 {
		b.SetAttr("area", "class", "small") // which changes the size once more
	}
}

// Matched asks for conditions of a style sheet.
var Matched = page{Open: matched, Actions: []action{
	{Name: "wide", Do: event},
	{Name: "other", Do: event},
	{Name: "press", On: "click", ID: "button", Do: unmatched},
}}

func matched(s *State, b *web.Browser, start web.Start) {
	b.Match("wide", "(min-width: 1px)")
	b.Match("other", "(max-width: 1px)")
	b.Match("other", "print")
}

func unmatched(s *State, b *web.Browser, e web.Event) { b.Cancel("other") }

// Measured asks where elements are.
var Measured = page{Open: measured, Actions: []action{{Name: "place", Do: placed}}}

func measured(s *State, b *web.Browser, start web.Start) {
	b.Measure("place", "area")
	b.Show("area", false)
	b.Measure("place", "area")
	b.Measure("place", "missing")
}

func placed(s *State, b *web.Browser, e web.Event) {
	shown := "hidden"
	if e.OK {
		shown = "shown"
	}
	say(s, b, e.ID, shown, numbers(e.Width, e.Height))
	b.SetAttr("out", "title", numbers(e.X, e.Y)+" "+strconv.Itoa(len(s.Log)))
	if len(s.Log) == 1 {
		b.SetAttr("out", "class", numbers(e.X, e.Y))
	}
}

// Placed shows something where somebody presses the right button of the mouse.
var Placed = page{Open: quiet, Actions: []action{{Name: "menu", On: "contextmenu", ID: "title", Do: pointed, Prevent: true}}}

func pointed(s *State, b *web.Browser, e web.Event) {
	say(s, b, e.Name, numbers(e.X, e.Y))
	b.SetAttr("none", "style", "position: absolute; left: "+strconv.Itoa(e.X)+"px; top: "+strconv.Itoa(e.Y)+"px")
	b.SetAttr("label", "style", "fill: red")
	b.SetAttr("button", "style", "color: red")
	b.RemoveAttr("button", "style")
}

// Asking wants the browser to ask before a text is lost.
var Asking = page{Open: quiet, Actions: []action{
	{Name: "typed", On: "input", ID: "field", Do: asking},
	{Name: "press", On: "click", ID: "button", Do: asking},
}}

func asking(s *State, b *web.Browser, e web.Event) { b.AskBeforeLeaving(e.Name == "typed") }
