package page

import (
	"testing"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/emit"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform/stops"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web/webtest"
)

const path = "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform/page"

// Every check runs in Go. The browser tests in qa replay the same events and
// compare the results.
func TestChecksRun(t *testing.T) {
	s := webtest.Open(Page, web.Start{Data: "data"})
	for _, a := range Page.Actions {
		if a.Name != "stop" && a.Name != "count" {
			s.Fire(a.Name, web.Event{OK: true})
		}
	}
	if n := len(s.State.Ints); n < 5000 {
		t.Errorf("only %d numbers were compared", n)
	}
}

// Go itself must fail in the cases that are listed as failing in Go, and only
// in those.
func TestStops(t *testing.T) {
	for n := 1; n <= stops.Cases; n++ {
		s := webtest.Open(Page, web.Start{})
		for s.State.Count < n {
			s.Fire("count", web.Event{OK: true})
		}
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			s.Fire("stop", web.Event{OK: true})
			return
		}()
		if failed != (n <= stops.Panics) {
			t.Errorf("case %d: Go panicked: %v", n, failed)
		}
	}
}

func TestBuilds(t *testing.T) {
	prog, err := emit.Load("../../..", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []emit.Mode{emit.Auto, emit.Bundle} {
		out, err := prog.Page(path, "Page", emit.Options{Mode: mode})
		if err != nil {
			t.Fatal(err)
		}
		if want := map[emit.Mode]int{emit.Auto: 3, emit.Bundle: 1}[mode]; len(out.Modules) != want {
			t.Errorf("mode %d: %d modules, want %d", mode, len(out.Modules), want)
		}
	}
}
