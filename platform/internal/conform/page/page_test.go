package page

import (
	"go/build"
	list "slices"
	"testing"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/conform/stops"
	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/webtest"
)

const path = "github.com/gav4you/go-web/platform/internal/conform/page"

// Every check runs in Go. The browser tests in qa replay the same events and
// compare the results.
func TestChecksRun(t *testing.T) {
	s := webtest.Open(Page, web.Start{Data: "data"})
	for _, a := range Page.Actions {
		if a.Name != "stop" && a.Name != "fail" && a.Name != "count" {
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
	newest := list.Contains(build.Default.ReleaseTags, "go1.27")
	for n := 1; n <= stops.Cases; n++ {
		if !newest && n > stops.Panics-2 && n <= stops.Panics {
			continue
		}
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
		if want := map[emit.Mode]int{emit.Auto: 6, emit.Bundle: 1}[mode]; len(out.Modules) != want {
			t.Errorf("mode %d: %d modules, want %d", mode, len(out.Modules), want)
		}
	}
}
