package client

import (
	"bytes"
	"encoding/json"
	"html"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/asset"
	"github.com/gav4you/go-web/platform/internal/content"
	"github.com/gav4you/go-web/platform/internal/course"
	home "github.com/gav4you/go-web/platform/internal/home/page"
	lesson "github.com/gav4you/go-web/platform/internal/lesson/page"
)

var load = sync.OnceValues(func() (*emit.Program, error) { return emit.Load("../..", Sources...) })

func site(t *testing.T, opts Options, courses []course.Course) *Site {
	t.Helper()
	prog, err := load()
	if err != nil {
		t.Fatal(err)
	}
	s, err := With(prog, opts, courses)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// everything returns all files of a static site by address.
func everything(t *testing.T, s *Site) map[string]*asset.File {
	t.Helper()
	all := map[string]*asset.File{}
	add := func(f *asset.File, err error) {
		if err != nil {
			t.Fatal(err)
		}
		all[f.Path] = f
	}
	add(s.HomePage())
	add(s.MissingPage())
	for _, c := range s.Courses {
		add(s.CoursePage(c, course.Progress{}))
		add(s.StaticLesson(c), nil)
	}
	for _, f := range s.Files {
		add(f, nil)
	}
	return all
}

// Every element that an action listens to is on the page, in every language.
func TestElements(t *testing.T) {
	s := site(t, Options{}, content.Courses(3))
	ids := func(f *asset.File) map[string]bool {
		found := map[string]bool{}
		for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllSubmatch(f.Data, -1) {
			if found[string(m[1])] {
				t.Errorf("%s has two elements %s", f.Path, m[1])
			}
			found[string(m[1])] = true
		}
		return found
	}
	for _, c := range s.Courses {
		f, err := s.CoursePage(c, course.Progress{})
		if err != nil {
			t.Fatal(err)
		}
		have := ids(f)
		for _, a := range lesson.Page.Actions {
			if a.ID != "" && !have[a.ID] {
				t.Errorf("course %d has no element %s for the action %s", c.ID, a.ID, a.Name)
			}
		}
	}
	f, err := s.HomePage()
	if err != nil {
		t.Fatal(err)
	}
	have := ids(f)
	for _, a := range home.Page.Actions {
		if a.ID != "" && !have[a.ID] {
			t.Errorf("the home page has no element %s for the action %s", a.ID, a.Name)
		}
	}
}

func TestEveryLanguageHasAllWords(t *testing.T) {
	for lang, w := range words {
		data, _ := json.Marshal(w)
		if bytes.Contains(data, []byte(`""`)) {
			t.Errorf("a message is missing in %s: %s", lang, data)
		}
		data, _ = json.Marshal(texts[lang])
		if bytes.Contains(data, []byte(`""`)) {
			t.Errorf("a text is missing in %s: %s", lang, data)
		}
		if n := len(strings.Split(w.Phases, ",")); n != 8 {
			t.Errorf("%s has %d phases of the Moon", lang, n)
		}
	}
}

// What a page downloads doesn't depend on how many courses there are.
func TestSizeDoesNotGrow(t *testing.T) {
	small, large := site(t, Options{Base: "/repo/"}, content.Courses(1)), site(t, Options{Base: "/repo/"}, content.Courses(10000))
	one, err := small.CoursePage(small.Courses[0], course.Progress{})
	if err != nil {
		t.Fatal(err)
	}
	many, err := large.CoursePage(large.Courses[0], course.Progress{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(one.Data, many.Data) {
		t.Error("the page of course 1 is different when there are 10,000 courses")
	}
	for path, f := range small.Files {
		if strings.HasPrefix(path, "assets/catalog") {
			continue
		}
		if g := large.Files[path]; g == nil || !bytes.Equal(f.Data, g.Data) {
			t.Errorf("%s is different when there are 10,000 courses", path)
		}
	}
	first, err := large.HomePage()
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(first.Data, []byte(`/course/`)); n > First+1 {
		t.Errorf("the home page mentions %d courses", n)
	}
	if first.Compressed() > 10000 {
		t.Errorf("the home page has %d bytes", first.Compressed())
	}
}

// The list of all courses is only in the catalogue.
func TestCatalogStaysOut(t *testing.T) {
	s := site(t, Options{}, content.Courses(100))
	for path, f := range everything(t, s) {
		if strings.HasPrefix(path, "assets/catalog") || path == "index.html" {
			continue
		}
		for _, c := range s.Courses {
			if strings.HasPrefix(path, "course/"+itoa(c.ID)+"/") {
				continue
			}
			if bytes.Contains(f.Data, []byte(c.Title)) && !strings.Contains(html.UnescapeString(string(f.Data)), "Practice course") {
				if c.ID <= 3 && strings.HasPrefix(path, "course/") {
					continue // a practice course has the title of the first ones in its own
				}
				t.Errorf("%s holds the title of course %d", path, c.ID)
			}
		}
	}
}

func itoa(n int) string { data, _ := json.Marshal(n); return string(data) }

// A change of one course leaves the files of the others alone.
func TestUnrelatedChange(t *testing.T) {
	before := everything(t, site(t, Options{Base: "/repo/"}, content.Courses(5)))
	changed := content.Courses(5)
	changed[1].Title += "!"
	changed[1].Lines = append([]course.Line{}, changed[1].Lines...)
	changed[1].Lines[0].Text += "!"
	after := everything(t, site(t, Options{Base: "/repo/"}, changed))
	allowed := func(path string) bool {
		for _, p := range []string{"index.html", "assets/catalog-", "course/2/", "data/course-2-", "media/bridge-he-"} {
			if strings.HasPrefix(path, p) {
				return true
			}
		}
		return false
	}
	n := 0
	for path, f := range after {
		if old := before[path]; old == nil || !bytes.Equal(old.Data, f.Data) {
			n++
			if !allowed(path) {
				t.Errorf("%s changed", path)
			}
		}
	}
	for path := range before {
		if after[path] == nil && !allowed(path) {
			t.Errorf("%s is gone", path)
		}
	}
	if n < 4 {
		t.Errorf("only %d files changed", n)
	}
}

func TestSameEveryTime(t *testing.T) {
	a, b := everything(t, site(t, Options{}, content.Courses(3))), everything(t, site(t, Options{}, content.Courses(3)))
	for path, f := range a {
		if b[path] == nil || !bytes.Equal(f.Data, b[path].Data) {
			t.Errorf("%s differs between two builds", path)
		}
	}
}

// The budgets of the plan: 50,000 bytes of JavaScript and 150,000 in total,
// compressed, for the opening of a page.
func TestBudget(t *testing.T) {
	for _, mode := range []emit.Mode{emit.Auto, emit.Bundle} {
		s := site(t, Options{Mode: mode, Native: true}, content.Courses(3))
		page, err := s.CoursePage(s.Courses[0], course.Progress{})
		if err != nil {
			t.Fatal(err)
		}
		script := emit.Compressed(s.Lesson.Modules[0].Code)
		total := page.Compressed()
		for path, f := range s.Files {
			if strings.Contains(string(page.Data), `="/`+path+`"`) && !strings.HasPrefix(path, "media/moon-") || strings.HasPrefix(path, "media/moon-") && strings.HasSuffix(path, ".webp") && !strings.Contains(path, "phases") {
				total += f.Compressed()
			}
		}
		if script > 50000 || total > 150000 {
			t.Errorf("mode %d: %d bytes of JavaScript, %d in total", mode, script, total)
		}
		if script < 3000 || total < 10000 {
			t.Errorf("mode %d: %d bytes of JavaScript, %d in total: the count misses something", mode, script, total)
		}
	}
}

// Nothing that goes to a browser needs WebAssembly, another host or a tool.
func TestNothingElse(t *testing.T) {
	for _, native := range []bool{false, true} {
		for path, f := range everything(t, site(t, Options{Native: native}, content.Courses(3))) {
			if strings.HasPrefix(f.Type, "video/") || strings.HasPrefix(f.Type, "image/webp") {
				continue
			}
			for _, bad := range []string{"WebAssembly", ".wasm", "eval(", "new Function", "serviceWorker", "document.write", "innerHTML"} {
				if bytes.Contains(f.Data, []byte(bad)) {
					t.Errorf("%s holds %q", path, bad)
				}
			}
			for _, m := range regexp.MustCompile(`https?://[^"' )<]+`).FindAll(f.Data, -1) {
				// These name the languages of a document. Nobody asks that host for anything.
				if string(m) != "http://www.w3.org/2000/svg" && string(m) != "http://www.w3.org/" {
					t.Errorf("%s names another host: %s", path, m)
				}
			}
		}
	}
}

// Text from a course can't become part of the page's code.
func TestEscaping(t *testing.T) {
	courses := content.Courses(2)
	const nasty = `</script><script>alert(1)</script><img src=x onerror=alert(1)>"'&{{.}}`
	courses[0].Title, courses[0].Summary = nasty, nasty
	courses[0].Lines = []course.Line{{At: 0, Text: nasty}}
	s := site(t, Options{}, courses)
	page, err := s.CoursePage(courses[0], course.Progress{Key: nasty})
	if err != nil {
		t.Fatal(err)
	}
	first, err := s.HomePage()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []*asset.File{page, first} {
		if bytes.Contains(f.Data, []byte("<script>alert")) || bytes.Contains(f.Data, []byte("<img src=x")) {
			t.Errorf("%s holds the text as code", f.Path)
		}
	}
	data := regexp.MustCompile(`(?s)id="goweb-data">(.*?)</script>`).FindSubmatch(page.Data)
	var setup struct {
		Stored course.Progress `json:"stored"`
	}
	if err := json.Unmarshal(data[1], &setup); err != nil || setup.Stored.Key != nasty {
		t.Errorf("the page's data is damaged: %v, %q", err, setup.Stored.Key)
	}
}

func TestBase(t *testing.T) {
	for base, ok := range map[string]bool{
		"": true, "/": true, "/repo/": true, "/a/b.c/d_e-f/": true,
		"repo/": false, "/repo": false, "//": false, "/../": false, "/a/../b/": false, "/a//b/": false, "/a b/": false,
		`/a"b/`: false, "/é/": false, "/a%2f/": false, "https://example.com/": false, "/./": false, `/a\b/`: false,
	} {
		if _, err := CleanBase(base); (err == nil) != ok {
			t.Errorf("base %q: %v", base, err)
		}
	}
	if _, err := New(nil, Options{Courses: 0}); err == nil {
		t.Error("a site without courses was made")
	}
}

func TestReport(t *testing.T) {
	s := site(t, Options{}, content.Courses(3))
	var out bytes.Buffer
	if err := s.Report(&out, true); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Home page", "Course page", "opening, without pictures", "player.Play", "the action play", "first click on play"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the report doesn't mention %q", want)
		}
	}
}
