package webtest_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/webtest"
)

// Whoever writes a file or prints something is outside of Go for a moment. Nobody may take that
// for the end of an action.
func TestOutside(t *testing.T) {
	type state struct {
		file *os.File
		N    int
	}
	file, err := os.Create(filepath.Join(t.TempDir(), "file"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	p := web.Page[state]{
		Open: func(s *state, b *web.Browser, start web.Start) { s.file = file },
		Actions: []web.Action[state]{{Name: "write", Do: func(s *state, b *web.Browser, e web.Event) {
			for range 5 {
				s.file.WriteString("line\n")
				s.file.Sync()
			}
			s.N++
		}}},
	}
	s := webtest.Open(p, web.Start{})
	for i := 1; i <= 300; i++ {
		if s.Fire("write", web.Event{}); s.State.N != i {
			t.Fatalf("after %d actions, %d are over", i, s.State.N)
		}
	}
}
