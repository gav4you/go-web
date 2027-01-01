// Package order is the page of a small shop. Its first button works at once, the code for its form comes
// when somebody sends it, and its last button asks the server for data.
package order

import (
	"encoding/json"
	"strconv"

	"PLATFORM/web"
	"example.test/site/order/send"
)

type price struct{ Price string }

func open(s *send.State, b *web.Browser, start web.Start) {}

func count(s *send.State, b *web.Browser, e web.Event) {
	s.Count++
	b.SetText("number", strconv.Itoa(s.Count))
}

func loading(s *send.State, b *web.Browser, load web.Load) {
	switch {
	case load.Failed:
		b.SetText("status", "Sorry, this can't be sent now: "+load.Reason)
	case load.Slow:
		b.SetText("status", "Sorry, this takes longer than usual.")
	default:
		b.SetText("status", "One moment")
	}
}

func ask(s *send.State, b *web.Browser, e web.Event) {
	b.SetText("status", "One moment")
	b.Fetch("answer", "/price.json", 5000)
}

func answer(s *send.State, b *web.Browser, e web.Event) {
	if !e.OK {
		b.SetText("status", "Sorry, there is no price now: "+strconv.Itoa(e.Status)+" "+e.Body)
		return
	}
	var p price
	if err := json.Unmarshal([]byte(e.Body), &p); err != nil || p.Price == "" {
		b.SetText("status", "Sorry, that wasn't a price.")
		return
	}
	b.SetText("status", "Done: "+p.Price)
}

func wrong(s *send.State, b *web.Browser, e web.Event) {
	b.SetText("status", s.Sent[s.Count+9].Name) // a mistake, on purpose
}

var Page = web.Page[send.State]{Open: open, Loading: loading, Actions: []web.Action[send.State]{
	{Name: "count", On: "click", ID: "count", Do: count},
	{Name: "send", On: "submit", Form: "form", Do: send.Form},
	{Name: "ask", On: "click", ID: "ask", Do: ask},
	{Name: "answer", Do: answer},
	{Name: "wrong", On: "click", ID: "wrong", Do: wrong},
}}
