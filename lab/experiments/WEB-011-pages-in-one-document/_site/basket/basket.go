// Package basket shows what the shop has put into the basket, and saves what is left when somebody leaves.
package basket

import (
	"encoding/json"
	"strconv"

	"PLATFORM/web"
)

type State struct{ Things []string }

func open(s *State, b *web.Browser, start web.Start) {
	if start.Saved != "" && json.Unmarshal([]byte(start.Saved), s) != nil {
		b.SetText("count", "This isn't JSON.")
		return
	}
	show(s, b)
}

func show(s *State, b *web.Browser) {
	b.Empty("things")
	for i, thing := range s.Things {
		id := "thing" + strconv.Itoa(i)
		b.Add("things", "li", id)
		b.SetText(id, thing)
	}
	b.SetText("count", strconv.Itoa(len(s.Things)))
}

func remove(s *State, b *web.Browser, e web.Event) {
	if n := len(s.Things); n > 0 {
		s.Things = s.Things[:n-1]
	}
	show(s, b)
}

func leave(s *State, b *web.Browser, e web.Event) {
	if text, err := json.Marshal(s); err == nil {
		b.Save(string(text))
	}
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "remove", On: "click", ID: "remove", Do: remove},
	{Name: "leave", On: "pagehide", Do: leave},
}}
