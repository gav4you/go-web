package emit

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gav4you/go-web/platform/internal/asset"
	"github.com/gav4you/go-web/platform/internal/sourcemap"
)

// module writes a module with one page and returns its directory. The files
// are given as name, content, name, content.
func module(t *testing.T, version string, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	platform, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	const name = "github.com/gav4you/go-web/platform"
	mod := "module site\n\ngo " + version + "\n\nrequire " + name + " v0.0.0\n\nreplace " + name + " => " + filepath.ToSlash(platform) + "\n"
	if slices.Contains(files, "old/go.mod") {
		mod += "\nrequire old v0.0.0\n\nreplace old => ./old\n"
	}
	files = append(files, "go.mod", mod)
	for i := 0; i < len(files); i += 2 {
		file := filepath.Join(dir, files[i])
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(files[i+1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const start = `package site

import "` + WebPath + `"

type S struct{ N int }

func Open(s *S, b *web.Browser, start web.Start) {}
func Do(s *S, b *web.Browser, e web.Event) { s.N++ }
func Job(input string, tell func(string)) (string, error) { return input, nil }
`

func build(dir string) (*Output, error) {
	prog, err := Load(dir, ".")
	if err != nil {
		return nil, err
	}
	return prog.Page("site", "Page", Options{})
}

// A page can be built from any module that uses package web.
func TestOtherModule(t *testing.T) {
	out, err := build(module(t, "1.26", "page.go", start+`var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", ID: "x", Do: Do}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Modules) != 1 || !strings.Contains(out.Modules[0].Code, `["a",`) {
		t.Errorf("unexpected modules: %+v", out.Modules)
	}
}

// Somebody can have installed goweb before they updated Go.
func TestTooOld(t *testing.T) {
	for _, c := range []struct {
		goweb, command string
		old, new       bool
	}{
		{"go1.26.0", "go1.27.5\n", true, false},
		{"go1.26.0", "go1.27.5 X:jsonv2\n", true, false},
		{"go1.27.0", "go1.27.5\n", false, false},
		{"go1.27.5", "go1.26.0\n", false, true},
		{"go1.26.0", "devel go1.28-0123456789 Thu Jan 1 00:00:00 2026 +0000\n", false, false},
		{"devel go1.28-0123456789 Thu Jan 1 00:00:00 2026 +0000", "go1.27.5\n", false, false},
	} {
		if err := tooOld(c.goweb, c.command); (err != nil) != c.old {
			t.Errorf("goweb from %s and %q: %v", c.goweb, c.command, err)
		}
		if text := tooNew(c.goweb, c.command); (text != "") != c.new {
			t.Errorf("the letters of goweb from %s with %q: %s", c.goweb, c.command, text)
		}
	}
}

// The tables of letters come from goweb. If the Go that is installed has older ones, a page
// that needs them would give other results than its server.
func TestNewerLetters(t *testing.T) {
	for name, want := range map[string]string{"TrimSpace": "", "ToUpper": "page.go:6:61: newer"} {
		prog, err := Load(module(t, "1.26", "page.go", `package site

import ("strings"; "github.com/gav4you/go-web/platform/web")

type S struct{ Text string }
func Open(s *S, b *web.Browser, start web.Start) { s.Text = strings.`+name+`(s.Text) }
var Page = web.Page[S]{Open: Open}
`), ".")
		if err != nil {
			t.Fatal(err)
		}
		prog.letters = "newer"
		_, err = prog.Page("site", "Page", Options{})
		if got := fmt.Sprint(err); (err != nil) != (want != "") || !strings.Contains(got, want) {
			t.Errorf("%s: got %v, want %q", name, err, want)
		}
	}
}

func TestBadPages(t *testing.T) {
	for _, c := range []struct{ name, page, want string }{
		{"no Open", `var Page = web.Page[S]{}`, "page.go:10:12: the page has no Open function"},
		{"not a page", `var Page = 5`, "Page has to be a web.Page"},
		{"made elsewhere", `var Page = made()
			func made() web.Page[S] { return web.Page[S]{Open: Open} }`, "has to be written as a web.Page literal"},
		{"closure", `var Page = web.Page[S]{Open: func(s *S, b *web.Browser, start web.Start) {}}`, "name a function here"},
		{"actions elsewhere", `var list []web.Action[S]
			var Page = web.Page[S]{Open: Open, Actions: list}`, "Actions has to be written as a literal"},
		{"name", `var n = "x"
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: n, Do: Do}}}`, "Name has to be a constant"},
		{"no name", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Do: Do}}}`, "the action has no Name"},
		{"no function", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a"}}}`, `the action "a" has no Do function`},
		{"twice", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Do: Do}, {Name: "a", Do: Do}}}`, `there are two actions called "a"`},
		{"keys", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", Keys: "a", Do: Do}}}`, "Keys, which only work with keydown"},
		{"no event", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", ID: "x", Do: Do}}}`, "an element but no event"},
		{"form and element", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "submit", ID: "x", Form: "y", Do: Do}}}`, "both ID and Form"},
		{"submit without a form", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "submit", ID: "x", Do: Do}}}`, "waits for submit, so it needs a Form"},
		{"native click", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", ID: "x", Native: true, Do: Do}}}`, "Native, which only works with submit"},
		{"optional without an element", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", Optional: true, Do: Do}}}`, "Optional, but no element that could be missing"},
		{"optional by a variable", `var o = true
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", ID: "x", Optional: o, Do: Do}}}`, "Optional has to be a constant"},
		{"native by a variable", `var n = true
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "submit", Form: "x", Native: n, Do: Do}}}`, "Native has to be a constant"},
		{"sent again after Back", `func Ask(s *S, b *web.Browser, e web.Event) { b.After("b", 1) }
			func Send(s *S, b *web.Browser, e web.Event) { send(b) }
			func send(b *web.Browser) { b.Put("c", "x", "", 1) }
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "input", ID: "x", Do: Ask}, {Name: "b", Do: Send}, {Name: "c", Do: Do}}}`, `page.go:13:64: the action "a" sends something when a field changes`},
		{"sent again by a condition", `func Ask(s *S, b *web.Browser, e web.Event) { b.Match("b", "print") }
			func Send(s *S, b *web.Browser, e web.Event) { b.Put("c", "x", "", 1000) }
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "input", ID: "x", Do: Ask}, {Name: "b", Do: Send}, {Name: "c", Do: Do}}}`, `the action "a" sends something when a field changes`},
		{"sent again by a size", `func Ask(s *S, b *web.Browser, e web.Event) { b.Measure("b", "x") }
			func Send(s *S, b *web.Browser, e web.Event) { b.Put("c", "x", "", 1000) }
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "input", ID: "x", Do: Ask}, {Name: "b", Do: Send}, {Name: "c", Do: Do}}}`, `the action "a" sends something when a field changes`},
		{"misspelled event", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "clik", Do: Do}}}`, `no browser has an event "clik". Is it "click"? If another script sends it, the action needs Custom: true`},
		{"event as an attribute", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "onKeyDown", Do: Do}}}`, `no browser has an event "onKeyDown". Is it "keydown"?`},
		{"event with a capital letter", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "Click", Do: Do}}}`, `Is it "click"?`},
		{"unknown event", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "shop:full", Do: Do}}}`, `no browser has an event "shop:full". If another`},
		{"short name for a key", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "keydown", Keys: "Enter Esc", Do: Do}}}`, `no key is called "Esc". Is it "Escape"?`},
		{"key in small letters", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "keydown", Keys: "arrowleft", Do: Do}}}`, `Is it "ArrowLeft"?`},
		{"code of a key", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "keydown", Keys: "KeyA", Do: Do}}}`, `no key is called "KeyA". Is it "a"?`},
		{"comma between keys", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "keydown", Keys: "Escape, Tab", Do: Do}}}`, `"Escape" has a comma behind it`},
		{"keys in another order", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "keydown", Keys: "Shift+Ctrl+s", Do: Do}}}`, `write "Ctrl+Shift+s" instead of "Shift+Ctrl+s"`},
		{"two keys let go", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "keyup", Keys: "Ctrl+s", Do: Do}}}`, `nobody lets go of two keys at once: use keydown`},
		{"native and prevented", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "submit", Form: "x", Native: true, Prevent: true, Do: Do}}}`, `has Native and Prevent`},
		{"prevented without an event", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Prevent: true, Do: Do}}}`, `has Prevent, but no event`},
		{"all clicks", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", Prevent: true, Do: Do}}}`, `switches off all links, boxes and buttons`},
		{"all keys", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "keydown", Prevent: true, Do: Do}}}`, `takes all keys away from the browser`},
		{"nothing to prevent", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "input", ID: "x", Prevent: true, Do: Do}}}`, `at "input", there is nothing that Prevent could stop: wait for "beforeinput"`},
		{"event of an element", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "toggle", Do: Do}}}`, `"toggle" only reaches the element itself, so the action needs its ID`},
		{"event of the window", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "popstate", ID: "x", Do: Do}}}`, `"popstate" only reaches the window`},
		{"before leaving", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "beforeunload", Do: Do}}}`, `AskBeforeLeaving says beforehand`},
		{"space for the space bar", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "keydown", Keys: " ", Do: Do}}}`, `The space bar is called Space`},
		{"links without a click", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "keydown", Links: true, Do: Do}}}`, `has Links, which only works with click`},
		{"links of nothing", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Links: true, Do: Do}}}`, `has Links, which only works with click`},
		{"links by a variable", `var l = true
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", Links: l, Do: Do}}}`, `Links has to be a constant`},
		{"links prevented", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", ID: "x", Links: true, Prevent: true, Do: Do}}}`, `has Links and Prevent. Links is enough`},
		{"links to nowhere", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", Links: true, Do: Do}}}`, `the action "a" has Links, and no code of the page looks at the Address`},
		{"new address without Back", `func Push(s *S, b *web.Browser, e web.Event) { b.PushAddress("?x") }
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", ID: "x", Do: Push}, {Name: "b", On: "hashchange", Do: Do}}}`, `page.go:10:62: after PushAddress, Back only changes the address. An action for "popstate"`},
		{"click on a form", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "click", Form: "x", Do: Do}}}`, "waits for click, which does not bring the fields of a form along"},
		{"unkeyed", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{"a", "", "", "", "", false, false, false, false, false, Do}}}`, "written with the names of its fields"},
		{"no variable", `var Other = web.Page[S]{Open: Open}`, "site has no variable Page"},
		{"unkeyed page", `var Page = web.Page[S]{Open, nil, nil, nil}`, "a page has to be written with the names of its fields"},
		{"Loading closure", `var Page = web.Page[S]{Open: Open, Loading: func(s *S, b *web.Browser, load web.Load) {}}`, "name a function here"},
		{"Do closure", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Do: func(s *S, b *web.Browser, e web.Event) {}}}}`, "name a function here"},
		{"action elsewhere", `var a web.Action[S]
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{a}}`, "an action has to be written as a literal"},
		{"no such action", `func Ask(s *S, b *web.Browser, e web.Event) { b.Fetch("b", "x", 1) }
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Do: Ask}}}`, `page.go:10:55: the page has no action "b"`},
		{"jobs elsewhere", `var list []web.Job
			var Page = web.Page[S]{Open: Open, Jobs: list}`, "Jobs has to be written as a literal"},
		{"job elsewhere", `var j = web.Job{Name: "a", Do: Job}
			var Page = web.Page[S]{Open: Open, Jobs: []web.Job{j}}`, "a job has to be written as a literal"},
		{"unkeyed job", `var Page = web.Page[S]{Open: Open, Jobs: []web.Job{{"a", Job}}}`, "written with the names of its fields"},
		{"job without a name", `var Page = web.Page[S]{Open: Open, Jobs: []web.Job{{Do: Job}}}`, "the job has no Name"},
		{"name of a job", `var n = "x"
			var Page = web.Page[S]{Open: Open, Jobs: []web.Job{{Name: n, Do: Job}}}`, "page.go:11:62: Name has to be a constant"},
		{"name for no file", `var Page = web.Page[S]{Open: Open, Jobs: []web.Job{{Name: "a/b", Do: Job}}}`, `page.go:10:59: the name of a job can have letters from a to z, digits, "-" and "_"`},
		{"job without a function", `var Page = web.Page[S]{Open: Open, Jobs: []web.Job{{Name: "a"}}}`, `the job "a" has no Do function`},
		{"job twice", `var Page = web.Page[S]{Open: Open, Jobs: []web.Job{{Name: "a", Do: Job}, {Name: "a", Do: Job}}}`, `there are two jobs called "a"`},
		{"job closure", `var Page = web.Page[S]{Open: Open, Jobs: []web.Job{{Name: "a", Do: func(input string, tell func(string)) (string, error) { return "", nil }}}}`, "name a function here"},
		{"no such job", `func Ask(s *S, b *web.Browser, e web.Event) { b.Work("a", "b", "") }
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Do: Ask}}, Jobs: []web.Job{{Name: "a", Do: Job}}}`, `page.go:10:59: the page has no job "b"`},
		{"no such action for a job", `func Ask(s *S, b *web.Browser, e web.Event) { b.Work("b", "a", "") }
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Do: Ask}}, Jobs: []web.Job{{Name: "a", Do: Job}}}`, `page.go:10:54: the page has no action "b"`},
		{"sent again by a job", `func Ask(s *S, b *web.Browser, e web.Event) { b.Work("b", "a", e.Value) }
			func Send(s *S, b *web.Browser, e web.Event) { b.Put("c", "x", "", 1000) }
			var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", On: "input", ID: "x", Do: Ask}, {Name: "b", Do: Send}, {Name: "c", Do: Do}}, Jobs: []web.Job{{Name: "a", Do: Job}}}`, `the action "a" sends something when a field changes`},
		{"code in a job", `func Wait(input string, tell func(string)) (string, error) { go tell("x"); return "", nil }
			var Page = web.Page[S]{Open: Open, Jobs: []web.Job{{Name: "a", Do: Wait}}}`, `page.go:10:62: page code can't use go`},
		{"state", `type T struct{ C chan int }
			func OpenT(t *T, b *web.Browser, start web.Start) {}
			var Page = web.Page[T]{Open: OpenT}`, "page code can't use chan int"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := build(module(t, "1.26", "page.go", start+c.page))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want %q", err, c.want)
			}
		})
	}
}

