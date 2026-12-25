// Package late is downloaded on demand. It shares variables with the opening
// code, and has some of its own.
package late

import (
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/echo"
	"github.com/gav4you/go-web/platform/web"
)

// calls belongs to this package alone and starts as a constant, so it can
// arrive with the package.
var calls = 5

// names is computed when the program starts, so it has to be in the opening.
var names = strings.Split("a b c", " ")

var table = []conform.Note{{ID: 1, Tags: []string{"plain"}}, {Title: "second"}}

// Late uses variables of both sides.
func Late(s *conform.State, b *web.Browser, e web.Event) {
	calls++
	conform.Shared += calls
	s.Int(calls, conform.Shared, len(names))
	s.Int(conform.Next(), conform.Shared)
	table[0].ID++
	s.Notes = append(s.Notes, table...)
	s.Text(strings.Join(names, "+"), strings.ToUpper(strings.Repeat("ab", 2)))
	names = append(names, strconv.Itoa(calls))
	conform.Level = 4
	conform.Level++
	conform.Label += "ate"
	conform.Limits[0], conform.Limits[1] = conform.Level, 9
	b.SetText("out", "late")
	echo.Shout(b, "echoed", "late")
	b.Fire("again")
}

// Both is an action, and the opening code calls it, too.
func Both(s *conform.State, b *web.Browser, e web.Event) {
	calls += 10
	s.Int(calls)
}

// Fail stops the page with a mistake in code that came later.
func Fail(s *conform.State, b *web.Browser, e web.Event) {
	s.Text(names[len(names)])
}

// Again sees what Late left.
func Again(s *conform.State, b *web.Browser, e web.Event) {
	conform.Shared -= 2
	s.Int(calls, conform.Shared, table[0].ID, len(names))
	names = nil
	s.Int(conform.Level, conform.Limits[0], conform.Limits[1])
	s.Text(conform.Label)
	s.Bool(names == nil, e.OK)
}
