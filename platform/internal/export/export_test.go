package export

import (
	"bytes"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/emit"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/client"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/content"
)

var load = sync.OnceValues(func() (*emit.Program, error) { return emit.Load("../..", client.Sources...) })

// release makes a site whose first course has another title for every name.
func release(t *testing.T, base, name string) *client.Site {
	t.Helper()
	prog, err := load()
	if err != nil {
		t.Fatal(err)
	}
	courses := content.Courses(3)
	courses[0].Title += name
	s, err := client.With(prog, client.Options{Base: base}, courses)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func write(t *testing.T, s *client.Site, out string) *Manifest {
	t.Helper()
	m, err := Site(s, out)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// tree returns the content of all files in a directory.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	all := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		rel, _ := filepath.Rel(dir, p)
		all[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func same(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || v != w {
			return false
		}
	}
	return true
}

func TestSite(t *testing.T) {
	for _, base := range []string{"/", "/repo/"} {
		out := filepath.Join(t.TempDir(), "site")
		m := write(t, release(t, base, ""), out)
		if err := Verify(out, m); err != nil {
			t.Error(err)
		}
		files := tree(t, out)
		for _, name := range []string{"index.html", "404.html", "course/1/index.html", "course/2/index.html", "course/3/index.html", "release.json"} {
			if files[name] == "" {
				t.Errorf("%s is missing", name)
			}
		}
		for name, data := range files {
			if !strings.HasSuffix(name, ".html") {
				continue
			}
			for _, r := range reference.FindAllStringSubmatch(data, -1) {
				if !strings.HasPrefix(r[1], base) && !strings.HasPrefix(r[1], "#") {
					t.Errorf("%s links to %s, outside %s", name, r[1], base)
				}
			}
		}
		// Nothing but the public files.
		for name := range files {
			switch filepath.Ext(name) {
			case ".html", ".js", ".css", ".svg", ".json", ".webm", ".mp4", ".webp", ".vtt":
			default:
				t.Errorf("unexpected file %s", name)
			}
		}
		for _, f := range m.Files {
			if f.Trigger == "" || f.Bytes == 0 || f.Compressed == 0 || f.Compressed > f.Bytes || len(f.SHA256) != 64 {
				t.Errorf("incomplete entry: %+v", f)
			}
		}
		again := write(t, release(t, base, ""), filepath.Join(t.TempDir(), "site"))
		if again.Release != m.Release {
			t.Errorf("the same site got the names %s and %s", m.Release, again.Release)
		}
	}
}

func TestUnsafeOutput(t *testing.T) {
	s := release(t, "/", "")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	full := t.TempDir()
	if err := os.WriteFile(filepath.Join(full, "thesis.txt"), []byte("years of work"), 0o644); err != nil {
		t.Fatal(err)
	}
	fake := t.TempDir()
	if err := os.WriteFile(filepath.Join(fake, "release.json"), []byte(`{"generator":"something else"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(full, "thesis.txt")
	for _, out := range []string{"", " ", "/", ".", "..", here, filepath.Dir(here), home, filepath.Dir(home), full, fake, file, filepath.Join(file, "site")} {
		if _, err := Site(s, out); err == nil {
			t.Fatalf("wrote to %q", out)
		}
		if _, err := Rollback(out); err == nil {
			t.Fatalf("rolled back in %q", out)
		}
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "years of work" {
		t.Errorf("a file of someone else was touched: %q, %v", data, err)
	}
	if list, _ := filepath.Glob(filepath.Join(filepath.Dir(full), ".goweb-stage-*")); len(list) > 0 {
		t.Errorf("left behind: %v", list)
	}
}

// A symbolic link in the way is not followed.
func TestLink(t *testing.T) {
	dir := t.TempDir()
	other := filepath.Join(dir, "other")
	if err := os.Mkdir(other, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "site")
	if err := os.Symlink(other, link); err != nil {
		t.Skip(err)
	}
	if _, err := Site(release(t, "/", ""), link); err == nil {
		t.Error("wrote through a symbolic link")
	}
	if list, _ := os.ReadDir(other); len(list) > 0 {
		t.Errorf("the directory behind the link has %d files", len(list))
	}
}

func TestUnsafeNames(t *testing.T) {
	w, err := newWriter(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.root.Close()
	for _, name := range []string{"", "/etc/passwd", "../x", "a/../../x", "a//b", `a\b`, ".hidden", "a/.git/config", "a b", "é", "C:x", "a/", "x\x00"} {
		if err := w.write(name, nil); err == nil {
			t.Errorf("wrote %q", name)
		}
	}
	if err := w.write("a/b.txt", nil); err != nil {
		t.Error(err)
	}
	if err := w.write("a/b.txt", nil); err == nil {
		t.Error("wrote the same file twice")
	}
}

// When a release can't be finished, the one that works stays as it is.
func TestFailureKeepsOldRelease(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	write(t, release(t, "/", ""), out)
	before := tree(t, filepath.Dir(out))
	for name, damage := range map[string]func(*client.Site){
		"missing file": func(s *client.Site) {
			for path := range s.Files {
				if strings.HasPrefix(path, "assets/catalog") {
					delete(s.Files, path)
				}
			}
		},
		"wrong digest": func(s *client.Site) {
			for _, f := range s.Files {
				f.Digest = strings.Repeat("0", 64)
			}
		},
		"unsafe name": func(s *client.Site) {
			s.Files["x"] = client.NewFile("../x", "text/plain", []byte("x"), "x")
		},
	} {
		s := release(t, "/", " 2")
		damage(s)
		if _, err := Site(s, out); err == nil {
			t.Errorf("%s: the release was published", name)
		}
		if !same(before, tree(t, filepath.Dir(out))) {
			t.Errorf("%s: something changed", name)
		}
	}
}

// Files of earlier releases stay for pages that are still open.
func TestEarlierReleases(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	var made []*Manifest
	var trees []map[string]string
	for _, name := range []string{" 1", " 2", " 3", " 4", " 5"} {
		made = append(made, write(t, release(t, "/", name), out))
		trees = append(trees, tree(t, out))
		now := trees[len(trees)-1]
		// Everything that the last releases named by digest is there.
		for i := max(0, len(made)-1-Kept); i < len(made); i++ {
			for _, f := range made[i].Files {
				if f.Fixed && now[strings.TrimPrefix(f.URL, "/")] != trees[i][strings.TrimPrefix(f.URL, "/")] {
					t.Errorf("release %d lacks %s of release %d", len(made), f.URL, i+1)
				}
			}
		}
	}
	last := made[4]
	if len(last.Earlier) != Kept || last.Earlier[0].Release != made[3].Release || last.Earlier[1].Release != made[2].Release {
		t.Errorf("kept the wrong releases: %+v", last.Earlier)
	}
	// The catalogue of the first release is gone by now.
	for _, f := range made[0].Files {
		if strings.Contains(f.URL, "catalog") {
			if _, ok := trees[4][strings.TrimPrefix(f.URL, "/")]; ok {
				t.Error("files of an old release stay for ever")
			}
		}
	}
	// The same release again changes nothing.
	again := write(t, release(t, "/", " 5"), out)
	if again.Release != last.Release || len(again.Earlier) != Kept || !same(trees[4], tree(t, out)) {
		t.Errorf("writing the same release again changed it: %+v", again.Earlier)
	}
}

func TestRollback(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	if _, err := Rollback(out); err == nil {
		t.Error("rolled back without a release")
	}
	one := write(t, release(t, "/", " 1"), out)
	if _, err := Rollback(out); err == nil {
		t.Error("rolled back without a previous release")
	}
	first := tree(t, out)
	two := write(t, release(t, "/", " 2"), out)
	second := tree(t, out)
	back, err := Rollback(out)
	if err != nil {
		t.Fatal(err)
	}
	if back.Release != one.Release {
		t.Errorf("got release %s, want %s", back.Release, one.Release)
	}
	now := tree(t, out)
	for name, data := range first {
		if now[name] != data {
			t.Errorf("%s is not as it was", name)
		}
	}
	for _, f := range two.Files {
		if f.Fixed && now[strings.TrimPrefix(f.URL, "/")] == "" {
			t.Errorf("an open page of release 2 would miss %s", f.URL)
		}
	}
	if err := Verify(out, back); err != nil {
		t.Error(err)
	}
	// And forward again.
	again, err := Rollback(out)
	if err != nil {
		t.Fatal(err)
	}
	if again.Release != two.Release {
		t.Errorf("got release %s, want %s", again.Release, two.Release)
	}
	if !same(second, tree(t, out)) {
		t.Error("release 2 is not as it was")
	}
}

// A program that stopped between two steps leaves a manifest that doesn't
// belong to the directory. Nothing is built on that.
func TestWrongManifest(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	write(t, release(t, "/", " 1"), out)
	old, err := os.ReadFile(ManifestFile(out))
	if err != nil {
		t.Fatal(err)
	}
	write(t, release(t, "/", " 2"), out)
	if err := os.WriteFile(ManifestFile(out), old, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Site(release(t, "/", " 3"), out); err == nil || !strings.Contains(err.Error(), "the directory holds release") {
		t.Errorf("got %v", err)
	}
}

func TestRollbackRefusesDamage(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	write(t, release(t, "/", " 1"), out)
	write(t, release(t, "/", " 2"), out)
	page := filepath.Join(Previous(out), "course", "1", "index.html")
	data, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(page, bytes.Replace(data, []byte("Moon"), []byte("Mars"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	before := tree(t, out)
	if _, err := Rollback(out); err == nil {
		t.Error("a damaged release was put back")
	}
	if !same(before, tree(t, out)) {
		t.Error("the current release changed")
	}
}

func TestVerify(t *testing.T) {
	for name, damage := range map[string]func(dir string) error{
		"changed": func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "index.html"), []byte("other"), 0o644)
		},
		"missing": func(dir string) error { return os.Remove(filepath.Join(dir, "404.html")) },
		"extra":   func(dir string) error { return os.WriteFile(filepath.Join(dir, "secret.txt"), nil, 0o644) },
	} {
		out := filepath.Join(t.TempDir(), "site")
		m := write(t, release(t, "/", ""), out)
		if err := damage(out); err != nil {
			t.Fatal(err)
		}
		if err := Verify(out, m); err == nil {
			t.Errorf("%s: not noticed", name)
		}
	}
}

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "site")
	write(t, release(t, "/repo/", ""), out)
	if err := os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := Files(out, "/repo/")
	for path, want := range map[string]int{
		"/repo/": 200, "/repo/course/1/": 200, "/repo/release.json": 200, "/repo/course/1": 301,
		"/": 404, "/course/1/": 404, "/repo/course/": 404, "/repo/course/9/": 404, "/repo/../secret.txt": 404, "/repo/%2e%2e/secret.txt": 404,
		"/repo/api/courses/1": 404,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want || strings.Contains(w.Body.String(), "secret") {
			t.Errorf("%s: got %d, want %d", path, w.Code, want)
		}
		if want == 404 && !strings.Contains(w.Body.String(), "Page not found") {
			t.Errorf("%s: no page for missing addresses", path)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("PUT", "/repo/api/progress/1", strings.NewReader("{}")))
	if w.Code != 405 {
		t.Errorf("a server for files took a PUT: %d", w.Code)
	}
}
