// Package logs is a page that only writes with the functions of package log. The translator puts
// these lines together itself, and the page has no Logger. Package own has all the rest.
package logs

import (
	"fmt"
	"log"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Page writes some lines when it opens, and others with each event.
var Page = web.Page[conform.State]{Open: open, Actions: []web.Action[conform.State]{{Name: "say", On: "say", Custom: true, Do: say}}}

// Nobody knows before the page runs whether one of these texts ends a line.
var ends = []string{"without its end", "with it\n", "with two\n\n", "\n", ""}

// A noisy value writes a line when somebody asks for its text.
type noisy string

func (n noisy) String() string {
	log.Println("somebody asks for", string(n))
	return "<" + string(n) + ">"
}

func open(s *conform.State, b *web.Browser, start web.Start) {
	log.SetFlags(0)
	log.Println("a line", 1, 2.5, nil, []string{"a", "b"}, conform.Point{X: 1, Y: 2})
	log.Print("without its end")
	log.Print("with it\n")
	log.Print("two\nof them")
	log.Print(1, 2, "a", "b", 3)
	log.Printf("%d of %q", 3, "them")
	log.Printf("%05.1f\n", 2.25)
	log.Print()
	log.Println()
	for _, text := range ends {
		log.Print(text)
		log.Printf("%d: %s", len(text), text)
	}
	log.Println("é", "\xff")
	fmt.Println("beside it")
	println("and this")
}

func say(s *conform.State, b *web.Browser, e web.Event) {
	s.Count++
	log.SetFlags(log.Lshortfile)
	log.SetPrefix("logs: ")
	log.Println("where it stands")
	log.Println(noisy("one"), noisy("two"))
	log.SetFlags(log.Lshortfile | log.Lmsgprefix)
	log.Printf("%v and %5d", noisy("three"), s.Count)
	for i := range 2 {
		func() { log.Print("a function without a name ", i) }()
	}
	log.Output(1, "by hand")
	s.Text(log.Prefix())
	s.Int(log.Flags())
	s.Text(caught(func() { log.Panicf("%d mistakes", s.Count) }))
	s.Text(caught(func() { log.Panicln("another", noisy("one")) }))
	log.SetFlags(0)
	log.SetPrefix("")
	log.Print("the end")
}

// caught returns what f panics with.
func caught(f func()) (text string) {
	defer func() { text = fmt.Sprint(recover()) }()
	f()
	return ""
}
