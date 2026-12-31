package emit

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Whoever asks two questions about what stands in something else needs twice as long for each
// level. Such a page would take longer than anybody waits.
func TestDeep(t *testing.T) {
	brackets, structs := "x == 0", "type E0 struct{ n int }\n"
	for i := range 100 {
		brackets = fmt.Sprintf("x == %d || !(ok && (%s))", i, brackets)
		structs += fmt.Sprintf("type E%d struct { a int; E%d }\n", i+1, i)
	}
	for name, code := range map[string]string{
		"a long condition":       `func f(x int, ok bool) bool { return ok` + strings.Repeat(" || x == 3", 3000) + ` }`,
		"conditions in brackets": `func f(x int, ok bool) bool { return ` + brackets + ` }`,
		"structs in structs": structs + `func same(e E100, a int) (E100, int) { return e, a }
func f(x int, ok bool) bool {
	e := E100{a: x}
	d, n := same(e, func() int { e.n++; return e.n }())
	return d == e && d.n == n
}`,
	} {
		dir := module(t, "1.26", "page.go", `package site

import "`+WebPath+`"

type S struct{ OK bool }

func Open(s *S, b *web.Browser, start web.Start) { s.OK = f(len(start.Saved), true) }

var Page = web.Page[S]{Open: Open}

`+code)
		done := make(chan error, 1)
		go func() { _, err := build(dir); done <- err }()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(time.Minute):
			t.Errorf("%s: the build doesn't end", name)
		}
	}
}
