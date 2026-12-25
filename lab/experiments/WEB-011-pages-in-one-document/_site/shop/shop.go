// Package shop puts things into a basket, and saves it when somebody leaves the page.
package shop

import (
	"encoding/json"
	"strconv"

	"PLATFORM/web"
)

type State struct {
	For string
	basket
}

type basket struct{ Things []string }

type data struct{ For string }

func open(s *State, b *web.Browser, start web.Start) {
	var d data
	if json.Unmarshal([]byte(start.Data), &d) != nil || start.Saved != "" && json.Unmarshal([]byte(start.Saved), &s.basket) != nil {
		b.SetText("count", "This isn't JSON.")
		return
	}
	s.For = d.For
	show(s, b)
}

func show(s *State, b *web.Browser) {
	b.SetText("count", strconv.Itoa(len(s.Things))+" things in the basket of "+s.For)
}

func add(s *State, b *web.Browser, e web.Event) {
	s.Things = append(s.Things, e.Value)
	show(s, b)
}

func leave(s *State, b *web.Browser, e web.Event) {
	if text, err := json.Marshal(s.basket); err == nil {
		b.Save(string(text))
	}
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "apple", On: "click", ID: "apple", Do: add},
	{Name: "pear", On: "click", ID: "pear", Do: add},
	{Name: "leave", On: "pagehide", Do: leave},
}}
