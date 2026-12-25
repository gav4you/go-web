// Package page is the page that checks the translation. Each action listens to
// a browser event of its own name, which the test sends to the window.
package page

import (
	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/echo"
	"github.com/gav4you/go-web/platform/internal/conform/late"
	"github.com/gav4you/go-web/platform/internal/conform/stops"
	"github.com/gav4you/go-web/platform/web"
)

// Page lists the checks. Those in package late are downloaded on demand.
var Page = web.Page[conform.State]{
	Open:    Open,
	Loading: Loading,
	Actions: []web.Action[conform.State]{
		{Name: "integers", On: "integers", Do: integers},
		{Name: "small", On: "small", Do: small},
		{Name: "bits", On: "bits", Do: bits},
		{Name: "floats", On: "floats", Do: floats},
		{Name: "texts", On: "texts", Do: texts},
		{Name: "library", On: "library", Do: library},
		{Name: "order", On: "order", Do: order},
		{Name: "slices", On: "slices", Do: slices},
		{Name: "arrays", On: "arrays", Do: arrays},
		{Name: "maps", On: "maps", Do: maps},
		{Name: "structs", On: "structs", Do: structs},
		{Name: "pointers", On: "pointers", Do: pointers},
		{Name: "embedded", On: "embedded", Do: embedded},
		{Name: "closures", On: "closures", Do: closures},
		{Name: "loops", On: "loops", Do: loops},
		{Name: "choices", On: "choices", Do: choices},
		{Name: "several", On: "several", Do: several},
		{Name: "reading", On: "reading", Do: late.Reading},
		{Name: "writing", On: "writing", Do: late.Writing},
		{Name: "started", On: "started", Do: started},
		{Name: "names", On: "names", Do: names},
		{Name: "kinds", On: "kinds", Do: kinds},
		{Name: "nested", On: "nested", Do: nested},
		{Name: "variadic", On: "variadic", Do: variadic},
		{Name: "copies", On: "copies", Do: copies},
		{Name: "pairs", On: "pairs", Do: pairs},
		{Name: "targets", On: "targets", Do: targets},
		{Name: "rounds", On: "rounds", Do: rounds},
		{Name: "results", On: "results", Do: results},
		{Name: "room", On: "room", Do: room},
		{Name: "empties", On: "empties", Do: empties},
		{Name: "odds", On: "odds", Do: odds},
		{Name: "digits", On: "digits", Do: digits},
		{Name: "lists", On: "lists", Do: lists},
		{Name: "long", On: "long", Do: long},
		{Name: "older", On: "older", Do: older},
		{Name: "counters", On: "counters", Do: counters},
		{Name: "places", On: "places", Do: places},
		{Name: "renewed", On: "renewed", Do: renewed},
		{Name: "files", On: "files", Do: files},

		{Name: "late", On: "late", Do: late.Late},
		{Name: "again", On: "again", Do: late.Again},
		{Name: "both", On: "both", Do: late.Both},
		{Name: "echo", On: "echo", Do: says},
		{Name: "echoed", Do: echoed},

		{Name: "drop", On: "drop", Do: drop},
		{Name: "month", On: "month", Do: month},
		{Name: "count", On: "count", Do: count},
		{Name: "stop", On: "stop", Do: stops.Stop},
		{Name: "fail", On: "fail", Do: late.Fail},
	},
}

// Open counts, to show that it runs once.
func Open(s *conform.State, b *web.Browser, start web.Start) {
	s.Count++
	s.Text(start.Data)
	b.SetText("out", "open")
}

// drop takes back an action whose code may still be on its way.
func drop(s *conform.State, b *web.Browser, e web.Event) { b.Cancel("late") }

// month asks for an action after 30 days. A browser's timer only has room for
// 24.8 days.
func month(s *conform.State, b *web.Browser, e web.Event) {
	b.After("count", 30*24*60*60*1000)
	b.After("stop", 1<<62)
}

func count(s *conform.State, b *web.Browser, e web.Event) { s.Count++ }

func says(s *conform.State, b *web.Browser, e web.Event) {
	late.Both(s, b, e)
	echo.Say(b, "echoed", "é😀")
}

func echoed(s *conform.State, b *web.Browser, e web.Event) { s.Text(e.Value) }

// Loading leaves no trace in the state, because only the browser downloads.
func Loading(s *conform.State, b *web.Browser, load web.Load) {}
