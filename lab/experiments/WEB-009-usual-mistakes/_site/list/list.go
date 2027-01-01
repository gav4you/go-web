// Package list is the page with the shopping list.
package list

import (
	"encoding/json"
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct{ Things []string }

type price struct{ Price string }

func open(s *State, b *web.Browser, start web.Start) {
	if json.Unmarshal([]byte(start.Saved), s) == nil {
		for i := range s.Things {
			show(s, b, i)
		}
	}
}

func show(s *State, b *web.Browser, i int) {
	id := "thing" + strconv.Itoa(i)
	b.Add("list", "li", id)
	b.SetText(id, s.Things[i])
}

func add(s *State, b *web.Browser, e web.Event) {
	thing := strings.TrimSpace(e.Form().Get("thing"))
	if thing == "" {
		b.SetText("status", "Please write what you need.")
		return
	}
	s.Things = append(s.Things, thing)
	show(s, b, len(s.Things)-1)
	b.SetValue("thing", "")
	text, err := json.Marshal(s)
	if err == nil {
		b.Save(string(text))
	}
}

func ask(s *State, b *web.Browser, e web.Event) { b.Fetch("answer", "/price", 5000) }

func answer(s *State, b *web.Browser, e web.Event) {
	var p price
	if !e.OK || json.Unmarshal([]byte(e.Body), &p) != nil {
		b.SetText("status", "Sorry, there is no price now.")
		return
	}
	b.SetText("cost", p.Price)
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "add", On: "submit", Form: "new", Do: add},
	{Name: "ask", On: "click", ID: "price", Do: ask},
	{Name: "answer", Do: answer},
}}