func TestBadModules(t *testing.T) {
	const page = "var Page = web.Page[S]{Open: Open}\n"
	for _, c := range []struct {
		name, version string
		files         []string
		want          string
	}{
		{"cgo", "1.26", []string{"page.go", start + page, "use.go", "package site\n\nimport _ \"site/c\"\n", "c/c.go", "package c\n\nimport \"C\"\n"}, "build constraints exclude all Go files"},
		{"syntax", "1.26", []string{"page.go", start + page + "func {"}, "syntax error"},
		{"no such package", "1.26", []string{"page.go", start + page, "use.go", "package site\n\nimport _ \"nothere\"\n"}, "nothere"},
		{"assembly", "1.26", []string{"page.go", start + page, "add.s", "", "add.go", "package site"}, "contains assembly"},
		{"type error", "1.26", []string{"page.go", start + page + "var x int = \"\""}, "cannot use"},
		{"letter for no name", "1.26", []string{"page.go", start + page + "type T struct{ ä, ⸯ int }"}, "page.go:11:20: page code can't use the name ⸯ"},
		{"import cycle", "1.26", []string{"page.go", strings.Replace(start, "import (", "", 1) + page, "a/a.go", "package a\nimport _ \"site/b\"", "b/b.go", "package b\nimport _ \"site/a\"", "c.go", "package site\nimport _ \"site/a\""}, "import cycle"},
		{"adapter path", "1.26", []string{"page.go", start + page + "//goweb:adapter ../x.js\n"}, "one .js file in this directory"},
		{"adapter missing", "1.26", []string{"page.go", start + page + "//goweb:adapter x.js\n"}, "x.js"},
		{"adapter without an end", "1.26", []string{"page.go", start + page + "//goweb:adapter x.js\n", "x.js", "//goweb:if a\nexport default 0;\n"}, "goweb:if and goweb:end don't match in x.js"},
		{"adapter without a start", "1.26", []string{"page.go", start + page + "//goweb:adapter x.js\n", "x.js", "//goweb:end\n//goweb:if a\nexport default 0;\n"}, "goweb:if and goweb:end don't match in x.js"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := build(module(t, c.version, c.files...))
			if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Errorf("got %v, want %q", err, c.want)
			}
		})
	}
}

