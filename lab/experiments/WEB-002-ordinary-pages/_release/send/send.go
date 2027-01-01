// Package send checks a form. It is large enough that Go Web lets it wait.
package send

import (
	"encoding/json"
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct {
	Sent  int
	Texts []string
}

type message struct {
	Release, Name string
	Words         []string
	Sent          int
}

// Form shows what somebody sent.
func Form(s *State, b *web.Browser, e web.Event) {
	name := strings.TrimSpace(strings.Join(e.Form()["name"], ""))
	switch {
	case name == "":
		b.SetText("out", "Please write your name.")
		return
	case len(name) > 100:
		b.SetText("out", "Please write a name with at most 100 letters, not "+strconv.Itoa(len(name))+".")
		return
	}
	for _, word := range strings.Fields(name) {
		if strings.Contains(word, "@") {
			b.SetText("out", "Please write your name, and not your address.")
			return
		}
	}
	s.Sent++
	s.Texts = append(s.Texts, name)
	text, err := json.Marshal(message{Release: "RELEASE", Name: name, Words: strings.Fields(name), Sent: s.Sent})
	if err != nil {
		b.SetText("out", err.Error())
		return
	}
	b.SetText("out", "sent "+string(text))
}
