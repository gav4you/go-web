// Package help has a button whose code comes when somebody presses it.
package help

import (
	"PLATFORM/web"
	"example.test/site/help/answers"
)

func open(s *answers.State, b *web.Browser, start web.Start) { b.SetText("answer", "Ask something") }

func loading(s *answers.State, b *web.Browser, load web.Load) {
	if load.Failed {
		b.SetText("answer", "Sorry, not now: "+load.Reason)
	}
}

func wrong(s *answers.State, b *web.Browser, e web.Event) {
	var list []string
	b.SetText("answer", list[s.Asked]) // a mistake, on purpose
}

var Page = web.Page[answers.State]{Open: open, Loading: loading, Actions: []web.Action[answers.State]{
	{Name: "ask", On: "click", ID: "ask", Do: answers.Give},
	{Name: "wrong", On: "click", ID: "wrong", Do: wrong},
}}