// Before Go 1.22, all rounds of a loop shared its variables. That is still so in
// modules and files that ask for an older Go, or for none. Page code can't use a
// loop there if a function or a pointer keeps such a variable.
func TestOldLoops(t *testing.T) {
	const (
		counter  = "for i := 0; i < 3; i++ { keep(func() int { return i }) }"
		elements = "for _, v := range []int{1, 2} { keep(func() int { return v }) }"
		pointer  = "for _, v := range []T{{1}, {2}} { p := &v; keep(func() int { return p.N }) }"
		part     = "for v := (U{}); v.T.N < 2; v.T.N++ { p := &v.T; keep(func() int { return p.N }) }"
		method   = "for i, v := range []T{{1}, {2}} { v.Add(i) }"
		plain    = "for i, j := 0, 1; i < 3; i++ { i := i; keep(func() int { return i }); keep(nil); _ = j }"
		structs  = "for _, v := range []T{{1}, {2}} { v := v; keep(func() int { return v.N }) }"
	)
	for _, c := range []struct{ name, module, file, loop, want string }{
		{"new", "go 1.22\n", "", counter, ""},
		{"module", "go 1.21\n", "", counter, "old/old.go:4:12: page code can't use this loop: its file is for Go 1.21 or older, where all rounds share the variable i; give each round a copy (i := i), or ask for go 1.22"},
		{"module without a version", "", "", counter, "all rounds share the variable i"},
		{"file", "go 1.26\n", "//go:build go1.18\n", counter, "all rounds share the variable i"},
		{"new file in an old module", "go 1.18\n", "//go:build go1.22\n", counter, ""},
		{"any version", "go 1.26\n", "//go:build !go1.99 || go1.21\n", counter, ""},
		{"range", "go 1.21\n", "", elements, "all rounds share the variable v"},
		{"pointer", "go 1.21\n", "", pointer, "all rounds share the variable v"},
		{"pointer to a part", "go 1.21\n", "", part, "all rounds share the variable v"},
		{"method", "go 1.21\n", "", method, "all rounds share the variable v"},
		{"copies", "go 1.21\n", "", plain, ""},
		{"copies of structs", "go 1.21\n", "", structs, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := build(module(t, "1.26", "old/go.mod", "module old\n"+c.module, "old/old.go", c.file+`
package old

func F() { `+c.loop+` }

func keep(f func() int) { list = append(list, f) }

var list []func() int

type T struct{ N int }

func (t *T) Add(n int) { t.N += n }

type U struct{ T T }
`, "page.go", strings.Replace(start, "import", "import \"old\"\nimport", 1)+`
var Page = web.Page[S]{Open: F}

func F(s *S, b *web.Browser, start web.Start) { old.F() }
`))
			if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Errorf("got %v, want %q", err, c.want)
			}
		})
	}
}

// The reasons come in the order of the source, and a long list is cut short.
func TestErrors(t *testing.T) {
	many := strings.Repeat("	print()\n", 22)
	dir := module(t, "1.26", "page.go", start+"var Page = web.Page[S]{Open: Two}\nfunc Two(s *S, b *web.Browser, start web.Start) {\n"+many+"\tother()\n}\n", "other.go", "package site\n\nfunc other() { print() }\n")
	_, err := build(dir)
	lines := strings.Split(err.Error(), "\n")
	if len(lines) != 21 || !strings.HasPrefix(lines[0], "other.go:3:16: ") || !strings.HasPrefix(lines[1], "page.go:12:2: ") || lines[20] != "and 3 more" {
		t.Errorf("got %v", err)
	}
	if msg := (&Error{Msg: "no place"}).Error(); msg != "no place" {
		t.Errorf("got %q", msg)
	}
	// A symbolic link to the module changes nothing. macOS has one to its
	// directory for temporary files.
	link := filepath.Join(t.TempDir(), "link")
	if no := os.Symlink(dir, link); no != nil {
		t.Log("not tested here:", no)
	} else if _, linked := build(link); linked == nil || linked.Error() != err.Error() {
		t.Errorf("behind a link: got %v", linked)
	}
	prog, err := Load(dir, ".")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := prog.Page("nothere", "Page", Options{}); err == nil || err.Error() != "package nothere was not loaded" {
		t.Errorf("got %v", err)
	}
	if _, err := Load(filepath.Join(dir, "nothere"), "."); err == nil {
		t.Error("a directory that isn't there was loaded")
	}
}

// Large tables and many functions take a moment. With a time that grows with the
// square of their number, the table would take a minute.
func TestLargePages(t *testing.T) {
	var functions strings.Builder
	for i := range 1500 {
		fmt.Fprintf(&functions, "func f%d() { list[0] += %d; f%d() }\n", i, i, i+1)
	}
	for name, code := range map[string]string{
		"table":     "var list = []int{" + strings.Repeat("1, ", 30000) + "}\n\nfunc init() { list[0]++ }\n",
		"functions": "var list = []int{0}\n\nfunc init() { f0() }\n\n" + functions.String() + "func f1500() {}\n",
	} {
		prog, err := Load(module(t, "1.26", "page.go", start+"var Page = web.Page[S]{Open: Open}\n\n"+code), ".")
		if err != nil {
			t.Fatal(err)
		}
		began := time.Now()
		if _, err := prog.Page("site", "Page", Options{}); err != nil {
			t.Error(err)
		}
		if d := time.Since(began); d > 10*time.Second {
			t.Errorf("%s: translating it took %v", name, d)
		} else {
			t.Logf("%s: %v", name, d)
		}
	}
}

