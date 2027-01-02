// Package own is a page with loggers of its own, which writes to the console in every other way, too, and
// takes it away from package fmt for a moment.
package own

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Page writes some lines when it opens, others with an event, and has an action that ends its code.
var Page = web.Page[conform.State]{Open: open, Actions: []web.Action[conform.State]{
	{Name: "say", On: "say", Custom: true, Do: say},
	{Name: "exit", On: "exit", Custom: true, Do: exit},
}}

var kept = log.New(io.Discard, "own: ", log.Lshortfile)

// A loud value counts how often somebody asks for its text.
type loud struct{ asked *int }

func (l loud) String() string { *l.asked++; return "loud" }

func open(s *conform.State, b *web.Browser, start web.Start) {
	var text strings.Builder
	asked := 0
	kept.Print("nobody sees this, and nobody asks ", loud{&asked})
	kept.SetOutput(&text)
	kept.Println("into a text", loud{&asked}, asked)
	kept.SetOutput(io.MultiWriter(&text, os.Stderr))
	kept.SetFlags(log.Lmsgprefix)
	kept.Printf("into two places: %v", loud{&asked})
	func() {
		defer func() { s.Text(fmt.Sprint(recover())) }()
		kept.Panic("caught ", loud{&asked})
	}()
	s.Int(asked)
	s.Text(text.String())

	log.SetFlags(0)
	log.SetOutput(os.Stdout)
	log.Println("the standard logger")
	log.Default().SetPrefix("std: ")
	write := log.Println
	write("through a variable")
	defer log.Println("after everything else")
	log.SetOutput(os.Stderr)
	s.Bool(log.Writer() == os.Stderr)
	log.Print("back again")
}

func say(s *conform.State, b *web.Browser, e web.Event) {
	fmt.Fprintln(os.Stderr, "one line", 1)
	fmt.Fprintf(os.Stdout, "%s|", "half of one")
	fmt.Fprint(os.Stderr, "and ", 2, " more")
	os.Stdout.WriteString(" parts\n")
	n, err := os.Stderr.Write([]byte("bytes\nin two lines\n"))
	s.Int(n)
	s.Bool(err == nil)

	w := bufio.NewWriter(os.Stdout)
	fmt.Fprintf(w, "%05d", 42)
	w.WriteString(" comes later\n")
	fmt.Println("first this")
	s.Int(w.Buffered())
	w.Flush()

	out := os.Stdout
	os.Stdout = nil
	n, err = fmt.Println("nobody sees this")
	os.Stdout = out
	s.Int(n)
	s.Text(fmt.Sprint(err, errors.Is(err, fs.ErrInvalid), os.IsNotExist(err)))

	const name = "GOWEB_CONFORM"
	defer os.Unsetenv(name)
	_, before := os.LookupEnv(name)
	err = os.Setenv(name, "it's here")
	s.Text(fmt.Sprint(before, err, os.Getenv(name), os.ExpandEnv("<$"+name+"|${"+name+"}>"), os.Setenv("a=b", "") != nil)) // Windows has other words for that mistake
}

func exit(s *conform.State, b *web.Browser, e web.Event) {
	defer b.SetText("out", "a deferred call has run")
	defer func() { recover(); b.SetText("out", "somebody has caught it") }()
	b.SetText("out", "the page went on")
	os.Exit(3)
}
