// Package send checks an order. It is large enough that Go Web lets it wait until somebody sends one.
package send

import (
	"encoding/json"
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct {
	Count int
	Sent  []Order
}

type Order struct {
	Name  string
	Words []string
	Piece int
}

// Form shows what somebody ordered.
func Form(s *State, b *web.Browser, e web.Event) {
	name := strings.TrimSpace(strings.Join(e.Form()["name"], ""))
	switch {
	case name == "":
		b.SetText("status", "Please write your name.")
		return
	case len(name) > 100:
		b.SetText("status", "Please write a name with at most 100 letters, not "+strconv.Itoa(len(name))+".")
		return
	}
	for _, word := range strings.Fields(name) {
		if strings.Contains(word, "@") {
			b.SetText("status", "Please write your name, and not your address.")
			return
		}
	}
	if name == "Wrong" {
		name = s.Sent[len(s.Sent)+9].Name // a mistake, on purpose
	}
	s.Sent = append(s.Sent, Order{Name: name, Words: strings.Fields(name), Piece: s.Count})
	text, err := json.Marshal(s.Sent[len(s.Sent)-1])
	if err != nil {
		b.SetText("status", err.Error())
		return
	}
	b.SetText("status", "Done: "+string(text))
}
