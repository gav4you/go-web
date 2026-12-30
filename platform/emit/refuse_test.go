package emit

import (
	"errors"
	"fmt"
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
	want := map[string]string{}
	for _, file := range []string{"testdata/refused/page.go", "testdata/refused/other/other.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			if _, text, ok := strings.Cut(line, "// refused: "); ok {
				want[fmt.Sprintf("%s:%d", file, i+1)] = text
			}
		}
	}
	got := map[string]bool{}
	for _, e := range list {
		at := fmt.Sprintf("%s:%d", e.Pos.Filename, e.Pos.Line)
		text, ok := want[at]
		if !ok {
			t.Errorf("refused without need: %v", e)
			continue
		}
		if strings.Contains(e.Msg, text) {
			got[at] = true
		} else if !got[at] {
			t.Logf("%s: %s", at, e.Msg)
		}
	}
	for at, text := range want {
		if !got[at] {
			t.Errorf("%s was not refused with %q", at, text)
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
