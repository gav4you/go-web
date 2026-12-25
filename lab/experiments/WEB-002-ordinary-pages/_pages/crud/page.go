package crud

import (
	"strconv"
	"strings"

	"PLATFORM/web"
)

type Person struct {
	ID            int
	Name, Surname string
}
type State struct {
	People                []Person
	Next, Selected        int
	Prefix, Name, Surname string
}

func (s *State) draw(b *web.Browser) {
	b.Empty("list")
	found := false
	for _, p := range s.People {
		if !strings.HasPrefix(p.Surname, s.Prefix) {
			continue
		}
		id := "p" + strconv.Itoa(p.ID)
		b.Add("list", "option", id)
		b.SetAttr(id, "value", strconv.Itoa(p.ID))
		b.SetText(id, p.Surname+", "+p.Name)
		if p.ID == s.Selected {
			b.SetAttr(id, "selected", "")
			found = true
		}
	}
	if !found {
		s.Selected = 0
	}
	b.Enable("update", found)
	b.Enable("delete", found)
}
func (s *State) add(name, surname string) {
	s.Next++
	s.People = append(s.People, Person{s.Next, name, surname})
}
func open(s *State, b *web.Browser, start web.Start) {
	s.add("Hans", "Emil")
	s.add("Max", "Mustermann")
	s.add("Roman", "Tisch")
	s.draw(b)
}
func prefix(s *State, b *web.Browser, e web.Event)  { s.Prefix = e.Value; s.draw(b) }
func name(s *State, b *web.Browser, e web.Event)    { s.Name = e.Value }
func surname(s *State, b *web.Browser, e web.Event) { s.Surname = e.Value }
func choose(s *State, b *web.Browser, e web.Event) {
	s.Selected, _ = strconv.Atoi(e.Value)
	b.Enable("update", true)
	b.Enable("delete", true)
}
func create(s *State, b *web.Browser, e web.Event) { s.add(s.Name, s.Surname); s.draw(b) }
func update(s *State, b *web.Browser, e web.Event) {
	for i := range s.People {
		if s.People[i].ID == s.Selected {
			s.People[i].Name, s.People[i].Surname = s.Name, s.Surname
		}
	}
	s.draw(b)
}
func remove(s *State, b *web.Browser, e web.Event) {
	for i, p := range s.People {
		if p.ID == s.Selected {
			s.People = append(s.People[:i], s.People[i+1:]...)
			break
		}
	}
	s.draw(b)
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "prefix", On: "input", ID: "prefix", Do: prefix},
	{Name: "name", On: "input", ID: "name", Do: name},
	{Name: "surname", On: "input", ID: "surname", Do: surname},
	{Name: "choose", On: "change", ID: "list", Do: choose},
	{Name: "create", On: "click", ID: "create", Do: create},
	{Name: "update", On: "click", ID: "update", Do: update},
	{Name: "delete", On: "click", ID: "delete", Do: remove},
}}