// Two packages that don't import each other may start in any order, so nothing
// may depend on it.
func TestStartUpOrder(t *testing.T) {
	const page = `package site

import (
	_ "site/a"
	_ "site/b"

	"` + WebPath + `"
)

type S struct{ N int }

func Open(s *S, b *web.Browser, start web.Start) {}

var Page = web.Page[S]{Open: Open}
`
	for _, c := range []struct{ name, shared, a, b, want string }{
		{"a variable", "var N = 1", "func init() { shared.N++ }", "func init() { shared.N *= 2 }", "can't use N in"},
		{"a map", `var table = map[string]string{"x": "none"}
			func Set(n string) { table["x"] = n }`, `func init() { shared.Set("a") }`, `func init() { shared.Set("b") }`, "can't use table in"},
		{"deleting", `var Table = map[string]string{"x": "none"}`, `func init() { delete(shared.Table, "x") }`, `var n = len(shared.Table)
			func init() { println(n) }`, "can't use Table in"},
		{"a slice", "var List = []int{0}", "func init() { shared.List[0] = 1 }", "func init() { shared.List[0] = 2 }", "can't use List in"},
		{"an array", "var List [2]int", "func init() { shared.List[0] = 1 }", "func init() { shared.List[0] = 2 }", "can't use List in"},
		{"a pointer", "type T struct{ N int }\nvar P = &T{}", "func init() { shared.P.N = 1 }", "func init() { shared.P.N = 2 }", "can't use P in"},
		{"a struct", "type T struct{ N int }\nvar V T", "func init() { shared.V.N = 1 }", "func init() { shared.V.N = 2 }", "can't use V in"},
		{"a method", "type T struct{ n int }\nfunc (t *T) Set(n int) { t.n = n }\nvar V T", "func init() { shared.V.Set(1) }", "func init() { shared.V.Set(2) }", "can't use V in"},
		{"copy", "var List = []int{0}", "func init() { copy(shared.List, []int{1}) }", "func init() { copy(shared.List, []int{2}) }", "can't use List in"},
		{"append", "type T struct{ List []int }\nvar V T", "func init() { v := &shared.V; v.List = append(v.List, 1) }", "func init() { v := &shared.V; v.List = append(v.List, 2) }", "can't use V in"},
		{"the first counts", `var Name = ""
			func Set(n string) { if Name == "" { Name = n } }`, `func init() { shared.Set("a") }`, `func init() { shared.Set("b") }`, "can't use Name in"},
		{"a map of functions", "var Do = map[string]func() int{}", `func init() { shared.Do["x"] = func() int { return 1 } }`, `func init() { shared.Do["x"] = func() int { return 2 } }`, "can't use Do in"},
		{"JSON", "type T struct{ N int }\nvar V T", `func init() { json.Unmarshal([]byte("{}"), &shared.V) }`, "var n = shared.V.N\nfunc init() { println(n) }", "can't use V in"},
		{"only one changes it", "var Table = map[string]int{}", `func init() { shared.Table["x"] = 1 }`, `var n = shared.Table["x"]
			func init() { println(n) }`, "can't use Table in"},
		{"two names", `type T struct{ N int }
			var P = &T{}
			var Q = P`, "func init() { shared.P.N = 1 }", "var n = shared.Q.N", "can't use P in the start-up code of both"},
		{"two names from elsewhere", "type T struct{ N int }\nvar P, Q = &T{}, &T{}", `import _ "site/extra"
			func init() { shared.P.N = 1 }`, `import _ "site/extra"
			var n = shared.Q.N`, "can't use P in the start-up code of site/a and Q in that of site/b"},
		{"a counter", `func counter() func() int { n := 0; return func() int { n++; return n } }
			var Next = counter()`, "var n = shared.Next()", "var n = shared.Next()", "can't use Next in"},
		{"a function without a name", `var table = map[string]int{}
			var Set = func(n int) { table["x"] = n }`, "func init() { shared.Set(1) }", "func init() { shared.Set(2) }", "can't use table in"},
		{"a named function as a value", `var table = map[string]int{}
			func set(n int) { table["x"] = n }
			var Do = set`, "func init() { shared.Do(1) }", "func init() { shared.Do(2) }", "can't use table in"},
		{"a function that only one can change", `var Do = func() int { return 1 }`, "func init() { shared.Do = func() int { return 2 } }", "var n = shared.Do()", "can't use Do in"},
		{"a name of its own", "type T struct{ N int }\nvar P, Q = &T{}, &T{}", `import "site/extra"
			func init() { extra.Mine.N = 1 }`, "var n = shared.P.N", "can't use P in"},

		{"only reading", `var Table = map[string]int{}
			func init() { Table["x"] = 1 }`, `var n = shared.Table["x"]
			func init() { println(n) }`, `var n = shared.Table["x"]
			func init() { println(n) }`, ""},
		{"a value that nobody uses", "var Table = map[string]int{}", `func init() { shared.Table["x"] = 1 }`, `var n = shared.Table["x"]`, ""},
		{"a map each", "var N = 1", `var table = map[string]int{}
			func init() { table["x"] = shared.N }`, `var table = map[string]int{}
			func init() { table["x"] = shared.N }`, ""},
		{"an import says it", "var N = 1", "import _ \"site/b\"\nfunc init() { shared.N++ }", "func init() { shared.N *= 2 }", ""},
		{"an error", `var Bad = errors.New("bad")`, `var bad = shared.Bad; var list []int; func init() { list = append(list, 1); list[0]++ }`, "var bad = shared.Bad", ""},
		{"a function without a state", `var Twice = func(n int) int { for i := 0; i < 1; i++ { n *= 2 }; return n }`, `var n = func() int { n := 0; add := func() { n++ }; add(); m := shared.Twice(1); return n + m }()`, "var n = shared.Twice(2)", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			source := func(name, code string) string {
				head := "package " + name + "\n"
				for path, use := range map[string]string{"site/shared": "shared.", "encoding/json": "json.", "errors": "errors."} {
					if strings.Contains(code, use) {
						head += "import \"" + path + "\"\n"
					}
				}
				return head + code
			}
			_, err := build(module(t, "1.26",
				"page.go", page,
				"shared/shared.go", source("shared", c.shared),
				"extra/extra.go", source("extra", map[bool]string{true: "var Mine = shared.P\nfunc init() { shared.Q = shared.P }"}[strings.Contains(c.a, "extra")]),
				"a/a.go", source("a", c.a),
				"b/b.go", source("b", c.b),
			))
			switch {
			case c.want == "" && err != nil:
				t.Errorf("got %v", err)
			case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "the order is not certain")):
				t.Errorf("got %v, want %q", err, c.want)
			}
		})
	}
}

// The start-up code of two packages can lead from one to the other and back. A page
// is refused each time then, and not only now and then.
func TestStartUpOrderAgain(t *testing.T) {
	prog, err := Load(module(t, "1.26",
		"page.go", `package site

import (
	_ "site/a"
	_ "site/b"

	"`+WebPath+`"
)

type S struct{}

func Open(s *S, b *web.Browser, start web.Start) {}

var Page = web.Page[S]{Open: Open}
`,
		"shared/shared.go", "package shared\n\ntype T struct{ N int }\n\nvar P = &T{}\n",
		"extra/extra.go", `package extra

import "site/shared"

type Namer interface{ Name() string }

func Call(n Namer) string { return n.Name() }

type own struct{}

func (own) Name() string { return "own" }

var Mine = shared.P

var name = Call(own{})
`,
		"a/a.go", `package a

import "site/extra"

type own struct{}

func (own) Name() string { return name }

var name = "a"

func init() {
	name += extra.Call(own{})
	extra.Mine.N = 1
}
`,
		"b/b.go", "package b\n\nimport \"site/shared\"\n\nfunc init() { println(shared.P.N) }\n",
	), ".")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 30 {
		if _, err := prog.Page("site", "Page", Options{}); err == nil || !strings.Contains(err.Error(), "can't use P in the start-up code of both site/a and site/b") {
			t.Fatalf("the %dth time, got %v", i+1, err)
		}
	}
}

// Package pages has to know which forms the browser must not send itself.
func TestForms(t *testing.T) {
	out, err := build(module(t, "1.26", "page.go", `package site

import "`+WebPath+`"

type S struct{}

func Do(s *S, b *web.Browser, e web.Event)       {}
func Open(s *S, b *web.Browser, start web.Start) {}

var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{
	{Name: "a", On: "submit", Form: "ours", Do: Do},
	{Name: "b", On: "submit", Form: "both", Native: true, Do: Do},
	{Name: "c", On: "input", Form: "ours", Do: Do},
	{Name: "d", On: "submit", Form: "search", Do: Do},
}}
`))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"ours", "search"}; !slices.Equal(out.Forms, want) {
		t.Errorf("forms: %q, want %q", out.Forms, want)
	}
}

