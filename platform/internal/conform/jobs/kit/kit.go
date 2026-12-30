// Package kit writes down what the pages of package jobs hear.
package kit

import (
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform/parts"
	"github.com/gav4you/go-web/platform/web"
)

func Say(s *parts.State, b *web.Browser, words ...string) {
	s.Log = append(s.Log, strings.Join(words, " "))
	b.SetText("out", strings.Join(s.Log, "|"))
}

func Event(s *parts.State, b *web.Browser, e web.Event) {
	how := "no"
	if e.OK {
		how = "ok"
	}
	if e.Part {
		how = "part"
	}
	Say(s, b, e.Name, e.ID, how, strconv.Itoa(e.Status), e.Body)
}
