package todo

import (
	"encoding/json"
	"strconv"
	"strings"

	"PLATFORM/web"
)

type Todo struct {
	ID    int
	Title string
	Done  bool
}
type saved struct{ Todos []Todo }

type State struct {
	Todos   []Todo
	Next    int
	New     string
	Filter  string
	Editing int
	Text    string
}

func (s *State) save(b *web.Browser) {
	data, _ := json.Marshal(saved{s.Todos})
	b.Save(string(data))
}

func (s *State) draw(b *web.Browser) {
	b.Empty("list")
	left := 0
	for _, t := range s.Todos {
		if !t.Done {
			left++
		}
		if s.Filter == "active" && t.Done || s.Filter == "completed" && !t.Done {
			continue
		}
		id := strconv.Itoa(t.ID)
		b.Add("list", "li", "li"+id)
		if t.ID == s.Editing {
			b.Add("li"+id, "input", "edit")
			b.SetValue("edit", s.Text)
			b.Focus("edit")
			continue
		}
		b.Add("li"+id, "input", "box"+id)
		b.SetAttr("box"+id, "type", "checkbox")
		b.SetAttr("box"+id, "value", "toggle "+id)
		if t.Done {
			b.SetAttr("box"+id, "checked", "")
			b.SetAttr("li"+id, "class", "completed")
		}
		b.Add("li"+id, "button", "label"+id)
		b.SetAttr("label"+id, "value", "label "+id)
		b.SetText("label"+id, t.Title)
		b.Add("li"+id, "button", "x"+id)
		b.SetAttr("x"+id, "value", "destroy "+id)
		b.SetText("x"+id, "×")
	}
	b.Show("main", len(s.Todos) > 0)
	word := " items left"
	if left == 1 {
		word = " item left"
	}
	b.SetText("count", strconv.Itoa(left)+word)
	b.Show("clear", left < len(s.Todos))
	// The box "all" keeps what the visitor did last, whatever this sets.
	if left == 0 {
		b.SetAttr("all", "checked", "")
	} else {
		b.RemoveAttr("all", "checked")
	}
}

func open(s *State, b *web.Browser, start web.Start) {
	var old saved
	if start.Saved != "" && json.Unmarshal([]byte(start.Saved), &old) == nil {
		s.Todos = old.Todos
	}
	for _, t := range s.Todos {
		s.Next = max(s.Next, t.ID)
	}
	s.draw(b)
}
func typed(s *State, b *web.Browser, e web.Event) { s.New = e.Value }
func add(s *State, b *web.Browser, e web.Event) {
	title := strings.TrimSpace(s.New)
	if title == "" {
		return
	}
	s.Next++
	s.Todos = append(s.Todos, Todo{ID: s.Next, Title: title})
	s.New = ""
	b.SetValue("new", "")
	s.draw(b)
	s.save(b)
}
func click(s *State, b *web.Browser, e web.Event) {
	parts := strings.Split(e.Value, " ")
	if len(parts) != 2 {
		return
	}
	id, _ := strconv.Atoi(parts[1])
	for i := range s.Todos {
		t := &s.Todos[i]
		if t.ID != id {
			continue
		}
		switch parts[0] {
		case "toggle":
			t.Done = !t.Done
		case "destroy":
			s.Todos = append(s.Todos[:i], s.Todos[i+1:]...)
		case "label":
			// The double-click after it doesn't say where it was.
			s.Text = t.Title
			s.New = "label " + parts[1]
			return
		}
		break
	}
	s.draw(b)
	s.save(b)
}
func edit(s *State, b *web.Browser, e web.Event) {
	if strings.HasPrefix(s.New, "label ") {
		s.Editing, _ = strconv.Atoi(s.New[6:])
		s.New = ""
		s.draw(b)
	}
}
func editing(s *State, b *web.Browser, e web.Event) { s.Text = e.Value }
func finish(s *State, b *web.Browser, e web.Event) {
	if s.Editing == 0 {
		return
	}
	title := strings.TrimSpace(s.Text)
	for i := range s.Todos {
		if s.Todos[i].ID == s.Editing && e.Value != "Escape" {
			if title == "" {
				s.Todos = append(s.Todos[:i], s.Todos[i+1:]...)
			} else {
				s.Todos[i].Title = title
			}
			break
		}
	}
	s.Editing = 0
	s.draw(b)
	s.save(b)
}
func all(s *State, b *web.Browser, e web.Event) {
	for i := range s.Todos {
		s.Todos[i].Done = e.OK
	}
	s.draw(b)
	s.save(b)
}
func clear(s *State, b *web.Browser, e web.Event) {
	var left []Todo
	for _, t := range s.Todos {
		if !t.Done {
			left = append(left, t)
		}
	}
	s.Todos = left
	s.draw(b)
	s.save(b)
}
func filter(s *State, b *web.Browser, e web.Event) { s.Filter = e.Value; s.draw(b) }

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "typed", On: "input", ID: "new", Do: typed},
	{Name: "add", On: "keydown", ID: "new", Keys: "Enter", Do: add},
	{Name: "click", On: "click", ID: "list", Do: click},
	{Name: "edit", On: "dblclick", ID: "list", Do: edit},
	{Name: "editing", On: "input", ID: "list", Do: editing},
	{Name: "finish", On: "keydown", ID: "list", Keys: "Enter Escape", Do: finish},
	{Name: "all", On: "change", ID: "all", Do: all},
	{Name: "clear", On: "click", ID: "clear", Do: clear},
	{Name: "filter", On: "click", ID: "filters", Do: filter},
}}
