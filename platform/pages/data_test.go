package pages

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gav4you/go-web/platform/internal/asset"
	"github.com/gav4you/go-web/platform/pages/testdata/tagged"
)

type (
	small   struct{ things []string }
	private struct {
		Name string
		mu   sync.Mutex
	}
	inner  struct{ Price int }
	outer  struct{ inner }
	config struct{ driver string }
	model  struct {
		config `json:"-"`
		ID     int
		Made   time.Time
		Next   *model
		Any    any
		Lock   config `json:"-"`
	}
)

func (s small) use() any  { return s.things }
func (p *private) use()   { p.mu.Lock() }
func (c config) use() any { return c.driver }

// JSON leaves out what begins with a small letter. Where somebody must have meant
// it for the page, Body says so.
func TestUnseen(t *testing.T) {
	loop := &model{ID: 1}
	loop.Next = &model{Any: map[string]any{"a": []any{1, small{}}}}
	for _, c := range []struct {
		name string
		data any
		want string
	}{
		{"nothing", nil, ""},
		{"text", "text", ""},
		{"an empty struct", struct{}{}, ""},
		{"a mutex beside it", &private{}, ""},
		{"an embedded struct", outer{}, ""},
		{"a model of a database", model{Any: []*model{{}, nil}}, ""},
		{"nil in it", []any{nil, (*small)(nil), map[string]*private{"a": nil}}, "things in pages.small"},
		{"small letters", small{}, "small letter, such as things in pages.small"},
		{"without a name", struct{ things []string }{}, "such as things in struct { things []string }"},
		{"a pointer", &small{}, "things"},
		{"a list", []small{}, "things"},
		{"a map", map[string][]small{}, "things"},
		{"deep inside", loop, "things"},
		{"in an any", map[string]any{"page": 1, "list": small{}}, "things"},
		{"a name for JSON", tagged.New("text"), "note has a name for JSON"},
	} {
		for range 2 { // the second time from what it remembers
			body, err := New(first, nil).Body("k", c.data)
			switch {
			case c.want == "" && err != nil:
				t.Errorf("%s: %v", c.name, err)
			case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want) || body != ""):
				t.Errorf("%s: the error is %v, want %q", c.name, err, c.want)
			}
		}
	}
}

