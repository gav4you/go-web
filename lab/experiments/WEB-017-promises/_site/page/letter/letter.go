// Package letter is large enough that Go Web lets it wait until somebody needs it.
package letter

import (
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct {
	Said  []string
	Text  string
	Typed int
	Seen  string
	Words map[string]int
}

func say(s *State, b *web.Browser, text string) {
	s.Said = append(s.Said, text)
	b.SetText("out", strings.Join(s.Said, ", "))
}

// Send gets the letter, if the browser doesn't send it itself.
func Send(s *State, b *web.Browser, e web.Event) {
	name := strings.TrimSpace(e.Form().Get("name"))
	switch {
	case name == "":
		say(s, b, "Please write your name.")
		return
	case len(name) > 100:
		say(s, b, "Please write a name with at most 100 letters, not "+strconv.Itoa(len(name))+".")
		return
	case strings.Contains(name, "@"):
		say(s, b, "Please write your name, and not your address.")
		return
	}
	say(s, b, "the page has the letter of "+name+", "+e.Form().Get("how"))
}

// Note gets a form that the browser may not send.
func Note(s *State, b *web.Browser, e web.Event) { say(s, b, "the note "+e.Form().Get("words")) }

// Read counts the words of a text.
func Read(s *State, b *web.Browser, e web.Event) {
	if s.Words == nil {
		s.Words = map[string]int{}
	}
	longest := ""
	for _, word := range strings.Fields(strings.ToLower("We bake bread, and bread, and bread")) {
		word = strings.ReplaceAll(word, ",", "")
		s.Words[word]++
		if len(word) > len(longest) {
			longest = word
		}
	}
	say(s, b, "read "+strconv.Itoa(s.Words[longest]))
}
