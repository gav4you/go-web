// Package pages has a page for each scenario in scenarios.mjs, as well as page code can do it. Where
// package web has nothing for it, the page shows all that it gets.
package pages

import (
	"encoding/json"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"PLATFORM/web"
)

type State struct {
	N    int
	On   bool
	Text string
	List []int
}

func nothing(s *State, b *web.Browser, start web.Start) {}

// say shows all that an event says.
func say(s *State, b *web.Browser, e web.Event) {
	b.SetText("out", e.ID+" "+e.Value+" "+strconv.Itoa(e.Num)+" "+e.Body)
}

func count(s *State, b *web.Browser, e web.Event) {
	s.N++
	b.SetText("out", strconv.Itoa(s.N))
}

// reply shows what a server said.
func reply(s *State, b *web.Browser, e web.Event) {
	b.SetText("out", strconv.Itoa(e.Status)+" "+e.Body)
}

var Place = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "click", On: "click", ID: "area", Do: say}}}
var Menu = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "menu", On: "contextmenu", ID: "area", Do: say}}}

func field(s *State, b *web.Browser, e web.Event) {
	b.SetText("out", e.ID+" "+strings.Join(e.Form()[e.ID], " "))
}
func choices(s *State, b *web.Browser, e web.Event) {
	b.SetText("out", strings.Join(e.Form()["list"], " "))
}
func pressed(s *State, b *web.Browser, e web.Event) {
	form := e.Form()
	b.SetText("out", strings.Join(form["do"], " ")+" "+strings.Join(form["city"], " "))
}

var Which = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "input", On: "input", Form: "form", Do: field}}}
var Choices = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "change", On: "change", Form: "form", Do: choices}}}
var Pressed = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "send", On: "submit", Form: "form", Do: pressed}}}
var File = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "change", On: "change", ID: "file", Do: say}}}
var Rich = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "input", On: "input", ID: "rich", Do: say}}}
var Shortcut = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "search", On: "keydown", Keys: "k", Do: count}}}
var Counter = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "count", On: "click", ID: "count", Do: count}}}

func opened(s *State, b *web.Browser, e web.Event)  { b.SetText("out", "opened") }
func saved(s *State, b *web.Browser, e web.Event)   { b.SetText("out", "saved") }
func removed(s *State, b *web.Browser, e web.Event) { b.SetText("out", "removed") }
func sent(s *State, b *web.Browser, e web.Event)    { b.SetText("out", "sent") }

var Row = web.Page[State]{Open: nothing, Actions: []web.Action[State]{
	{Name: "open", On: "keydown", ID: "row", Keys: "Enter", Do: opened},
	{Name: "remove", On: "click", ID: "remove", Do: removed},
}}
var Edit = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "save", On: "keydown", ID: "list", Keys: "Enter", Do: saved}}}
var Enter = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "send", On: "keydown", ID: "field", Keys: "Enter", Do: sent}}}

func upper(s *State, b *web.Browser, e web.Event) { b.SetValue("code", strings.ToUpper(e.Value)) }

var Capitals = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "upper", On: "input", ID: "code", Do: upper}}}

func box(s *State, b *web.Browser, e web.Event) { s.On = e.OK }
func all(s *State, b *web.Browser, e web.Event) {
	s.On = !s.On
	if s.On {
		b.SetAttr("box", "checked", "")
	} else {
		b.RemoveAttr("box", "checked")
	}
}

var All = web.Page[State]{Open: nothing, Actions: []web.Action[State]{
	{Name: "all", On: "click", ID: "all", Do: all},
	{Name: "box", On: "change", ID: "box", Do: box},
}}

func moved(s *State, b *web.Browser, e web.Event) { b.SetText("out", "moved") }

var Drag = web.Page[State]{Open: nothing, Actions: []web.Action[State]{
	{Name: "over", On: "dragover", ID: "done", Do: say},
	{Name: "drop", On: "drop", ID: "done", Do: moved},
}}
var Unsaved = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "leave", On: "beforeunload", Do: say}}}

func name(s *State, b *web.Browser, e web.Event)     { s.Text = e.Value }
func sendName(s *State, b *web.Browser, e web.Event) { b.SetText("out", "sent "+s.Text) }

var Restored = web.Page[State]{Open: nothing, Actions: []web.Action[State]{
	{Name: "name", On: "input", ID: "field", Do: name},
	{Name: "send", On: "click", ID: "send", Do: sendName},
}}

func circle(s *State, b *web.Browser, start web.Start) {
	b.Add("area", "circle", "c")
	b.SetAttr("c", "cx", "50")
	b.SetAttr("c", "cy", "50")
	b.SetAttr("c", "r", "40")
}

var Circle = web.Page[State]{Open: circle}

func start(s *State, b *web.Browser, start web.Start) { b.SetText("out", start.Data+start.Saved) }

var Address = web.Page[State]{Open: start, Actions: []web.Action[State]{{Name: "hash", On: "hashchange", Do: say}}}

func next(s *State, b *web.Browser, e web.Event) { b.SetText("out", "page 2") }

var Back = web.Page[State]{Open: nothing, Actions: []web.Action[State]{
	{Name: "next", On: "click", ID: "next", Do: next},
	{Name: "back", On: "popstate", Do: say},
}}

func rows(s *State, b *web.Browser) {
	for range 20 {
		s.N++
		id := "row" + strconv.Itoa(s.N)
		b.Add("list", "li", id)
		b.SetAttr(id, "class", "tall")
		b.SetText(id, id)
	}
}
func firstRows(s *State, b *web.Browser, start web.Start) { rows(s, b) }
func moreRows(s *State, b *web.Browser, e web.Event)      { rows(s, b) }