// Only the maker's own computer gets the file with hints, and only if the page
// wants it.
func TestHints(t *testing.T) {
	files := built()
	read := func() Page {
		t.Helper()
		s, err := Read(files, "/static/")
		if err != nil {
			t.Fatal(err)
		}
		p, err := s.Page("shop")
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	body := func(p Page) string {
		t.Helper()
		text, err := p.Body("k", nil)
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	with, nonce := read(), read()
	nonce.Nonce = "n"
	without := with
	without.NoHints = true
	want := `"hints":"/static/` + name("hints", "hints") + `"`
	if got := body(with); !strings.Contains(got, want) {
		t.Errorf("the page doesn't have %s: %s", want, got)
	}
	for _, p := range []Page{nonce, without} {
		if got := body(p); strings.Contains(got, "hints") {
			t.Errorf("the page has hints: %s", got)
		}
	}
	// Pages work without the file.
	files[name("hints", "hints")].Data = []byte("changed")
	if got := body(read()); strings.Contains(got, "hints") {
		t.Errorf("the file was changed, and the page has it: %s", got)
	}
}

// Read says which files have changed since goweb build read them, when the source
// is there.
func TestBehind(t *testing.T) {
	top := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(top, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	list := asset.List{Module: "example.org/shop", Sources: map[string]string{"list/list.go": asset.Source([]byte("one\ntwo\n")), "list/words.txt": asset.Source([]byte("words"))}}
	write("go.mod", "// A shop.\nmodule example.org/shop // here\n\ngo 1.26\n")
	write("list/list.go", "one\r\ntwo\r\n") // as git writes it on Windows
	write("list/words.txt", "words")
	write("cmd/tool/go.mod", "module example.org/tool\n")
	write("cmd/tool/main.go", "")
	here := filepath.Join(top, "cmd", "tool")
	var with []*debug.Module
	check := func(what string, want ...string) {
		t.Helper()
		if got := behind(list, here, with); strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("%s: %q, want %q", what, got, want)
		}
	}
	check("nothing has changed")
	write("list/list.go", "one\nthree\n")
	check("a change", "list/list.go")
	if err := os.Remove(filepath.Join(top, "list", "words.txt")); err != nil {
		t.Fatal(err)
	}
	check("a change, and a file that is gone", "list/list.go", "list/words.txt")
	write("go.mod", "module \"example.org/shop\"\n")
	check("a name in quotes", "list/list.go", "list/words.txt")
	write("go.mod", "module example.org/other\n")
	check("another module")

	// The pages can be from other modules, too. The server knows the versions that it
	// was built with, or go.mod and go.work name a directory.
	const words, goweb = "example.org/words", "github.com/gav4you/go-web/platform"
	write("go.mod", "module example.org/shop\n\nrequire (\n\t"+words+" v1.0.0\n\t"+goweb+" v0.1.0\n)\n")
	write("list/list.go", "one\ntwo\n")
	write("list/words.txt", "words")
	write("words/go.mod", "module "+words+"\n")
	write("words/words.go", "new")
	write("old/go.mod", "module "+words+"\n")
	write("old/words.go", "old")
	list.Others = map[string]asset.Module{words: {Version: "v1.0.0", Sources: map[string]string{"words.go": asset.Source([]byte("old"))}}, goweb: {Version: "v0.1.0"}}
	from := func(version string, replace *debug.Module) {
		with = []*debug.Module{{Path: goweb, Version: "v0.1.0"}, {Path: words, Version: version, Replace: replace}}
	}
	check("the server doesn't know its modules")
	from("v1.0.0", nil)
	check("the same versions")
	from("v1.1.0", nil)
	check("another version", words+" v1.1.0")
	from("v1.0.0", &debug.Module{Path: "example.org/fork", Version: "v1.0.0"})
	check("a version of somebody else", words+" example.org/fork@v1.0.0")
	from("v1.0.0", &debug.Module{Path: "../words", Version: "(devel)"})
	check("a directory that isn't there")
	write("go.mod", "module example.org/shop\n\nrequire "+words+" v1.0.0\n\n// and not ./old\nreplace "+words+" => ./words\n")
	check("a directory in go.mod", words+"/words.go")
	write("go.mod", "module example.org/shop\n")
	write("go.work", "go 1.26\n\nuse (\n\t. // and not ./old\n\t./cmd/tool\n\t\"./words\"\n)\n")
	from("(devel)", nil)
	check("a workspace", words+"/words.go")
	write("words/words.go", "old")
	check("a workspace without a change")
	with = append(with, &debug.Module{Path: "example.org/shop", Version: "v1.0.0"})
	write("list/list.go", "one\nthree\n")
	check("the pages are from a version, too")
	with = with[:2]
	check("the pages are from the workspace", "list/list.go")
	// The server can be in a module beside that of the pages.
	list.Module = "example.org/pages"
	write("pages/go.mod", "module example.org/pages\n")
	write("pages/list/list.go", "one\ntwo\n")
	check("pages in another module")
	write("go.work", "go 1.26\n\nuse ./cmd/tool\nuse ./pages\n")
	check("pages in another module of the workspace", "list/words.txt")

	// This package is in such a module, too.
	var said bytes.Buffer
	log.SetOutput(&said)
	defer log.SetOutput(os.Stderr)
	for sources, want := range map[string]string{
		`{"pages/gone.go":"0"}`: "the pages don't have the last changes of pages/gone.go yet. Run go generate",
		`{}`:                    "",
	} {
		files := built()
		text := string(files[asset.ListName].Data)
		changed := strings.Replace(text, `"module":"","sources":null`, `"module":"github.com/gav4you/go-web/platform","sources":`+sources, 1)
		if changed == text {
			t.Fatalf("the list is %s", text)
		}
		files[asset.ListName] = file([]byte(changed))
		said.Reset()
		if _, err := Read(files, "/static/"); err != nil {
			t.Fatal(err)
		}
		if got := said.String(); !strings.Contains(got, want) || want == "" && got != "" {
			t.Errorf("sources %s: the server says %q, want %q", sources, got, want)
		}
	}
}