// A page only gets the parts of the browser adapter that it uses.
func TestAdapterParts(t *testing.T) {
	const page = `package site

import (
	"` + WebPath + `"
	"` + WebPath + `/canvas"
)

type S struct{ N int }

var _ canvas.Drawing

func Do(s *S, b *web.Browser, e web.Event) { s.N++ }

func Job(input string, tell func(string)) (string, error) { return input, nil }

func read(s *S, start web.Start) { s.N = len(start.Saved) }

func Open(s *S, b *web.Browser, start web.Start) { `
	action := func(fields ...string) string {
		list := ""
		for i, more := range fields {
			list += `{Name: "` + string(rune('a'+i)) + `", Do: Do` + more + `}, `
		}
		return `, Actions: []web.Action[S]{` + list + `}`
	}
	marks := map[string]string{
		"requests":  "const request = ",
		"JSON":      "application/json",
		"fields":    "URLSearchParams",
		"timers":    "after: (e)",
		"canceling": "cancel: (e)",
		"storing":   "localStorage.setItem(config.key",
		"stored":    "localStorage.getItem(config.key",
		"elements":  "document.createElement(e.Name)",
		"focus":     ".focus(e.how)",
		"staying":   "e.how = { preventScroll",
		"values":    "value: (e)",
		"form":      "new FormData(form",
		"clicks":    `t.closest?.("[value]")`,
		"keys":      "keyCode == 229",
		"filled":    `"pageshow"`,
		"addresses": "document.baseURI",
		"storage":   "e.newValue",
		"sight":     "document.visibilityState",
		"modules":   "import(url)",
		"sending":   "send: (e)",
		"files":     "URL.createObjectURL",
		"reading":   "read: (e)",
		"headers":   "new Map(r.headers)",
		"address":   "x.Address = near(r.url)",
		"leading":   "open: (e)",
		"cookies":   "cookie: (e)",
		"gone":      "if (gone && ",
		"leaving":   "leaving.forEach((f) => f());",
		"asking":    `"beforeunload"`,
		"matching":  "matchMedia(",
		"measuring": "measure: (e)",
		"inside":    "x.Target = ",
		"places":    "const where = ",
		"held":      "Shift: !!e.shiftKey",
		"buttons":   "x.Buttons = ",
		"prevent":   "if (is & 8) {",
		"together":  `getModifierState("AltGraph")`,
		"itself":    "const forms = new Map()",
		"dragging":  "let dragged = ",
		"dropping":  "const takes = ",
		"pasting":   "plainText(e.clipboardData)",
		"plain":     "const plainText = ",
		"turning":   "e.deltaMode",
		"toggling":  "e.newState",
		"closing":   "t.returnValue",
		"written":   "t.innerText",
		"pulling":   "setPointerCapture",
		"sizes":     "new ResizeObserver",
		"scrolling": "const passive = ",
		"changing":  "const change = ",
		"settling":  "const settle = ",
		"back":      "history.back()",
		"jumping":   ".scrollIntoView(",
		"links":     "if (is & 16) {",
		"answers":   "const answers = ",
		"path":      "const path = ",
		"opened":    "Address: path(location), Site:",
		"now":       "x.Address = path(location)",
		"entries":   "e.state?.turbo",
		"moved":     "shared.moved = ",
		"policy":    "createHTML",
		"HTML":      "insertAdjacentHTML",
		"trust":     "x.HTML = near(r.url)",
		"removing":  "remove: (e)",
		"ordering":  "to.moveBefore",
		"keeping":   "const keeping = ",
		"seeing":    "new IntersectionObserver",
		"copying":   "clipboardData.setData(",
		"streaming": "stream: (e)",
		"pieces":    "const parts = ",
		"hearing":   `"text/event-stream"`,
		"news":      "const news = ",
		"same":      "const same = ",
		"moving":    "requestAnimationFrame((ms)",
		"drawing":   `"canvas.draw": (e)`,
		"pens":      `"canvas.add": (e)`,
		"filing":    `"canvas.file": (e)`,
		"texts":     `"canvas.measure": (e)`,
		"fonts":     "document.fonts.ready",
		"pictures":  "const picture = ",
		"pixels":    "new ImageData(",
		"working":   "work: (e)",
		"reason":    "const status = ",
	}
	for _, c := range []struct{ name, open, actions, want string }{
		{"nothing", ``, ``, ``},
		{"text", `b.SetText("x", start.Data+start.Visit); s.N = start.Time`, ``, ``},
		{"events", ``, action(`, On: "focusin", ID: "x"`), ``},
		{"value", `b.SetValue("x", "y")`, ``, `values`},
		{"focus", `b.Focus("x")`, ``, `focus`},
		{"add", `b.Add("x", "li", "y")`, ``, `elements`},
		{"empty", `b.Empty("x")`, ``, `elements`},
		{"save", `b.Save("x")`, ``, `storing gone leaving`},
		{"forget", `b.Forget()`, ``, `storing gone leaving`},
		{"saved", `s.N = len(start.Saved)`, ``, `stored`},
		{"blocked", `if start.Blocked { s.N++ }`, ``, `stored`},
		{"passed on", `read(s, start)`, ``, `stored path opened`},
		{"copied", `x := start; s.N = len(x.Saved)`, ``, `stored path opened`},
		{"fetch", `b.Fetch("a", "x", 1000)`, action(``), `requests addresses`},
		{"refetch", `b.Refetch("a", "x", 1000)`, action(``), `requests addresses`},
		{"put", `b.Put("a", "x", "", 1000)`, action(``), `requests addresses JSON gone leaving`},
		{"post", `b.Post("a", "x", "", 1000)`, action(``), `requests addresses JSON gone leaving`},
		{"post a form", `b.PostForm("a", "x", web.Form{}, 1000)`, action(``), `requests addresses fields gone leaving`},
		{"after", `b.After("a", 1000)`, action(``), `timers`},
		{"cancel", `b.Cancel("a")`, action(``), `canceling`},
		{"method value", `f := b.Focus; f("x")`, ``, `focus`},
		{"method expression", `(*web.Browser).Focus(b, "x")`, ``, `focus`},
		{"constant", `const op = "fo" + "cus"; b.Do(web.Effect{Op: op, ID: "x"})`, ``, `focus`},
		{"unknown", `b.Do(web.Effect{Op: start.Data})`, ``, `requests addresses JSON fields timers canceling storing elements focus values sending reading leading cookies gone leaving asking matching measuring changing settling back jumping moved sizes staying HTML policy removing ordering keeping seeing copying streaming pieces hearing news same moving working files reason`},
		{"any effect", `f := b.Do; f(web.Effect{Op: "focus"})`, ``, `requests addresses JSON fields timers canceling storing elements focus values sending reading leading cookies gone leaving asking matching measuring changing settling back jumping moved sizes staying HTML policy removing ordering keeping seeing copying streaming pieces hearing news same moving working files reason`},
		{"send", `b.Send(web.Request{Action: "a"})`, action(``), `requests addresses JSON fields sending gone leaving`},
		{"send a file", `var e web.Event; b.Send(web.Request{Action: "a", Files: e.Files})`, action(``), `requests addresses JSON fields sending files gone leaving`},
		{"read a file", `var e web.Event; b.ReadText("a", e.Files[0])`, action(``), `reading files`},
		{"headers", `var e web.Event; s.N = len(e.Header); b.Fetch("a", "x", 1000)`, action(``), `requests addresses headers`},
		{"address", `var e web.Event; s.N = len(e.Address); b.Fetch("a", "x", 1000)`, action(``), `requests addresses address`},
		{"open a page", `b.OpenPage("x")`, ``, `addresses leading`},
		{"open a website", `b.OpenWebsite("x")`, ``, `addresses leading`},
		{"cookie", `b.SetCookie("a", "x", 1)`, ``, `cookies gone leaving`},
		{"push", `b.PushAddress("?x")`, action(`, On: "popstate"`), `addresses changing settling sizes moved entries`},
		{"replace", `b.ReplaceAddress("?x")`, ``, `addresses changing moved`},
		{"back", `b.GoBack()`, ``, `back`},
		{"to a place", `b.ScrollTo("x")`, ``, `jumping`},
		{"reveal", `b.Reveal("x")`, ``, `jumping`},
		{"focus and to a place", `b.Focus("x"); b.ScrollTo("y")`, ``, `focus staying jumping`},
		{"opening address", `s.N = len(start.Address)`, ``, `path opened`},
		{"website", `s.N = len(start.Site)`, ``, `path opened`},
		{"address after Back", `var e web.Event; s.N = len(e.Address)`, action(`, On: "popstate"`), `path now entries`},
		{"address of a place", `var e web.Event; s.N = len(e.Address)`, action(`, On: "hashchange"`), `path now`},
		{"Back", ``, action(`, On: "popstate"`), `entries`},
		{"answering links", `var e web.Event; s.N = len(e.Address)`, action(`, On: "click", Links: true`), `path links answers clicks itself`},
		{"answering links in one of two", `var e web.Event; s.N = len(e.Address)`, action(`, On: "click", ID: "x", Links: true`, `, On: "scroll"`), `path links answers clicks itself`},
		{"HTML", `var e web.Event; b.SetHTML("x", e)`, ``, `HTML policy keeping`},
		{"HTML of a reply", `var e web.Event; b.AddHTML("x", e); b.Fetch("a", "x", 1000)`, action(``), `HTML policy keeping trust requests addresses`},
		{"remove", `b.Remove("x")`, ``, `removing`},
		{"move before", `b.MoveBefore("x", "y")`, ``, `ordering keeping`},
		{"visible", `b.WhenVisible("a", "x")`, action(``), `seeing same`},
		{"hidden", `b.WhenHidden("a", "x")`, action(``), `seeing same`},
		{"copy", `b.Copy("a", "x")`, action(``), `copying keeping`},
		{"stream", `b.Stream(web.Request{Action: "a"})`, action(``), `requests addresses JSON fields sending streaming pieces`},
		{"listen", `b.Listen("a", "x")`, action(``), `addresses hearing news pieces same`},
		{"listen always", `b.ListenAlways("a", "x")`, action(``), `addresses hearing news pieces same`},
		{"form", ``, action(`, On: "submit", Form: "x"`), `form`},
		{"input", ``, action(`, On: "input", ID: "x"`), `filled written`},
		{"ask", `b.AskBeforeLeaving(true)`, ``, `asking`},
		{"match", `b.Match("a", "print")`, action(``), `matching`},
		{"measure", `b.Measure("a", "x")`, action(``), `measuring`},
		{"inside", `var e web.Event; s.N = len(e.Target)`, action(``), `inside`},
		{"place", `var e web.Event; s.N = e.Y`, action(``), `places`},
		{"size", `var e web.Event; s.N = e.Width`, action(``), `places`},
		{"held", `var e web.Event; if e.Alt { s.N++ }`, action(``), `held`},
		{"buttons", `var e web.Event; s.N = e.Buttons`, action(``), `buttons`},
		{"native", ``, action(`, On: "submit", Form: "x", Native: true`), `form itself`},
		{"prevent", ``, action(`, On: "contextmenu", Prevent: true`), `prevent`},
		{"prevent one of two", ``, action(`, On: "contextmenu", Prevent: true`, `, On: "scroll"`), `prevent`},
		{"all keys of an element", ``, action(`, On: "keydown", ID: "x", Prevent: true`), `keys prevent`},
		{"some keys", ``, action(`, On: "keydown", Keys: "Tab", Prevent: true`), `keys prevent`},
		{"link", ``, action(`, On: "click", ID: "x", Prevent: true`), `clicks prevent itself answers`},
		{"together", ``, action(`, On: "keydown", Keys: "Enter Ctrl++"`), `keys together`},
		{"together in one of two", ``, action(`, On: "keydown", Keys: "Ctrl+s"`, `, On: "keydown", Keys: "Escape"`), `keys together`},
		{"plus", ``, action(`, On: "keydown", Keys: "a +"`), `keys`},
		{"plus let go", ``, action(`, On: "keyup", Keys: "+"`), `keys`},
		{"custom", ``, action(`, On: "shop:full", Custom: true, Prevent: true`), `prevent`},
		{"drag", ``, action(`, On: "dragstart", ID: "x"`), `dragging plain`},
		{"drop", ``, action(`, On: "drop", ID: "x"`), `dragging dropping plain`},
		{"drag in one of two", ``, action(`, On: "dragstart", ID: "x"`, `, On: "scroll"`), `dragging plain`},
		{"paste", ``, action(`, On: "paste"`), `pasting plain`},
		{"wheel", ``, action(`, On: "wheel"`), `turning scrolling`},
		{"finger", ``, action(`, On: "touchmove"`), `scrolling`},
		{"toggle", ``, action(`, On: "toggle", ID: "x"`), `toggling`},
		{"close", ``, action(`, On: "close", ID: "x"`), `closing`},
		{"left", ``, action(`, On: "focusout", ID: "x"`), `written`},
		{"lost", ``, action(`, On: "blur", ID: "x"`, `, On: "scroll"`), `written`},
		{"left in a form", ``, action(`, On: "focusout", Form: "x"`), `form`},
		{"pull", ``, action(`, On: "pointermove", ID: "x"`), `pulling`},
		{"resize", ``, action(`, On: "resize", ID: "x"`), `sizes`},
		{"change", ``, action(`, On: "change", Form: "x"`), `form filled`},
		{"click", ``, action(`, On: "click", ID: "x"`), `clicks`},
		{"keydown", ``, action(`, On: "keydown", ID: "x", Keys: "Enter"`), `keys`},
		{"storage", ``, action(`, On: "storage"`), `storage`},
		{"visibility", ``, action(`, On: "visibilitychange"`), `sight`},
		{"next frame", `b.NextFrame("a")`, action(``), `moving`},
		{"draw", `var d canvas.Drawing; d.FillRect(0, 0, 1, 1); canvas.Draw(b, "x", d)`, ``, `drawing matching sizes`},
		{"add a drawing", `var d canvas.Drawing; d.Font("9px serif"); d.FillText("a", 0, 0); canvas.Add(b, "x", d)`, ``, `drawing matching sizes fonts pens`},
		{"draw a picture", `var d canvas.Drawing; d.DrawImage("x", 0, 0, 0, 0); canvas.Draw(b, "x", d)`, ``, `drawing matching sizes pictures`},
		{"draw a pattern", `var d canvas.Drawing; d.FillPattern("x"); canvas.Draw(b, "x", d)`, ``, `drawing matching sizes pictures`},
		{"draw a gradient", `var d canvas.Drawing; d.FillGradient(canvas.LinearGradient(0, 0, 1, 1)); canvas.Draw(b, "x", d)`, ``, `drawing matching sizes`},
		{"draw pixels", `var d canvas.Drawing; d.Pixels(0, 0, 1, 1, 1, []uint32{0}); canvas.Draw(b, "x", d)`, ``, `drawing matching sizes pixels`},
		{"draw in place", `var d canvas.Drawing; d.SetTransform(1, 0, 0, 1, 0, 0); canvas.Draw(b, "x", d)`, ``, `drawing matching sizes`},
		{"file of a canvas", `canvas.File(b, "a", "x", "x.png", 0)`, action(``), `drawing matching sizes filing`},
		{"file of a canvas to send", `var e web.Event; canvas.File(b, "a", "x", "x.png", 0); b.Send(web.Request{Action: "a", Files: e.Files})`, action(``), `drawing matching sizes filing files requests addresses JSON fields sending gone leaving`},
		{"work", `b.Work("a", "j", "")`, action(``) + `, Jobs: []web.Job{{Name: "j", Do: Job}}`, `addresses working files reason`},
		{"a job that nobody asks for", ``, `, Jobs: []web.Job{{Name: "j", Do: Job}}`, ``},
		{"width of a text", `canvas.MeasureText(b, "a", "x", "9px serif", "text")`, action(``), `drawing matching sizes texts`},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := build(module(t, "1.26", "page.go", page+c.open+" }\n\nvar Page = web.Page[S]{Open: Open"+c.actions+"}\n"))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for name, mark := range marks {
				if strings.Contains(out.Modules[0].Code, mark) {
					got = append(got, name)
				}
			}
			want := strings.Fields(c.want)
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got the parts %v, want %v", got, want)
			}
			files := []string{"web.js"}
			if strings.Contains(c.want, "drawing") {
				files = append(files, "canvas/canvas.js")
			}
			if names := missingNames(t, out.Modules[0].Code, files...); names != nil {
				t.Errorf("the page has code that uses %v, and not what these are", names)
			}
		})
	}
}

