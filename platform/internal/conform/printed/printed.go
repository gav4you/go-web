// Package printed is a page whose own code makes values and never prints them. Code
// that comes later does that, and each part of it asks the values for something else.
package printed

import (
	"errors"
	"strconv"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/printed/more"
	"github.com/gav4you/go-web/platform/internal/conform/printed/say"
	"github.com/gav4you/go-web/platform/web"
)

// Page has its code in three parts.
var Page = web.Page[conform.State]{Open: open, Actions: []web.Action[conform.State]{
	{Name: "say", On: "say", Custom: true, Do: say.Say},
	{Name: "more", On: "more", Custom: true, Do: more.Say},
}}

type (
	score int
	label string
	entry struct {
		Name  string
		Score score
		note  label
		next  *entry
	}
	table map[label]score
	named struct{ entry }
)

func (s score) String() string { return strconv.Itoa(int(s)) + " points" }
func (e *entry) Error() string { return "no " + e.Name }

func open(s *conform.State, b *web.Browser, start web.Start) {
	s.Any = append(s.Any, score(3), label("a"), entry{Name: "b", Score: 4, note: "c"}, &entry{Name: "d"}, table{"e": 5, "": 6}, named{entry{Name: "f"}},
		[]score{7}, [2]label{"g"}, errors.New("h"), []any{score(8), nil, 1.5}, struct {
			A any
			b []byte
		}{score(9), []byte("i")}, conform.Point{X: 1, Y: 2})
}
