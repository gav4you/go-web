package flight

import (
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct {
	Return      bool
	Start, Back string
}

// date reads dd.mm.yyyy as a number that can be compared, because package time can't be used.
func date(text string) (int, bool) {
	p := strings.Split(text, ".")
	if len(p) != 3 || len(p[0]) != 2 || len(p[1]) != 2 || len(p[2]) != 4 {
		return 0, false
	}
	d, err1 := strconv.Atoi(p[0])
	m, err2 := strconv.Atoi(p[1])
	y, err3 := strconv.Atoi(p[2])
	if err1 != nil || err2 != nil || err3 != nil || m < 1 || m > 12 || d < 1 {
		return 0, false
	}
	days := []int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[m-1]
	if m == 2 && (y%4 == 0 && y%100 != 0 || y%400 == 0) {
		days = 29
	}
	return y*10000 + m*100 + d, d <= days
}

func (s *State) check(b *web.Browser) {
	a, ok1 := date(s.Start)
	z, ok2 := date(s.Back)
	b.SetAttr("start", "aria-invalid", yes(!ok1))
	b.SetAttr("back", "aria-invalid", yes(s.Return && !ok2))
	b.Enable("back", s.Return)
	b.Enable("book", ok1 && (!s.Return || ok2 && z >= a))
}

func open(s *State, b *web.Browser, start web.Start) {
	s.Start, s.Back = "04.04.2014", "04.04.2014"
	b.SetValue("start", s.Start)
	b.SetValue("back", s.Back)
	s.check(b)
}
func kind(s *State, b *web.Browser, e web.Event)  { s.Return = e.Value == "return"; s.check(b) }
func first(s *State, b *web.Browser, e web.Event) { s.Start = e.Value; s.check(b) }
func last(s *State, b *web.Browser, e web.Event)  { s.Back = e.Value; s.check(b) }
func book(s *State, b *web.Browser, e web.Event) {
	text := "You have booked a one-way flight on " + s.Start + "."
	if s.Return {
		text = "You have booked a return flight on " + s.Start + " and " + s.Back + "."
	}
	b.SetText("message", text)
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "kind", On: "change", ID: "kind", Do: kind},
	{Name: "first", On: "input", ID: "start", Do: first},
	{Name: "last", On: "input", ID: "back", Do: last},
	{Name: "book", On: "click", ID: "book", Do: book},
}}

func yes(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