var Scroll = web.Page[State]{Open: firstRows, Actions: []web.Action[State]{{Name: "scroll", On: "scroll", Do: moreRows}}}
var Narrow = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "size", On: "resize", Do: say}}}
var Chart = web.Page[State]{Open: nothing}

func price(s *State, b *web.Browser, e web.Event) {
	x, _ := strconv.ParseFloat(e.Value, 64)
	b.SetText("out", strconv.FormatFloat(3*x, 'f', 2, 64))
}

var Price = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "price", On: "input", ID: "price", Do: price}}}

func today(s *State, b *web.Browser, start web.Start) {
	b.SetText("out", time.UnixMilli(int64(start.Time)).UTC().Format(time.DateOnly))
}

var Today = web.Page[State]{Open: today}

func roll(s *State, b *web.Browser, e web.Event) { b.SetText("out", strconv.Itoa(1+rand.Intn(6))) }

var Dice = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "roll", On: "click", ID: "roll", Do: roll}}}

func begin(s *State, b *web.Browser, e web.Event) {
	s.N = e.Time
	b.After("tick", 100)
}
func tick(s *State, b *web.Browser, e web.Event) {
	tenths := (e.Time - s.N) / 100
	b.SetText("out", strconv.Itoa(tenths/10)+"."+strconv.Itoa(tenths%10))
	b.After("tick", 100)
}

var Stopwatch = web.Page[State]{Open: nothing, Actions: []web.Action[State]{
	{Name: "begin", On: "click", ID: "begin", Do: begin},
	{Name: "tick", Do: tick},
}}

func save(s *State, b *web.Browser, e web.Event) {
	b.Put("saved", "/length", "\""+strings.Repeat("a", 70000)+"\"", 5000)
}
func comment(s *State, b *web.Browser, e web.Event) {
	b.Post("saved", "/comments", "\"hello\"", 5000)
}
func theme(s *State, b *web.Browser, e web.Event) {
	b.Save("dark")
	b.Fetch("saved", "/cookie", 5000)
}
func draft(s *State, b *web.Browser, e web.Event) {
	if !e.Restored {
		b.Put("counted", "/slowly", "\""+e.Value+"\"", 5000)
	}
}
func counted(s *State, b *web.Browser, e web.Event) {
	if e.OK {
		s.N++
	}
	b.SetText("out", strconv.Itoa(s.N))
}
func vote(s *State, b *web.Browser, e web.Event) {
	if !e.Restored {
		b.Post("saved", "/left", "\""+e.Value+"\"", 5000)
	}
}
func leave(s *State, b *web.Browser, e web.Event) {
	b.Put("saved", "/left", "\"bye\"", 5000)
}

var Large = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "send", On: "click", ID: "send", Do: save}, {Name: "saved", Do: reply}}}
var Draft = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "draft", On: "input", ID: "text", Do: draft}, {Name: "counted", Do: counted}}}
var Vote = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "vote", On: "change", ID: "vote", Do: vote}, {Name: "saved", Do: reply}}}
var Comment = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "send", On: "click", ID: "send", Do: comment}, {Name: "saved", Do: reply}}}
var Theme = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "send", On: "click", ID: "send", Do: theme}, {Name: "saved", Do: reply}}}
var Left = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "leave", On: "pagehide", Do: leave}, {Name: "saved", Do: reply}}}

func search(s *State, b *web.Browser, e web.Event) {
	b.Cancel("found")
	b.Fetch("found", "/search?q="+e.Value, 5000)
}

var Search = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "search", On: "input", ID: "field", Do: search}, {Name: "found", Do: reply}}}

type Course struct {
	Title   string
	Lessons []string
}

func read(s *State, b *web.Browser, start web.Start) {
	var c Course
	if err := json.Unmarshal([]byte(start.Data), &c); err != nil {
		b.SetText("out", err.Error())
		return
	}
	b.SetText("out", c.Title+": "+strings.Join(c.Lessons, ", "))
}

var Data = web.Page[State]{Open: read}

type Strangers struct{ Texts []string }

// everywhere puts texts into all the places where page code can put one, except the address of a link.
func everywhere(s *State, b *web.Browser, start web.Start) {
	var d Strangers
	if err := json.Unmarshal([]byte(start.Data), &d); err != nil {
		b.SetText("out", err.Error())
		return
	}
	for i, text := range d.Texts {
		id := "text" + strconv.Itoa(i)
		for _, tag := range []string{"p", "input", "img", "option"} {
			b.Add("out", tag, id+tag)
			b.SetText(id+tag, text)
			for _, name := range []string{"title", "class", "alt", "placeholder", "data-text"} {
				b.SetAttr(id+tag, name, text)
			}
		}
		b.SetValue(id+"input", text)
	}
}

var Hostile = web.Page[State]{Open: everywhere}

func remember(s *State, b *web.Browser, e web.Event) { b.Save("dark") }

var Tabs = web.Page[State]{Open: nothing, Actions: []web.Action[State]{
	{Name: "save", On: "click", ID: "send", Do: remember},
	{Name: "other", On: "storage", Do: say},
}}

func fails(s *State, b *web.Browser, e web.Event) { s.List[5] = 1 }

var Mistake = web.Page[State]{Open: nothing, Actions: []web.Action[State]{{Name: "click", On: "click", ID: "send", Do: fails}}}

// busy takes about a second.
func busy(s *State, b *web.Browser, e web.Event) {
	n := 0
	for i := range 900_000_000 {
		n ^= i
	}
	s.N = n
}

var Busy = web.Page[State]{Open: nothing, Actions: []web.Action[State]{
	{Name: "busy", On: "click", ID: "busy", Do: busy},
	{Name: "other", On: "click", ID: "other", Do: opened},
}}