// missingNames returns what an adapter declares for all of its code, and what the code of a
// page uses without having it. A page only has the parts between //goweb:if and //goweb:end
// that it needs, so a condition there can leave out a name that another part uses. Nobody
// would see that before the page stops.
func missingNames(t *testing.T, code string, files ...string) []string {
	t.Helper()
	declares := regexp.MustCompile(`(?m)^\t(?:const|let) (\w+|\{[^}]*\})`)
	word := regexp.MustCompile(`\w+`)
	words := jsWords(code)
	declared, used := map[string]bool{}, map[string]bool{}
	before, end := "", 0 // the last word, and where a list of new names ends
	for i, x := range words {
		if i >= end && (x == "(" || x == "{" && (before == "const" || before == "let")) {
			n, depth := i, 0
			for ; n < len(words); n++ {
				if words[n] == "(" || words[n] == "{" {
					depth++
				} else if words[n] == ")" || words[n] == "}" {
					if depth--; depth == 0 {
						break
					}
				}
			}
			if x == "{" || slices.Equal(words[min(n+1, len(words)):min(n+3, len(words))], []string{"=", ">"}) {
				end = n
			}
		}
		switch {
		case !word.MatchString(x):
		case i < end || before == "const" || before == "let" || slices.Equal(words[i+1:min(i+3, len(words))], []string{"=", ">"}):
			declared[x] = true
		case before != ".":
			used[x] = true
		}
		before = x
	}
	var names []string
	for _, file := range files {
		text, err := os.ReadFile("../web/" + file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range declares.FindAllStringSubmatch(string(text), -1) {
			for _, name := range word.FindAllString(m[1], -1) {
				if used[name] && !declared[name] && !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
		}
	}
	return names
}

// jsWords returns the words and signs of JavaScript code, without its texts, regular
// expressions and names of properties.
func jsWords(code string) []string {
	var words []string
	last := func() string {
		if len(words) == 0 {
			return ""
		}
		return words[len(words)-1]
	}
	var templates []int // how many brackets are open in each ${
	word := regexp.MustCompile(`^[\w$]+`)
	text := func(i int) int { // to the end of a template, or of its next ${
		for ; code[i] != '`'; i++ {
			if code[i] == '\\' {
				i++
			} else if code[i] == '$' && code[i+1] == '{' {
				templates = append(templates, 0)
				words = append(words, "(")
				return i + 2
			}
		}
		words = append(words, `""`)
		return i + 1
	}
	for i := 0; i < len(code); {
		c := code[i]
		switch {
		case c == '`':
			i = text(i + 1)
		case c == '"' || c == '\'' || c == '/' && (last() == "return" || strings.Contains("(,=:[!&|?{};>", last())):
			inClass := false
			for i++; code[i] != c || inClass; i++ {
				switch code[i] {
				case '\\':
					i++
				case '[':
					inClass = c == '/'
				case ']':
					inClass = false
				}
			}
			words = append(words, `""`)
			i++
		case word.MatchString(code[i:]):
			w := word.FindString(code[i:])
			words = append(words, w)
			i += len(w)
		case strings.HasPrefix(code[i:], "..."):
			words = append(words, "...")
			i += 3
		case c == ' ' || c == '\n' || c == '\t':
			i++
		default:
			if n := len(templates); n > 0 && c == '{' {
				templates[n-1]++
			} else if n > 0 && c == '}' {
				if templates[n-1]--; templates[n-1] < 0 {
					templates = templates[:n-1]
					i = text(i + 1)
					continue
				}
			}
			if c == ':' && len(words) > 1 && strings.Contains("{,", words[len(words)-2]) {
				words = words[:len(words)-1] // the name of a property
			}
			words = append(words, string(c))
			i++
		}
	}
	return words
}

// If the code for the Back button doesn't come, the browser loads the page again. Only pages whose code can come
// later have what that needs.
func TestLateBack(t *testing.T) {
	for _, c := range []struct {
		on   string
		mode Mode
		want bool
	}{{"popstate", Divided, true}, {"popstate", Bundle, false}, {"storage", Divided, false}} {
		prog, err := Load(module(t, "1.26",
			"more/more.go", strings.Replace(start, "package site", "package more", 1),
			"page.go", "package site\n\nimport (\n\t\"site/more\"\n\n\t\""+WebPath+"\"\n)\n\nvar Page = web.Page[more.S]{Open: more.Open, Actions: []web.Action[more.S]{{Name: \"a\", On: \""+c.on+"\", Do: more.Do}}}\n"), ".")
		if err != nil {
			t.Fatal(err)
		}
		out, err := prog.Page("site", "Page", Options{Mode: c.mode})
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(out.Modules[0].Code, "const forms = new Map()"); got != c.want {
			t.Errorf("%s, with mode %d: the part is there: %v, want %v", c.on, c.mode, got, c.want)
		}
	}
}

// The events of a page only have the fields that its code can look at.
func TestEventFields(t *testing.T) {
	const page = `package site

import (
	"encoding/json"
	"fmt"

	"` + WebPath + `"
)

type S struct {
	N     int
	Text  string
	Last  web.Event
	Whole any
}

type mine web.Event

type more struct {
	*web.Event
	Count int
}

type visit struct{ Last web.Event }

func text(e web.Event) string {
	data, _ := json.Marshal(e)
	return string(data)
}

func show(x any) string { return fmt.Sprint(x) }

func Open(s *S, b *web.Browser, start web.Start) {}

var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Do: Do}}}

func Do(s *S, b *web.Browser, e web.Event) { `
	const all = "Name ID Target Value Num OK Restored X Y Width Height Buttons Ctrl Shift Alt Files Status Header Address Body HTML Part Time"
	for _, c := range []struct{ name, do, want string }{
		{"nothing", `s.N++`, ""},
		{"one", `s.N += e.Num`, "Num"},
		{"pointer", `p := &e; s.N += p.Status`, "Status"},
		{"written", `e.Num = 5`, "Num"},
		{"function", `f := func(e *web.Event) int { return e.Time }; s.N = f(&e)`, "Time"},
		{"form", `s.N = len(e.Form())`, "Value"},
		{"kept", `s.Last = e`, ""},
		{"kept and used", `s.Last = e; s.N = len(s.Last.Files)`, "Files"},
		{"converted", `m := mine(e); s.Text = m.Body`, "Body"},
		{"without a name", `m := struct{ web.Event }{e}; s.Text = m.ID`, "ID"},
		{"part of another", `m := more{&e, 1}; s.N = m.Count + len(m.Address)`, "Address"},
		{"JSON", `s.Text = text(e)`, all},
		{"JSON of another type", `data, _ := json.Marshal(visit{e}); b.Save(string(data))`, all},
		{"JSON of a list", `data, _ := json.Marshal([]web.Event{e}); s.Text = string(data)`, all},
		{"printed", `s.Text = show(e)`, all},
		{"interface", `s.Whole = e`, all},
		{"pointer in an interface", `s.Whole = &more{&e, 1}`, all},
		{"another type in an interface", `s.Whole = s.N; s.N = e.Num`, "Num"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := module(t, "1.26", "page.go", page+c.do+" }\n")
			out, err := build(dir)
			if err != nil {
				t.Fatal(err)
			}
			got := regexp.MustCompile(`event:\(\)=>\(\{(.*?)\}\),`).FindStringSubmatch(out.Modules[0].Code)
			if got == nil {
				t.Fatal("no empty event in the page")
			}
			var names []string
			for _, field := range strings.Split(got[1], ",") {
				name, _, _ := strings.Cut(field, ":")
				names = append(names, name)
			}
			if have := strings.Join(names, " "); have != c.want {
				t.Errorf("events have the fields %q, want %q", have, c.want)
			}
		})
	}
}

// Lines go to the console where the code writes them, so that the browser shows this place.
// Only a page that may leave a line without an end collects them first. And only a page that
// needs it gets the code for methods with the name Format, and for printing everything that a
// method may panic with.
func TestPrinting(t *testing.T) {
	const page = `package site

import (
	"fmt"

	"` + WebPath + `"
)

type S struct {
	N    int
	Any  any
	List []int
}

type T struct{ N int }

func (t T) String() string { return "T" }

var _ fmt.Stringer = T{}

var Page = web.Page[S]{Open: Open}

`
	marks := map[string]string{
		"line":    "console.log(",
		"collect": `lastIndexOf("\n")`,
		"format":  `"Format"`,
		"methods": `"String"`,
		"parts":   "$parts",
	}
	for _, c := range []struct{ name, open, rest, want string }{
		{"println", `println(s.N)`, ``, `line`},
		{"fmt.Println", `fmt.Println("n", s.N)`, ``, `line`},
		{"whole lines", `fmt.Printf("%d\n", s.N); fmt.Println(); println()`, ``, `line`},
		{"half a line", `fmt.Printf("%d, ", s.N); println()`, ``, `line collect`},
		{"too many values", `fmt.Printf("%d\n", s.N, 1); println()`, ``, `line collect methods parts`},
		{"a verb that is no verb", `fmt.Printf("100%\n"); println()`, ``, `line collect methods parts`},
		{"Print", `fmt.Print(s.N, "\n")`, ``, `line collect`},
		{"a format in a variable", `format := "%d\n"; fmt.Printf(format, s.N)`, ``, `line collect methods parts`},
		{"a function as a value", `print := fmt.Print; print("x\n")`, ``, `line collect methods parts`},
		{"in another function", `fmt.Println(s.N)`, `func f() { fmt.Print("x") }`, `line collect`},
		{"known methods", `fmt.Println(T{s.N})`, ``, `line methods`},
		{"any value", `fmt.Println(s.Any)`, ``, `line methods parts`},
		{"any value and a type with String", `s.Any = T{1}; fmt.Println(s.Any)`, ``, `line methods parts`},
		{"a method Format", `fmt.Println(s.Any)`, `func (s *S) Format(f fmt.State, verb rune) {}`, `line format methods parts`},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := build(module(t, "1.26", "page.go", page+"func Open(s *S, b *web.Browser, start web.Start) { "+c.open+" }\n\n"+c.rest+"\n"))
			if err != nil {
				t.Fatal(err)
			}
			code := ""
			for _, m := range out.Modules {
				code += m.Code
			}
			var got []string
			for name, mark := range marks {
				if strings.Contains(code, mark) {
					got = append(got, name)
				}
			}
			want := strings.Fields(c.want)
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Errorf("got the parts %v, want %v", got, want)
			}
			if n := strings.Count(code, marks["line"]); n > 2 && slices.Contains(want, "collect") { // $out has two
				t.Errorf("%d places write to the console, so a line can come before one that has no end yet", n)
			}
		})
	}
}

