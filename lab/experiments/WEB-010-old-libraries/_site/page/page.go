// Package page shows what one of the programs gives.
package page

import (
	"encoding/json"

	"example.test/site/programs"

	"PLATFORM/web"
)

type State struct{ Program int }

func open(s *State, b *web.Browser, start web.Start) {
	if err := json.Unmarshal([]byte(start.Data), s); err != nil {
		b.SetText("out", err.Error())
		return
	}
	b.SetText("out", programs.All[s.Program].Run())
}

var Page = web.Page[State]{Open: open}
