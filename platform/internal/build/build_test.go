package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/asset"
	"github.com/gav4you/go-web/platform/pages"
)

const home, lesson = "../home/page", "../lesson/page"

func translate(t *testing.T, opts emit.Options, patterns ...string) map[string][]byte {
	t.Helper()
	list, err := Pages(".", opts, patterns...)
	if err != nil {
		t.Fatal(err)
	}
	return Files(list)
}

func names(t *testing.T, dir string) string {
	t.Helper()
	list, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	for _, e := range list {
		all = append(all, e.Name())
	}
	return strings.Join(all, " ")
}

func TestWrite(t *testing.T) {
	top := t.TempDir()
	dir := filepath.Join(top, "new", "static")
	put := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	files := translate(t, emit.Options{}, home)
	if len(files) != 3 { // the page, its search, and the list
		t.Fatalf("%d files", len(files))
	}
	if err := Check(dir, files); err == nil || !strings.Contains(err.Error(), "Run goweb build") {
		t.Errorf("before the first build: %v", err)
	}
	for range 2 {
		if err := Write(dir, files); err != nil {
			t.Fatal(err)
		}
		if err := Check(dir, files); err != nil {
			t.Error(err)
		}
	}
	set, err := pages.Read(os.DirFS(dir), "/static/")
	if err != nil {
		t.Fatal(err)
	}
	if p, err := set.Page("page"); err != nil || !strings.Contains(string(p.Head()), "/static/page-") {
		t.Errorf("head: %s, %v", p.Head(), err)
	}

	// The next build removes what it doesn't need, and nothing else.
	before := names(t, dir)
	put(filepath.Join(dir, "style.css"), "p{}")
	put(filepath.Join(dir, "mine-0123456789abcdef.js"), "1")
	next := translate(t, emit.Options{Mode: emit.Bundle}, home)
	if err := Check(dir, next); err == nil {
		t.Error("the directory fits another build")
	}
	if err := Write(dir, next); err != nil {
		t.Fatal(err)
	}
	after := names(t, dir)
	if strings.Count(after, " ") != 3 || !strings.Contains(after, "style.css") || !strings.Contains(after, "mine-0123456789abcdef.js") || !strings.Contains(after, asset.ListName) {
		t.Errorf("before: %s\nafter: %s", before, after)
	}
	if err := Check(dir, next); err != nil {
		t.Error(err)
	}

	// A list that someone changed can't make it remove files elsewhere.
	outside := filepath.Join(top, "new", "page-0123456789abcdef.js")
	put(outside, "1")
	put(filepath.Join(dir, asset.ListName), `{"page": {"opening": "../page-0123456789abcdef.js", "later": {"a": "style.css"}}}`)
	if err := Write(dir, next); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Error(err)
	}
	if now := names(t, dir); now != after {
		t.Errorf("before: %s\nafter: %s", after, now)
	}

	// A directory with something else in place of the list stays as it is.
	put(filepath.Join(dir, asset.ListName), "[]")
	if err := Write(dir, files); err == nil || !strings.Contains(err.Error(), "is not from goweb build") {
		t.Errorf("a list from elsewhere: %v", err)
	}
	if now := names(t, dir); now != after {
		t.Errorf("before: %s\nafter: %s", after, now)
	}
}

func TestPagesRefuses(t *testing.T) {
	for _, x := range []struct {
		patterns []string
		want     string
	}{
		{[]string{home, lesson}, "have the same name"},
		{[]string{"../home"}, "has no variable Page"},
		{[]string{"../nothing"}, "nothing"},
	} {
		if _, err := Pages(".", emit.Options{}, x.patterns...); err == nil || !strings.Contains(err.Error(), x.want) {
			t.Errorf("%q: %v, want %q", x.patterns, err, x.want)
		}
	}
}
