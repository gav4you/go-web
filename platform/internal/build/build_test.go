package build

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/asset"
	"github.com/gav4you/go-web/platform/internal/sourcemap"
	"github.com/gav4you/go-web/platform/pages"
)

const home, lesson = "../home/page", "../lesson/page"

func translate(t *testing.T, opts emit.Options, patterns ...string) []Page {
	t.Helper()
	list, err := Pages(".", opts, patterns...)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// names returns the names of all files in a directory.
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

func place(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, dir string, version []Page, days int) *asset.List {
	t.Helper()
	list, err := Write(dir, version, days)
	if err != nil {
		t.Fatal(err)
	}
	if err := Check(dir, version); err != nil {
		t.Error(err)
	}
	return list
}

// kept checks that a server gives out the files of these versions and of no
// other. The first one is the one that new pages get.
func kept(t *testing.T, dir string, want ...[]Page) {
	t.Helper()
	set, err := pages.Read(os.DirFS(dir), "/static/")
	if err != nil {
		t.Fatal(err)
	}
	all := map[string]bool{asset.ListName: true}
	for i, version := range want {
		files, _ := Files(version)
		for name, data := range files {
			all[name] = true
			w := httptest.NewRecorder()
			set.ServeHTTP(w, httptest.NewRequest("GET", "/static/"+name, nil))
			if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), data) {
				t.Errorf("version %d: status %d for %s", i, w.Code, name)
			}
		}
	}
	page, err := set.Page("page")
	if first := want[0][0].Code.Modules[0].Code; err != nil || !strings.Contains(string(page.Head()), asset.New("page.js", "", []byte(first), "").Fix().Path) {
		t.Errorf("a new page gets something else: %v\n%s", err, page.Head())
	}
	if got := names(t, dir); got != strings.Join(slices.Sorted(maps.Keys(all)), " ") {
		t.Errorf("files: %s\nwant: %v", got, slices.Sorted(maps.Keys(all)))
	}
}

func TestWrite(t *testing.T) {
	top := t.TempDir()
	dir := filepath.Join(top, "new", "static")
	one, two, three := translate(t, emit.Options{}, home), translate(t, emit.Options{Mode: emit.Bundle}, home), translate(t, emit.Options{Readable: true}, home)
	if err := Check(dir, one); err == nil || !strings.Contains(err.Error(), "Run goweb build") {
		t.Errorf("before the first build: %v", err)
	}
	for range 2 {
		write(t, dir, one, 30)
		kept(t, dir, one)
	}
	if err := Check(dir, two); err == nil {
		t.Error("the directory fits another version")
	}

	// Without git, every build may have been a release.
	write(t, dir, two, 30)
	write(t, dir, three, 30)
	kept(t, dir, three, two, one)
	write(t, dir, one, 30)
	kept(t, dir, one, two, three)
	write(t, dir, one, 0)
	kept(t, dir, one)

	// Everything else in the directory stays as it is, even if someone writes its
	// name into the list.
	place(t, filepath.Join(dir, "style.css"), "p{}")
	place(t, filepath.Join(dir, "mine-0123456789abcdef.js"), "1")
	outside := filepath.Join(top, "new", "page-0123456789abcdef.js")
	place(t, outside, "1")
	write(t, dir, two, 0)
	after := names(t, dir)
	if strings.Count(after, " ") != 5 || !strings.Contains(after, "style.css") || !strings.Contains(after, "mine-0123456789abcdef.js") {
		t.Errorf("files: %s", after)
	}
	place(t, filepath.Join(dir, asset.ListName), `{"pages": {"page": {"opening": "../page-0123456789abcdef.js", "later": {"a": "style.css"}}}, "earlier": {"style.css": "2026-01-01"}}`)
	write(t, dir, two, 0)
	if _, err := os.Stat(outside); err != nil {
		t.Error(err)
	}
	if now := names(t, dir); now != after {
		t.Errorf("before: %s\nafter: %s", after, now)
	}

	// Git changes the ends of lines on Windows.
	files, _ := Files(two)
	for name, data := range files {
		place(t, filepath.Join(dir, name), strings.ReplaceAll(string(data), "\n", "\r\n"))
	}
	if err := Check(dir, two); err != nil {
		t.Error(err)
	}
	for name := range files {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		place(t, filepath.Join(dir, name), "changed")
		if err := Check(dir, two); err == nil || !strings.Contains(err.Error(), "("+name+")") {
			t.Errorf("%s was changed: %v", name, err)
		}
		place(t, filepath.Join(dir, name), string(data))
	}
	if set, err := pages.Read(os.DirFS(dir), "/static/"); err != nil {
		t.Error(err)
	} else {
		for name, data := range files {
			w := httptest.NewRecorder()
			if set.ServeHTTP(w, httptest.NewRequest("GET", "/static/"+name, nil)); !bytes.Equal(w.Body.Bytes(), data) {
				t.Errorf("%s has other bytes", name)
			}
		}
	}

	// A directory with something else in place of the list stays as it is.
	for _, text := range []string{"[]", "{}", `{"page": {"opening": "page.js"}}`} {
		place(t, filepath.Join(dir, asset.ListName), text)
		if _, err := Write(dir, one, 30); err == nil || !strings.Contains(err.Error(), "is not from goweb build") {
			t.Errorf("the list %s: %v", text, err)
		}
		if now := names(t, dir); now != after {
			t.Errorf("before: %s\nafter: %s", after, now)
		}
	}
}

