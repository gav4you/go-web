package cells

import (
	"strconv"

	"PLATFORM/web"
)

const rows, columns = 100, 26

// A formula is a number, a text, =A1, or =sum(A1:B2), =add(A1,B2), =mul(A1,B2).
type Cell struct {
	Text  string
	Value int
	Used  []string // the cells that this one reads
}

type State struct {
	Cells   map[string]Cell
	Editing string // the cell whose field is open
	Clicked string // the cell that was clicked last
	Text    string
}

func place(row, column int) string { return string(rune('A'+column)) + strconv.Itoa(row) }

func open(s *State, b *web.Browser, start web.Start) {
	s.Cells = map[string]Cell{}
	for r := range rows {
		row := "r" + strconv.Itoa(r)
		b.Add("body", "tr", row)
		b.Add(row, "th", row+"h")
		b.SetText(row+"h", strconv.Itoa(r))
		for c := range columns {
			id := place(r, c)
			b.Add(row, "td", id+"-cell")
			b.Add(id+"-cell", "button", id)
			b.SetAttr(id, "value", id)
		}
	}
}

// value works out a cell. seen stops formulas that use themselves.
func (s *State) value(id string, seen map[string]bool) int {
	if seen[id] {
		return 0
	}
	seen[id] = true
	defer1 := s.formula(s.Cells[id].Text, seen)
	delete(seen, id)
	return defer1
}

func (s *State) formula(t string, seen map[string]bool) int {
	if len(t) == 0 {
		return 0
	}
	if t[0] != '=' {
		n, _ := strconv.Atoi(t)
		return n
	}
	if len(t) > 5 && t[1:5] == "sum(" {
		a, z := cut(t[5:len(t)-1], ':')
		sum := 0
		r1, c1 := where(a)
		r2, c2 := where(z)
		for r := r1; r <= r2; r++ {
			for c := c1; c <= c2; c++ {
				v := s.value(place(r, c), seen)
				sum += v
			}
		}
		return sum
	}
	if len(t) > 5 && t[1:5] == "add(" {
		a, z := cut(t[5:len(t)-1], ',')
		return s.value(a, seen) + s.value(z, seen)
	}
	return s.value(t[1:], seen)
}

func cut(t string, by byte) (string, string) {
	for i := range len(t) {
		if t[i] == by {
			return t[:i], t[i+1:]
		}
	}
	return t, ""
}

func where(id string) (row, column int) {
	if len(id) < 2 {
		return 0, 0
	}
	row, _ = strconv.Atoi(id[1:])
	return row, int(id[0] - 'A')
}

func (s *State) show(b *web.Browser) {
	for id, c := range s.Cells {
		if len(c.Text) > 0 && (c.Text[0] == '=' || c.Text[0] == '-' || c.Text[0] >= '0' && c.Text[0] <= '9') {
			b.SetText(id, strconv.Itoa(s.value(id, map[string]bool{})))
		} else {
			b.SetText(id, c.Text)
		}
	}
}

func click(s *State, b *web.Browser, e web.Event) { s.Clicked = e.Value }

// edit follows a double-click. The event doesn't say on which cell, but the click before it did.
func edit(s *State, b *web.Browser, e web.Event) {
	s.Editing = s.Clicked
	s.Text = s.Cells[s.Editing].Text
	b.Show(s.Editing, false)
	b.Add(s.Editing+"-cell", "input", "field")
	b.SetValue("field", s.Text)
	b.Focus("field")
}
func input(s *State, b *web.Browser, e web.Event) { s.Text = e.Value }
func done(s *State, b *web.Browser, e web.Event) {
	if s.Editing == "" {
		return
	}
	id := s.Editing
	s.Editing = ""
	if e.Value != "Escape" {
		s.Cells[id] = Cell{Text: s.Text}
	}
	// There is no way to remove the field alone, so the cell is made again.
	b.Empty(id + "-cell")
	b.Add(id+"-cell", "button", id)
	b.SetAttr(id, "value", id)
	b.Focus(id)
	s.show(b)
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "click", On: "click", ID: "body", Do: click},
	{Name: "edit", On: "dblclick", ID: "body", Do: edit},
	{Name: "input", On: "input", ID: "body", Do: input},
	{Name: "done", On: "keydown", ID: "body", Keys: "Enter Escape", Do: done},
}}