// Each text in the code leads to its line of Go. When only the lines move, the
// code stays the same, so that browsers don't have to download it again.
func TestLines(t *testing.T) {
	const page = `package site

import "` + WebPath + `"

type S struct{ N int }

var first = words("A1")

func init() {
	if first == "B1" {
		return
	}
	first += words("B2")
}

func words(s string) string { return s + "C1" }

func (s *S) Say(b *web.Browser) {
	b.SetText("D1",
		"D2"+
			words("D3"))
	func() {
		b.SetText("E1", first)
	}()
}

func Open(s *S, b *web.Browser, start web.Start) {
	for i := range 3 {
		if i > 1 && words("F1") == "" {
			s.Say(b)
		} else if words("F2") == "x" {
			s.N = len("F3"[i:])
		}
		switch words("F4") {
		case words("F5"),
			words("F6"):
			s.N++
		}
	}
}

func Do(s *S, b *web.Browser, e web.Event) {}

var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Do: Do}}}
`
	names := map[string]string{"A": "site.init", "B": "site.init", "C": "site.words", "D": "site.(*S).Say", "E": "site.(*S).Say", "F": "site.Open"}
	var before string
	for _, source := range []string{page, strings.Replace(page, "type S", "// S is\n// moved.\ntype S", 1)} {
		out, err := build(module(t, "1.26", "page.go", source))
		if err != nil {
			t.Fatal(err)
		}
		code := out.Modules[0].Code
		if before != "" && code != before {
			t.Error("the code changed with its lines")
		}
		before = code
		lines, err := sourcemap.Decode(out.Modules[0].Map)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for i, line := range strings.Split(source, "\n") {
			for _, m := range regexp.MustCompile(`"([A-F]\d)"`).FindAllStringSubmatch(line, -1) {
				at := strings.Index(code, m[0])
				row, start := strings.Count(code[:at], "\n"), strings.LastIndex(code[:at], "\n")+1
				want := sourcemap.Piece{File: "site/page.go", Line: i + 1, Name: names[m[1][:1]]}
				got := lines.Find(row, at-start)
				got.Row, got.Column = 0, 0
				if got != want {
					t.Errorf("%s comes from %+v, not %+v", m[1], got, want)
				}
				found++
			}
		}
		if found != 14 {
			t.Errorf("%d texts", found)
		}
	}
}