// When only the lines of the Go code move, a file keeps its name, so that nobody
// downloads it again. The map beside it leads to the new lines.
func TestWriteLines(t *testing.T) {
	dir := t.TempDir()
	before, after := translate(t, emit.Options{}, home), translate(t, emit.Options{}, home)
	after[0].Code.Modules[0].Map = sourcemap.Encode([]sourcemap.Piece{{File: "moved.go", Line: 7}})
	first, second := write(t, dir, before, 30), write(t, dir, after, 30)
	if !reflect.DeepEqual(first, second) || len(second.Earlier) != 0 {
		t.Errorf("before: %+v\nafter: %+v", first, second)
	}
	name := second.Pages["page"].Opening
	if err := Check(dir, before); err == nil || !strings.Contains(err.Error(), "("+name+".map)") {
		t.Errorf("the lines before: %v", err)
	}
	set, err := pages.Read(os.DirFS(dir), "/static/")
	if err != nil {
		t.Fatal(err)
	}
	if got := set.Where("Error: no\n    at f (https://example.org/static/" + name + ":1:9)"); !strings.Contains(got, "moved.go:7") {
		t.Errorf("the place is %q", got)
	}
}

// Another version of Go can make other files from the same page code, because it
// knows other letters. Then the directory fits as long as the sources are the same.
func TestCheckOtherGo(t *testing.T) {
	dir := t.TempDir()
	one, two := translate(t, emit.Options{}, home), translate(t, emit.Options{Mode: emit.Bundle}, home)
	list := write(t, dir, one, 30)
	list.Go = "go1.20"
	text, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	place(t, filepath.Join(dir, asset.ListName), string(text))
	if err := Check(dir, one); err != nil {
		t.Errorf("the same files from another version: %v", err)
	}
	if err := Check(dir, two); err != nil {
		t.Errorf("other files from another version: %v", err)
	}
	name := list.Pages["page"].Opening
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	place(t, filepath.Join(dir, name), "changed")
	if err := Check(dir, two); err == nil || !strings.Contains(err.Error(), "("+name+")") {
		t.Errorf("a file from another version was changed: %v", err)
	}
	place(t, filepath.Join(dir, name), string(data))
	for source, digest := range list.Sources {
		place(t, filepath.Join(dir, asset.ListName), strings.Replace(string(text), digest, "0123456789abcdef", 1))
		if err := Check(dir, two); err == nil || !strings.Contains(err.Error(), "Run goweb build") {
			t.Errorf("%s has changed since another version made the files: %v", source, err)
		}
	}
	list.Others = map[string]asset.Module{"example.org/words": {Version: "v1.0.0"}}
	if other, err := json.Marshal(list); err != nil {
		t.Fatal(err)
	} else {
		place(t, filepath.Join(dir, asset.ListName), string(other))
	}
	if err := Check(dir, two); err == nil || !strings.Contains(err.Error(), "Run goweb build") {
		t.Errorf("another version made the files from other modules: %v", err)
	}
	place(t, filepath.Join(dir, asset.ListName), string(text))
	if list := write(t, dir, one, 30); list.Go != "go1.20" {
		t.Errorf("the files are the same, but the list has changed to %q", list.Go)
	}
	if list := write(t, dir, two, 30); list.Go == "go1.20" {
		t.Error("the files are others, but not the version of Go")
	}
}

