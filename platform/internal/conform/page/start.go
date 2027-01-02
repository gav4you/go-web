package page

import (
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/begin"
	"github.com/gav4you/go-web/platform/web"
)

// Start-up code. Go sorts the variables by what they need, runs init functions
// after them, and starts imported packages first.
var (
	first   = second + 1
	second  = third()
	words   = strings.Fields("one two  three")
	log     []string
	plain   = map[string]int{"x": 1}
	x1, x2  = divide(17, 3)
	_       = note("blank")
	pointer = &conform.Point{X: first}
	keyed   = map[int]string{second: "k", 1: "one"}
	listing = ([]int{5, 6})

	greetings      = map[string]string{"hello": "Guten Tag"}
	hello, known   = greetings["hello"]
	bye, unknown   = greetings["bye"]
	_, there       = greetings["hello"]
	corners        = map[int]conform.Point{4: {X: 1, Y: 2}}
	nook, fourth   = corners[4]
	_, fifth       = corners[5]
	missing, sixth = corners[len(words)*2]
)

func third() int { note("third"); return 40 }

func note(what string) int {
	log = append(log, what)
	return len(log)
}

func init() {
	note("init " + strconv.Itoa(first))
	plain["y"] = 2
}

func init() {
	note("second init")
	conform.Shared += 10
	if len(log) > 2 {
		return
	}
	note("never")
}

func init() { note("third init") }

func started(s *conform.State, b *web.Browser, e web.Event) {
	s.Int(first, second, len(words), plain["x"], plain["y"], x1, x2, pointer.X, conform.Shared)
	s.Int(conform.Next())
	s.Text(log...)
	s.Text(begin.Order())
	s.Text(words...)
	s.Int(conform.Level, conform.Limits[1])
	s.Text(conform.Label)
	s.Text(keyed[40], keyed[1])
	s.Int(listing...)
	log = nil
	first++
	s.Int(first)

	s.Text(hello, bye)
	s.Bool(known, unknown, there, fourth, fifth, sixth)
	nook.X += 5
	missing.Y += 6
	s.Int(nook.X, nook.Y, corners[4].X, missing.X, missing.Y, len(corners))
}
