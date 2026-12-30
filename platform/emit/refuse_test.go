package emit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestRefused(t *testing.T) {
	t.Run("page", func(t *testing.T) { refused(t, "testdata/refused") })
	t.Run("jobs", func(t *testing.T) { refused(t, "testdata/jobs") })
}

// refused translates the page of a directory, and compares what is refused with its comments.
func refused(t *testing.T, dir string) {
	prog, err := Load(".", "./"+dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = prog.Page("github.com/gav4you/go-web/platform/emit/"+dir, "Page", Options{})
	var list Errors
	if !errors.As(err, &list) {
		t.Fatalf("got %v, want a list of refused lines", err)
	}
	want := map[string]string{}
	lines := map[string]string{} // the numbers of the lines of page.go
	files, err := filepath.Glob(dir + "/*.go")
	more, err2 := filepath.Glob(dir + "/*/*.go")
	if err := errors.Join(err, err2); err != nil {
		t.Fatal(err)
	}
	for _, file := range append(files, more...) {
		file = filepath.ToSlash(file)
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			if file == dir+"/page.go" {
				lines[strings.TrimSpace(line)] = strconv.Itoa(i + 1)
			}
			if _, text, ok := strings.Cut(line, "// refused: "); ok {
				want[fmt.Sprintf("%s:%d", file, i+1)] = strings.TrimSpace(text)
			}
		}
	}
	// A message can name another line. Here, that is the one that begins with the words
	// between < and >.
	begins := regexp.MustCompile("<(.+)>")
	for at, text := range want {
		want[at] = begins.ReplaceAllStringFunc(text, func(start string) string {
			for line, number := range lines {
				if strings.HasPrefix(line, start[1:len(start)-1]) {
					return number
				}
			}
			return start
		})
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

// The parts of a page are called A, B, C and so on in it. A piece of the runtime that has such a
// name for a variable of its own can't see the part with this name any more.
func TestCapitals(t *testing.T) {
	capital := regexp.MustCompile(`[(\[{, ]([A-Z])[)\]},=; ]`)
	for name, code := range runtime {
		for _, code := range []string{code, withLoose[name]} {
			for _, found := range capital.FindAllStringSubmatch(code, -1) {
				t.Errorf("%s has a variable with the name %s", name, found[1])
			}
		}
	}
}