// Git writes other line ends into an embedded text on Windows, and page code has
// them, too. So a build here never fits one from there, and the message says why.
func TestCheckLineEnds(t *testing.T) {
	const page, text = "../conform/page", "internal/conform/page/files.txt"
	dir := t.TempDir()
	list := write(t, dir, translate(t, emit.Options{Mode: emit.Bundle}, page), 30)
	if list.Sources[text] == "" {
		t.Fatalf("%s isn't among the sources: %v", text, list.Sources)
	}
	here := translate(t, emit.Options{}, page)
	const why = "writes other line ends into " + text + " on Windows"
	if err := Check(dir, here); err == nil || !strings.Contains(err.Error(), why) {
		t.Errorf("other files from the same sources: %v", err)
	}
	place(t, filepath.Join(dir, asset.ListName), `{"version": 0}`)
	if err := Check(dir, here); err == nil || strings.Contains(err.Error(), why) {
		t.Errorf("another list: %v", err)
	}
}

// What git has as its last commit counts as released, and builds in between don't.
func TestWriteInGit(t *testing.T) {
	top := t.TempDir()
	dir := filepath.Join(top, "site", "static")
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.org", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = top
		out, err := cmd.CombinedOutput()
		if err != nil && args[0] != "merge" {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
		return string(out)
	}
	commit := func() {
		t.Helper()
		git("add", "-A")
		git("commit", "-q", "-m", "a release")
	}
	list := filepath.Join(dir, asset.ListName)
	read := func() string {
		t.Helper()
		text, err := os.ReadFile(list)
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	var v [5][]Page
	for i, opts := range []emit.Options{{}, {Mode: emit.Bundle}, {Readable: true}, {Mode: emit.Bundle, Readable: true}} {
		v[i] = translate(t, opts, home)
	}
	v[4] = translate(t, emit.Options{Browser: "export default 1;"}, home)

	git("init", "-q", "-b", "main")
	write(t, dir, v[0], 30)
	commit()
	git("branch", "other")
	for _, i := range []int{1, 2, 2} {
		write(t, dir, v[i], 30)
		kept(t, dir, v[i], v[0])
	}
	commit()
	write(t, dir, v[2], 30)
	if now := git("status", "--short"); now != "" {
		t.Errorf("another build changed something:\n%s", now)
	}
	write(t, dir, v[1], 30)
	kept(t, dir, v[1], v[2], v[0])

	// Back to the version before, as if nothing had happened.
	write(t, dir, v[2], 30)
	if now := git("status", "--short"); now != "" {
		t.Errorf("going back changed something:\n%s", now)
	}

	// Time goes by. As long as the code stays, the files do, too.
	today := time.Now().UTC().Format(time.DateOnly)
	place(t, list, strings.ReplaceAll(read(), today, time.Now().UTC().AddDate(0, 0, -30).Format(time.DateOnly)))
	commit()
	write(t, dir, v[2], 30)
	kept(t, dir, v[2], v[0])
	if now := git("status", "--short"); now != "" {
		t.Errorf("30 days later:\n%s", now)
	}
	write(t, dir, v[3], 31)
	kept(t, dir, v[3], v[2], v[0])
	write(t, dir, v[3], 30)
	kept(t, dir, v[3], v[2])

	// Some empty the directory before each build. A hook of git points elsewhere.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "elsewhere"))
	write(t, dir, v[3], 30)
	kept(t, dir, v[3], v[2])
	os.Unsetenv("GIT_DIR")
	commit()

	// Two people changed the page code, and git can't merge the lists.
	git("checkout", "-q", "other")
	write(t, dir, v[1], 30)
	commit()
	git("checkout", "-q", "main")
	if out := git("merge", "other"); !strings.Contains(out, "CONFLICT") || !strings.Contains(read(), "<<<<<<<") {
		t.Fatalf("no conflict: %s\n%s", out, read())
	}
	write(t, dir, v[4], 30)
	kept(t, dir, v[4], v[3], v[2], v[1], v[0])
	commit()
	if text := read(); strings.Contains(text, "<<<<") || strings.Count(text, today) != 5 { // one file is the same in two versions
		t.Errorf("the list after the merge: %s", text)
	}
}

// A pattern can match packages without a page, and those that no browser could
// run.
func TestPagesFinds(t *testing.T) {
	files, list := Files(translate(t, emit.Options{}, "../home/..."))
	if len(files) != 2*2+1 || len(list.Pages) != 1 || list.Pages["page"].Later["search"] == "" {
		t.Errorf("the packages below home: %v", list.Pages)
	}
}

// The list says from which files the code was made, so that a server can tell
// when they have changed. The code can be the same then.
func TestFilesSources(t *testing.T) {
	version := translate(t, emit.Options{}, home)
	_, list := Files(version)
	const page = "internal/home/page/page.go"
	source, err := os.ReadFile("../../" + page)
	if err != nil {
		t.Fatal(err)
	}
	if list.Module != "github.com/gav4you/go-web/platform" || list.Sources[page] != asset.Source(source) || list.Sources["web/web.js"] == "" || list.Sources["internal/home/page/page_test.go"] != "" {
		t.Errorf("the module %s has the files %v", list.Module, list.Sources)
	}
	dir := t.TempDir()
	write(t, dir, version, 30)
	name := filepath.Join(dir, asset.ListName)
	text, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	place(t, name, strings.Replace(string(text), list.Sources[page], "0123456789abcdef", 1))
	if err := Check(dir, version); err != nil {
		t.Error(err)
	}
	write(t, dir, version, 30)
	if now, err := os.ReadFile(name); err != nil || !bytes.Equal(now, text) {
		t.Errorf("the list is %s, want %s (%v)", now, text, err)
	}
}

// Two packages of a page can have the same name. Each has a file of its own then.
func TestFilesSameName(t *testing.T) {
	pages := translate(t, emit.Options{Mode: emit.Divided}, "../conform/later")
	files, list := Files(pages)
	var got []string
	for name, file := range list.Pages["later"].Later {
		got = append(got, name)
		if !strings.Contains(string(files[file]), "the "+map[string]string{"one": "first", "two": "second"}[filepath.Base(filepath.Dir(name))]+" twin") && name != "constructor" {
			t.Errorf("%s has the wrong file: %s", name, files[file])
		}
	}
	slices.Sort(got)
	const path = "github.com/gav4you/go-web/platform/internal/conform/later/"
	if want := []string{"constructor", path + "one/twin", path + "two/twin"}; !slices.Equal(got, want) || len(files) != 4*2+1 {
		t.Errorf("%d files for the packages %q, want 4 with their maps, hints.js, and %q", len(files), got, want)
	}
}

// Whatever the smallest page downloads, all pages do. This grows a little with
// many repairs, so somebody has to look at it and raise the limit.
func TestSmallestPage(t *testing.T) {
	const most = 5970 // Go 1.26 compresses to 20 bytes more than Go 1.27
	const parts = "github.com/gav4you/go-web/platform/internal/conform/parts"
	prog, err := emit.Load(".", parts)
	if err != nil {
		t.Fatal(err)
	}
	out, err := prog.Page(parts, "Click", emit.Options{})
	if err != nil {
		t.Fatal(err)
	}
	code := []byte(out.Modules[0].Code)
	head := pages.New(pages.File{Address: "/page.js", Code: code}, nil).Head()
	size := asset.New("page.js", "text/javascript", code, "").Compressed() + asset.New("head", "text/html", []byte(head), "").Compressed()
	if size > most {
		t.Errorf("a page with a single action needs %d bytes after compression, and %d were enough", size, most)
	}
	t.Logf("%d bytes after compression", size)
}

// Whoever builds a page hears which line brings a password to every visitor.
func TestSecrets(t *testing.T) {
	code := `const a="é",b=["My shop","postgres://shop:swordfish@localhost/shop"];
const c=["http://localhost:8080/@a","https://a.example/x?at=b:c@d","a: b@c.example"];
const d="-----BEGIN RSA PRIVATE KEY-----\n";
`
	lines := sourcemap.Encode([]sourcemap.Piece{
		{Row: 0, Column: 0, File: "a.go", Line: 3},
		{Row: 0, Column: strings.Index(code, "b=") - 1, File: "settings.go", Line: 5}, // é has two bytes, and is one letter
		{Row: 1, Column: 0, File: "c.go", Line: 7},
		{Row: 2, Column: 0, File: "key.go", Line: 9},
	})
	got := Secrets([]Page{{Code: &emit.Output{Modules: []*emit.Module{{Code: code, Map: lines}, {Code: code, Map: lines}}}}})
	if want := []string{"key.go:9", "settings.go:5"}; !slices.Equal(got, want) {
		t.Errorf("secrets in %q, want %q", got, want)
	}
	got = Secrets(translate(t, emit.Options{}, "./testdata/secrets"))
	const dir = "github.com/gav4you/go-web/platform/internal/build/testdata/secrets/"
	if want := []string{dir + "page.go:25", dir + "shop/shop.go:13", dir + "shop/shop.go:16"}; !slices.Equal(got, want) {
		t.Errorf("secrets by their names in %q, want %q", got, want)
	}
	for _, page := range []string{home, lesson} {
		if got := Secrets(translate(t, emit.Options{}, page)); got != nil {
			t.Errorf("%s has secrets in %q", page, got)
		}
	}
}

// The translator only takes out comments that have a line of their own. Others
// would go to every visitor.
func TestComments(t *testing.T) {
	behind := regexp.MustCompile(`(?m)^\s*[^\s/].*[;,(){}] // .*$`)
	for _, file := range []string{"emit/start.js", "emit/job.js", "pages/first.js", "pages/offline.js", "web/web.js", "web/canvas/canvas.js", "web/device/device.js", "web/gl/gl.js", "web/media/media.js", "web/rich/rich.js", "web/socket/socket.js"} {
		js, err := os.ReadFile(filepath.Join("../..", file))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range behind.FindAllString(string(js), -1) {
			t.Errorf("%s has a comment behind code: %s", file, strings.TrimSpace(line))
		}
	}
}

func TestPagesRefuses(t *testing.T) {
	for _, x := range []struct {
		patterns []string
		want     string
	}{
		{[]string{home, lesson}, "have the same name"},
		{[]string{"../home"}, "has no variable Page"},
		{[]string{"../home/search/..."}, "no package in ../home/search/... has a page"},
		{[]string{"../course/..."}, "no package in ../course/... has a page"},
		{[]string{"../nothing"}, "nothing"},
		{[]string{"../../cmd/goweb"}, "../../cmd/goweb has package main, which is a program. Page code needs its own package"},
	} {
		if _, err := Pages(".", emit.Options{}, x.patterns...); err == nil || !strings.Contains(err.Error(), x.want) {
			t.Errorf("%q: %v, want %q", x.patterns, err, x.want)
		}
	}
	// A server embeds the directory that the first build is about to write.
	dir := t.TempDir()
	place(t, filepath.Join(dir, "go.mod"), "module shop\n\ngo 1.26\n")
	place(t, filepath.Join(dir, "main.go"), "package main\n\nimport \"embed\"\n\n//go:embed static\nvar static embed.FS\n\nfunc main() {}\n")
	if _, err := Pages(dir, emit.Options{}, "."); err == nil || !strings.HasPrefix(err.Error(), ". has package main") {
		t.Errorf("a server that embeds what isn't there yet: %v", err)
	}
}
