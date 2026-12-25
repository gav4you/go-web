package widgets

import (
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct {
	Tab      int  // the tab that is open
	Menu     bool // the menu is open
	Item     int  // the item of the menu that has the focus
	Active   int  // the marked suggestion, from 1
	Found    []string
	Text     string
	Selected int
	Min, Max int
}

var fruits = []string{"Apple", "Apricot", "Banana", "Cherry", "Date", "Fig", "Grape"}

func open(s *State, b *web.Browser, start web.Start) {
	s.Max = 100
	for i, f := range fruits {
		id := "opt" + strconv.Itoa(i)
		b.Add("listbox", "li", id)
		b.SetAttr(id, "role", "option")
		b.SetText(id, f)
	}
	s.choose(b, 0)
}

// move works out where an arrow key goes in a list of n.
func move(key string, now, n int) int {
	switch key {
	case "ArrowRight", "ArrowDown":
		return (now + 1) % n
	case "ArrowLeft", "ArrowUp":
		return (now + n - 1) % n
	case "Home":
		return 0
	case "End":
		return n - 1
	}
	return now
}

// Tabs
func (s *State) tab(b *web.Browser, n int) {
	old, now := strconv.Itoa(s.Tab), strconv.Itoa(n)
	b.SetAttr("tab"+old, "aria-selected", "false")
	b.SetAttr("tab"+old, "tabindex", "-1")
	b.Show("panel"+old, false)
	b.SetAttr("tab"+now, "aria-selected", "true")
	b.SetAttr("tab"+now, "tabindex", "0")
	b.Show("panel"+now, true)
	s.Tab = n
}
func tabClick(s *State, b *web.Browser, e web.Event) {
	if n, err := strconv.Atoi(e.Value); err == nil {
		s.tab(b, n)
	}
}
func tabKey(s *State, b *web.Browser, e web.Event) {
	s.tab(b, move(e.Value, s.Tab, 3))
	b.Focus("tab" + strconv.Itoa(s.Tab))
}

// Modal dialog: everything else becomes inert, so Tab stays inside.
func dialogOpen(s *State, b *web.Browser, e web.Event) {
	b.SetAttr("rest", "inert", "")
	b.SetAttr("dialog", "open", "")
	b.Focus("yes")
}
func dialogClose(s *State, b *web.Browser, e web.Event) {
	b.RemoveAttr("dialog", "open")
	b.RemoveAttr("rest", "inert")
	b.Focus("ask")
}

// Menu button
func (s *State) menu(b *web.Browser, on bool) {
	s.Menu = on
	b.Show("menu", on)
	b.SetAttr("menubutton", "aria-expanded", map[bool]string{true: "true", false: "false"}[on])
}
func menuButton(s *State, b *web.Browser, e web.Event) {
	s.menu(b, !s.Menu)
	s.Item = 0
	if s.Menu {
		b.Focus("m0")
	}
}
func menuKey(s *State, b *web.Browser, e web.Event) {
	if e.Value == "Escape" {
		s.menu(b, false)
		b.Focus("menubutton")
		return
	}
	s.Item = move(e.Value, s.Item, 3)
	b.Focus("m" + strconv.Itoa(s.Item))
}
func menuFocus(s *State, b *web.Browser, e web.Event) { s.Item, _ = strconv.Atoi(e.Value) }

// A click anywhere closes the menu. The event of the window doesn't say where it was.
func anywhere(s *State, b *web.Browser, e web.Event) {
	b.SetText("where", "ID="+e.ID+" Value="+e.Value)
	if s.Menu && e.Value != "menu" {
		s.menu(b, false)
	}
}

// Combobox with a list of suggestions
func comboInput(s *State, b *web.Browser, e web.Event) { s.Text = e.Value; s.suggest(b) }
func (s *State) suggest(b *web.Browser) {
	s.Found, s.Active = nil, 0
	b.Empty("suggestions")
	b.RemoveAttr("combo", "aria-activedescendant")
	for _, f := range fruits {
		if s.Text != "" && strings.HasPrefix(strings.ToLower(f), strings.ToLower(s.Text)) {
			s.Found = append(s.Found, f)
			id := "s" + strconv.Itoa(len(s.Found))
			b.Add("suggestions", "li", id)
			b.SetAttr(id, "role", "option")
			b.SetText(id, f)
		}
	}
	b.Show("suggestions", len(s.Found) > 0)
}
func comboKey(s *State, b *web.Browser, e web.Event) {
	if e.Value == "Enter" || e.Value == "Escape" {
		if e.Value == "Enter" && s.Active > 0 {
			s.Text = s.Found[s.Active-1]
			b.SetValue("combo", s.Text)
		}
		b.Show("suggestions", false)
		return
	}
	if len(s.Found) == 0 {
		return
	}
	if s.Active > 0 {
		b.RemoveAttr("s"+strconv.Itoa(s.Active), "aria-selected")
	}
	now := s.Active - 1
	if now < 0 && e.Value == "ArrowDown" {
		now = len(s.Found) - 1
	}
	s.Active = move(e.Value, max(now, 0), len(s.Found)) + 1
	id := "s" + strconv.Itoa(s.Active)
	b.SetAttr(id, "aria-selected", "true")
	b.SetAttr("combo", "aria-activedescendant", id)
}

// Listbox with typing of the first letter
func (s *State) choose(b *web.Browser, n int) {
	b.RemoveAttr("opt"+strconv.Itoa(s.Selected), "aria-selected")
	s.Selected = n
	b.SetAttr("opt"+strconv.Itoa(n), "aria-selected", "true")
	b.SetAttr("listbox", "aria-activedescendant", "opt"+strconv.Itoa(n))
}
func listKey(s *State, b *web.Browser, e web.Event) {
	s.choose(b, move(e.Value, s.Selected, len(fruits)))
}
func listLetter(s *State, b *web.Browser, e web.Event) {
	if len(e.Value) != 1 {
		return
	}
	for i := range fruits {
		n := (s.Selected + 1 + i) % len(fruits)
		if strings.HasPrefix(strings.ToLower(fruits[n]), strings.ToLower(e.Value)) {
			s.choose(b, n)
			return
		}
	}
}

// Slider with two handles, made of two fields
func low(s *State, b *web.Browser, e web.Event) {
	n, _ := strconv.Atoi(e.Value)
	s.Min = min(n, s.Max)
	b.SetValue("low", strconv.Itoa(s.Min))
	b.SetText("range", strconv.Itoa(s.Min)+" to "+strconv.Itoa(s.Max))
}
func high(s *State, b *web.Browser, e web.Event) {
	n, _ := strconv.Atoi(e.Value)
	s.Max = max(n, s.Min)
	b.SetValue("high", strconv.Itoa(s.Max))
	b.SetText("range", strconv.Itoa(s.Min)+" to "+strconv.Itoa(s.Max))
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "tabClick", On: "click", ID: "tabs", Do: tabClick},
	{Name: "tabKey", On: "keydown", ID: "tabs", Keys: "ArrowLeft ArrowRight Home End", Do: tabKey},
	{Name: "dialogOpen", On: "click", ID: "ask", Do: dialogOpen},
	{Name: "dialogYes", On: "click", ID: "yes", Do: dialogClose},
	{Name: "dialogNo", On: "click", ID: "no", Do: dialogClose},
	{Name: "dialogKey", On: "keydown", ID: "dialog", Keys: "Escape", Do: dialogClose},
	{Name: "menuButton", On: "click", ID: "menubutton", Do: menuButton},
	{Name: "menuKey", On: "keydown", ID: "menu", Keys: "ArrowDown ArrowUp Home End Escape", Do: menuKey},
	{Name: "menuFocus", On: "focusin", ID: "menu", Do: menuFocus},
	{Name: "anywhere", On: "click", Do: anywhere},
	{Name: "comboInput", On: "input", ID: "combo", Do: comboInput},
	{Name: "comboKey", On: "keydown", ID: "combo", Keys: "ArrowDown ArrowUp Enter Escape", Do: comboKey},
	{Name: "listKey", On: "keydown", ID: "listbox", Keys: "ArrowDown ArrowUp Home End", Do: listKey},
	{Name: "listLetter", On: "keydown", ID: "listbox", Do: listLetter},
	{Name: "low", On: "input", ID: "low", Do: low},
	{Name: "high", On: "input", ID: "high", Do: high},
}}
