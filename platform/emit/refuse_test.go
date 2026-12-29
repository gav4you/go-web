package emit

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestRefused(t *testing.T) {
	const path = "github.com/gav4you/go-web/platform/emit/testdata/refused"
	prog, err := Load(".", "./testdata/refused")
	if err != nil {
		t.Fatal(err)
	}
	_, err = prog.Page(path, "Page", Options{})
	var list Errors
	if !errors.As(err, &list) {
		t.Fatalf("got %v, want a list of refused lines", err)
	}
	src, err := os.ReadFile("testdata/refused/page.go")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{}
	for i, line := range strings.Split(string(src), "\n") {
		if _, text, ok := strings.Cut(line, "// refused: "); ok {
			want[i+1] = text
		}
	}
	got := map[int]bool{}
	for _, e := range list {
		text, ok := want[e.Pos.Line]
		if !ok || e.Pos.Filename != "testdata/refused/page.go" {
			t.Errorf("refused without need: %v", e)
			continue
		}
		if strings.Contains(e.Msg, text) {
			got[e.Pos.Line] = true
		} else if !got[e.Pos.Line] {
			t.Logf("line %d: %s", e.Pos.Line, e.Msg)
		}
	}
	for line, text := range want {
		if !got[line] {
			t.Errorf("line %d was not refused with %q", line, text)
		}
	}
}

// Texts in runtime.go name both kinds in the same way.
func TestNames(t *testing.T) {
	for name := range special {
		if runtime[name] != "" {
			t.Errorf("%s is a piece of the runtime, and a property of classes, too", name)
		}
	}
}
