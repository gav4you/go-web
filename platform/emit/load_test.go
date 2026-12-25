package emit

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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
	const name = "github.com/gav4you/Golang-Development-Project/go-web-platform/platform"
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
		{"no event", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{Name: "a", ID: "x", Do: Do}}}`, "an ID but no event"},
		{"unkeyed", `var Page = web.Page[S]{Open: Open, Actions: []web.Action[S]{{"a", "", "", "", Do}}}`, "written with the names of its fields"},
		{"no variable", `var Other = web.Page[S]{Open: Open}`, "site has no variable Page"},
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
		{"old Go", "1.26", []string{"page.go", start + page, "use.go", "package site\n\nimport _ \"old\"\n", "old/go.mod", "module old\n\ngo 1.21\n", "old/old.go", "package old\n"}, "needs go 1.22 or newer"},
		{"assembly", "1.26", []string{"page.go", start + page, "add_amd64.s", "", "add.go", "package site"}, "contains assembly"},
		{"type error", "1.26", []string{"page.go", start + page + "var x int = \"\""}, "cannot use"},
		{"import cycle", "1.26", []string{"page.go", strings.Replace(start, "import (", "", 1) + page, "a/a.go", "package a\nimport _ \"site/b\"", "b/b.go", "package b\nimport _ \"site/a\"", "c.go", "package site\nimport _ \"site/a\""}, "import cycle"},
		{"adapter path", "1.26", []string{"page.go", start + page + "//goweb:adapter ../x.js\n"}, "one .js file in this directory"},
		{"adapter missing", "1.26", []string{"page.go", start + page + "//goweb:adapter x.js\n"}, "x.js"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := build(module(t, c.version, c.files...))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want %q", err, c.want)
			}
		})
	}
}

// Two packages that don't import each other may start in any order.
func TestStartUpOrder(t *testing.T) {
	_, err := build(module(t, "1.26",
		"page.go", `package site

import (
	_ "site/a"
	_ "site/b"

	"`+WebPath+`"
)

type S struct{ N int }

func Open(s *S, b *web.Browser, start web.Start) {}

var Page = web.Page[S]{Open: Open}
`,
		"shared/shared.go", "package shared\n\nvar N = 1\n",
		"a/a.go", "package a\n\nimport \"site/shared\"\n\nfunc init() { shared.N++ }\n",
		"b/b.go", "package b\n\nimport \"site/shared\"\n\nfunc init() { shared.N *= 2 }\n",
	))
	if err == nil || !strings.Contains(err.Error(), "the order is not certain") {
		t.Errorf("got %v", err)
	}
}
