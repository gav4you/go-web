// Package page is the page that checks the translation. Each action listens to
// a browser event of its own name, which the test sends to the window.
package page

import (
	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/careful"
	"github.com/gav4you/go-web/platform/internal/conform/echo"
	"github.com/gav4you/go-web/platform/internal/conform/faces"
	"github.com/gav4you/go-web/platform/internal/conform/formats"
	"github.com/gav4you/go-web/platform/internal/conform/generics"
	"github.com/gav4you/go-web/platform/internal/conform/late"
	"github.com/gav4you/go-web/platform/internal/conform/links"
	"github.com/gav4you/go-web/platform/internal/conform/stops"
	"github.com/gav4you/go-web/platform/internal/conform/tools"
	"github.com/gav4you/go-web/platform/web"
)

// Page lists the checks. Those in package late are downloaded on demand.
var Page = web.Page[conform.State]{
	Open:    Open,
	Loading: Loading,
	Actions: []web.Action[conform.State]{
		{Name: "integers", On: "integers", Custom: true, Do: integers},
		{Name: "small", On: "small", Custom: true, Do: small},
		{Name: "bits", On: "bits", Custom: true, Do: bits},
		{Name: "floats", On: "floats", Custom: true, Do: floats},
		{Name: "texts", On: "texts", Custom: true, Do: texts},
		{Name: "library", On: "library", Custom: true, Do: library},
		{Name: "order", On: "order", Custom: true, Do: order},
		{Name: "slices", On: "slices", Custom: true, Do: slices},
		{Name: "arrays", On: "arrays", Custom: true, Do: arrays},
		{Name: "maps", On: "maps", Custom: true, Do: maps},
		{Name: "structs", On: "structs", Custom: true, Do: structs},
		{Name: "pointers", On: "pointers", Custom: true, Do: pointers},
		{Name: "embedded", On: "embedded", Custom: true, Do: embedded},
		{Name: "closures", On: "closures", Custom: true, Do: closures},
		{Name: "loops", On: "loops", Custom: true, Do: loops},
		{Name: "choices", On: "choices", Custom: true, Do: choices},
		{Name: "several", On: "several", Custom: true, Do: several},
		{Name: "reading", On: "reading", Custom: true, Do: late.Reading},
		{Name: "writing", On: "writing", Custom: true, Do: late.Writing},
		{Name: "started", On: "started", Custom: true, Do: started},
		{Name: "names", On: "names", Custom: true, Do: names},
		{Name: "kinds", On: "kinds", Custom: true, Do: kinds},
		{Name: "nested", On: "nested", Custom: true, Do: nested},
		{Name: "variadic", On: "variadic", Custom: true, Do: variadic},
		{Name: "copies", On: "copies", Custom: true, Do: copies},
		{Name: "pairs", On: "pairs", Custom: true, Do: pairs},
		{Name: "targets", On: "targets", Custom: true, Do: targets},
		{Name: "rounds", On: "rounds", Custom: true, Do: rounds},
		{Name: "results", On: "results", Custom: true, Do: results},
		{Name: "room", On: "room", Custom: true, Do: room},
		{Name: "empties", On: "empties", Custom: true, Do: empties},
		{Name: "odds", On: "odds", Custom: true, Do: odds},
		{Name: "digits", On: "digits", Custom: true, Do: digits},
		{Name: "lists", On: "lists", Custom: true, Do: lists},
		{Name: "long", On: "long", Custom: true, Do: long},
		{Name: "older", On: "older", Custom: true, Do: older},
		{Name: "counters", On: "counters", Custom: true, Do: counters},
		{Name: "places", On: "places", Custom: true, Do: places},
		{Name: "renewed", On: "renewed", Custom: true, Do: renewed},
		{Name: "cycles", On: "cycles", Custom: true, Do: cycles},
		{Name: "methods", On: "methods", Custom: true, Do: methods},
		{Name: "once", On: "once", Custom: true, Do: once},
		{Name: "files", On: "files", Custom: true, Do: files},
		{Name: "prints", On: "prints", Custom: true, Do: prints},
		{Name: "shapes", On: "shapes", Custom: true, Do: faces.Shapes},
		{Name: "calculations", On: "calculations", Custom: true, Do: faces.Calculations},
		{Name: "values", On: "values", Custom: true, Do: faces.Values},
		{Name: "switches", On: "switches", Custom: true, Do: faces.Switches},
		{Name: "errors", On: "errors", Custom: true, Do: faces.Errors},
		{Name: "meanings", On: "meanings", Custom: true, Do: faces.Meanings},
		{Name: "leaves", On: "leaves", Custom: true, Do: faces.Leaves},
		{Name: "keyed", On: "keyed", Custom: true, Do: faces.Keys},
		{Name: "gives", On: "gives", Custom: true, Do: gives},
		{Name: "takes", On: "takes", Custom: true, Do: late.Takes},
		{Name: "returns", On: "returns", Custom: true, Do: returns},
		{Name: "tables", On: "tables", Custom: true, Do: formats.Tables},
		{Name: "printing", On: "printing", Custom: true, Do: formats.Values},
		{Name: "addresses", On: "addresses", Custom: true, Do: formats.Addresses},
		{Name: "wraps", On: "wraps", Custom: true, Do: formats.Wraps},
		{Name: "console", On: "console", Custom: true, Do: formats.Console},
		{Name: "orders", On: "orders", Custom: true, Do: formats.Orders},
		{Name: "writers", On: "writers", Custom: true, Do: formats.Writers},
		{Name: "changes", On: "changes", Custom: true, Do: formats.Changes},
		{Name: "turns", On: "turns", Custom: true, Do: formats.Turns},
		{Name: "fails", On: "fails", Custom: true, Do: formats.Fails},
		{Name: "generic", On: "generic", Custom: true, Do: generics.Lists},
		{Name: "stores", On: "stores", Custom: true, Do: generics.Stores},
		{Name: "rules", On: "rules", Custom: true, Do: generics.Rules},
		{Name: "typenames", On: "typenames", Custom: true, Do: generics.Names},
		{Name: "chosen", On: "chosen", Custom: true, Do: generics.Chosen[int]},
		{Name: "another", On: "another", Custom: true, Do: (generics.Chosen[*conform.Point])},
		{Name: "newer", On: "newer", Custom: true, Do: generics.Newer},
		{Name: "sequences", On: "sequences", Custom: true, Do: generics.Sequences},
		{Name: "exits", On: "exits", Custom: true, Do: generics.Exits},
		{Name: "links", On: "links", Custom: true, Do: links.Links},
		{Name: "found", On: "found", Custom: true, Do: links.Found},
		{Name: "windows", On: "windows", Custom: true, Do: links.Windows},
		{Name: "sides", On: "sides", Custom: true, Do: links.Sides},
		{Name: "holds", On: "holds", Custom: true, Do: links.Holds},
		{Name: "moves", On: "moves", Custom: true, Do: links.Moves},
		{Name: "counting", On: "counting", Custom: true, Do: tools.Counting},
		{Name: "queues", On: "queues", Custom: true, Do: tools.Queues},
		{Name: "streams", On: "streams", Custom: true, Do: tools.Streams},
		{Name: "words", On: "words", Custom: true, Do: tools.Words},
		{Name: "locks", On: "locks", Custom: true, Do: tools.Locks},
		{Name: "waves", On: "waves", Custom: true, Do: tools.Waves},
		{Name: "settings", On: "settings", Custom: true, Do: tools.Settings},
		{Name: "parsing", On: "parsing", Custom: true, Do: careful.Parsing},
		{Name: "cleaning", On: "cleaning", Custom: true, Do: careful.Cleaning},
		{Name: "failing", On: "failing", Custom: true, Do: careful.Failing},
		{Name: "halfway", On: "halfway", Custom: true, Do: careful.Halfway},
		{Name: "promoted", On: "promoted", Custom: true, Do: careful.Embedded},
		{Name: "tooearly", On: "tooearly", Custom: true, Do: careful.Early},
		{Name: "hooks", On: "hooks", Custom: true, Do: careful.Hooks},
		{Name: "kits", On: "kits", Custom: true, Do: late.Kits},

		{Name: "late", On: "late", Custom: true, Do: late.Late},
		{Name: "again", On: "again", Custom: true, Do: late.Again},
		{Name: "both", On: "both", Custom: true, Do: late.Both},
		{Name: "echo", On: "echo", Custom: true, Do: says},
		{Name: "echoed", Do: echoed},

		{Name: "drop", On: "drop", Do: drop},
		{Name: "month", On: "month", Custom: true, Do: month},
		{Name: "count", On: "count", Custom: true, Do: count},
		{Name: "stop", On: "stop", Custom: true, Do: stops.Stop},
		{Name: "fail", On: "fail", Custom: true, Do: late.Fail},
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
