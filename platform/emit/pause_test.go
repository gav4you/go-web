package emit

import (
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// In TestEverythingWaits, each function of the platform's own pages stops at its beginning, so
// everything that calls one has to wait. The translator then finds a call that nobody waits
// for, and a yield* that takes more than a call. Whether the answers are right, the tables of
// internal/grid ask.
func TestEverythingWaits(t *testing.T) {
	paths := []string{
		"../internal/conform/page", "../internal/conform/parts", "../internal/conform/jobs", "../internal/conform/waits",
		"../internal/conform/later", "../internal/conform/printed", "../internal/home/page", "../internal/lesson/page",
	}
	prog, err := Load(".", paths...)
	if err != nil {
		t.Fatal(err)
	}
	pages := 0
	for _, p := range prog.Packages() {
		scope := prog.find(p.Path).types.Scope()
		for _, name := range scope.Names() {
			v, ok := scope.Lookup(name).(*types.Var)
			if !ok || !v.Exported() {
				continue
			}
			named, ok := types.Unalias(v.Type()).(*types.Named)
			if !ok || named.Obj().Name() != "Page" || named.Obj().Pkg().Path() != WebPath {
				continue
			}
			pages++
			out, err := prog.Page(p.Path, name, Options{Mode: Auto, Pause: func(token.Position) bool { return true }})
			if err != nil {
				t.Errorf("%s.%s: %.2000v", p.Path, name, err)
				continue
			}
			waits := 0
			for _, m := range out.Modules {
				waits += strings.Count(m.Code, "yield*")
			}
			if waits < 5 {
				t.Errorf("%s.%s: only %d places wait", p.Path, name, waits)
			}
		}
	}
	if pages < 40 {
		t.Errorf("only %d pages", pages)
	}
}

func TestOnlyCall(t *testing.T) {
	for code, want := range map[string]bool{
		"f()":                             true,
		"f(a),b":                          true,
		"f(a[0],{b:1})}":                  true,
		`x.m(")",'"',"\")")])`:            true,
		"(a||b)(c):d":                     true,
		"function*(a){return a}(1);":      true,
		"\x001\x00(a)\n":                  true,
		"\x012\x01\x001\x00(a)\x013\x01)": true,
		"$a(`${f(`}`)}`).b[1](`(`);":      true,
		"f(a).x":                          false,
		"f(a)[0]":                         false,
		"f(a)+1":                          false,
		"f(a)===b":                        false,
		"f(a)?b:c":                        false,
		"f(a)&&b":                         false,
		"\x001\x00(a)\x013\x01.x":         false,
		"f(a)\x012\x01===b":               false,
		"f":                               false,
		"(f(a))":                          false,
		"a.b;":                            false,
		"function*(a){return a};":         false,
		"\x001\x00(a)\x001\x00":           false,
	} {
		if got := onlyCall(code, 0); got != want {
			t.Errorf("%q: %t", code, got)
		}
	}
}