// The text of an embedded file is part of the page code. What can't be is
// refused, but only if page code uses it.
func TestEmbed(t *testing.T) {
	const page = `package site

import (
	"embed"
	_ "unsafe"

	"` + WebPath + `"
)

type S struct{ N int }

//go:embed terms.txt
var terms string

var (
	//go:embed "with space.txt"
	// The other kind.

	raw []byte

	//go:embed data/*.txt
	many embed.FS

	//go:embed data/*.txt
	star string

	//go:embed terms.txt
	named text

	//go:embed logo.png
	logo []byte

	//go:linkname linked runtime.ncpu
	linked int32

	//go:embed terms[a].txt
	pattern string
)

type text string

func Do(s *S, b *web.Browser, e web.Event) {}

func Open(s *S, b *web.Browser, start web.Start) { `
	const end = " }\n\nvar Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: \"a\", Do: Do}}}\n"
	files := []string{"terms.txt", "Free for \"10\" days\r\n", "with space.txt", "a\\é", "data/one.txt", "1", "logo.png", "\x89PNG", "terms[a].txt", "The name of this one is a pattern", "termsa.txt", "for this one"}
	out, err := build(module(t, "1.26", append(files, "page.go", page+`b.SetText("x", terms); s.N = len(raw)`+end)...))
	if err != nil {
		t.Fatal(err)
	}
	if code := out.Modules[0].Code; !strings.Contains(code, `'Free for "10" days\r\n'`) || !strings.Contains(code, `"a\\é"`) {
		t.Errorf("the texts of the files are missing: %s", code[:min(len(code), 2000)])
	}
	for use, want := range map[string]string{
		"x := many; _ = x":                "page.go:44:57: page code can't use the standard library type embed.FS",
		`b.SetText("x", star)`:            "page.go:25:2: page code can't use the variable star: go:embed only works for one file",
		`b.SetText("x", string(named))`:   "page.go:28:2: page code can't use the variable named: go:embed only works for one file",
		"s.N = len(logo)":                 "page.go:31:2: page code can't use the variable logo: go:embed only works for text, and logo.png is not",
		"s.N = int(linked)":               "page.go:34:2: page code can't use the variable linked: go:linkname",
		`b.SetText("x", pattern)`:         "page.go:37:2: page code can't use the variable pattern: go:embed only works for one file",
		`terms = "new"; s.N = len(terms)`: "",
	} {
		_, err := build(module(t, "1.26", append(files, "page.go", page+use+end)...))
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: got %v, want %q", use, err, want)
		}
	}
}

// Sources has every file of the module that says what the page does.
func TestSources(t *testing.T) {
	files := map[string]string{
		"page.go":       strings.Replace(start, "import \""+WebPath+"\"", "import (\n\t_ \"old\"\n\t_ \"site/part\"\n\n\t\""+WebPath+"\"\n)", 1) + "var Page = web.Page[S]{Open: Open}\n",
		"words.go":      "package site\n\nimport _ \"embed\"\n\n//go:embed words.txt\nvar words string\n",
		"words.txt":     "one\ntwo\n",
		"part/part.go":  "package part\n\n//goweb:adapter part.js\n",
		"part/part.js":  "export default () => ({});\n",
		"page_test.go":  "package site\n",
		"other/main.go": "package main\n",
		"old/go.mod":    "module old\n\ngo 1.21\n",
		"old/old.go":    "package old\n",
	}
	var list []string
	for name, text := range files {
		list = append(list, name, text)
	}
	prog, err := Load(module(t, "1.26", list...), ".")
	if err != nil {
		t.Fatal(err)
	}
	module, sources := prog.Sources()
	names := slices.Sorted(maps.Keys(sources))
	if want := []string{"page.go", "part/part.go", "part/part.js", "words.go", "words.txt"}; module != "site" || !slices.Equal(names, want) {
		t.Errorf("the module %q has the files %q, want %q", module, names, want)
	}
	for name, data := range sources {
		if string(data) != files[name] {
			t.Errorf("%s has the text %q", name, data)
		}
	}
	others := prog.Others()
	if old := others["old"]; len(others) != 2 || old.Version != "" || len(old.Sources) != 1 || old.Sources["old.go"] != asset.Source([]byte(files["old/old.go"])) {
		t.Errorf("the other modules are %v", others)
	}
	if m, ok := others["github.com/gav4you/go-web/platform"]; !ok || m.Version != "" || len(m.Sources) != 0 {
		t.Errorf("Go Web is %v", m)
	}
}

// What Others says about a module is the same with a workspace and without. Those
// who have none would otherwise write another list for the same pages.
func TestOthersWorkspace(t *testing.T) {
	words := "package words\n\nconst Name = \"a\"\n"
	dir := module(t, "1.26",
		"page.go", strings.Replace(start, "import \""+WebPath+"\"", "import (\n\t_ \"example.org/words\"\n\n\t\""+WebPath+"\"\n)", 1)+"var Page = web.Page[S]{Open: Open}\n",
		"words/go.mod", "module example.org/words\n\ngo 1.26\n",
		"words/words.go", words,
		"go.work", "go 1.26\n\nuse (\n\t.\n\t./words\n)\n\n// These versions are nowhere.\nreplace (\n\texample.org/words v1.2.0 => ./words\n\texample.org/words v1.3.0-rc.1 => ./words\n\texample.org/words/v2 => ./words/v2\n)\n",
		"words/v2/go.mod", "module example.org/words/v2\n\ngo 1.26\n")
	t.Setenv("GOWORK", "")
	for line, want := range map[string]string{
		"":                                     "",
		"\nrequire example.org/words v1.2.0\n": "v1.2.0",
		"\nrequire (\n\texample.org/words/v2 v2.0.0 // indirect\n\texample.org/words v1.3.0-rc.1 // indirect\n)\n": "v1.3.0-rc.1",
	} {
		mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), append(mod, line...), 0o644); err != nil {
			t.Fatal(err)
		}
		prog, err := Load(dir, ".")
		if err != nil {
			t.Fatal(err)
		}
		if m := prog.Others()["example.org/words"]; m.Version != want || len(m.Sources) != 1 || m.Sources["words.go"] != asset.Source([]byte(words)) {
			t.Errorf("%q: the other module is %v, want the version %q", line, m, want)
		}
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), mod, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// A function of the browser that Go calls directly has no body.
func TestWasmImport(t *testing.T) {
	_, err := build(module(t, "1.26", "page.go", strings.Replace(start, "s.N++", "s.N = int(now())", 1)+`//go:wasmimport env now
func now() int32

var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", Do: Do}}}
`))
	if err == nil || !strings.Contains(err.Error(), "page.go:11:6: now has no body in Go") {
		t.Error(err)
	}
}
