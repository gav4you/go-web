package page_test

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/gav4you/go-web/platform/internal/content"
	"github.com/gav4you/go-web/platform/internal/course"
	"github.com/gav4you/go-web/platform/internal/home"
	"github.com/gav4you/go-web/platform/internal/home/page"
	"github.com/gav4you/go-web/platform/internal/home/search"
	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/webtest"
)

func catalog(n int) course.Catalog {
	var c course.Catalog
	for _, x := range content.Courses(n) {
		c.Courses = append(c.Courses, course.Entry{ID: x.ID, Lang: x.Lang, Title: x.Title, Summary: x.Summary})
	}
	return c
}

func open(t *testing.T) *webtest.Session[home.State] {
	t.Helper()
	data, err := json.Marshal(home.Setup{Catalog: "/catalog.json", Course: "/course/", Total: 100})
	if err != nil {
		t.Fatal(err)
	}
	return webtest.Open(page.Page, web.Start{Data: string(data)})
}

// text returns the text that an element got last.
func text(s *webtest.Session[home.State], id string) string {
	last := ""
	for _, step := range s.Steps {
		for _, e := range step.Effects {
			if e.Op == "text" && e.ID == id {
				last = e.Text
			}
		}
	}
	return last
}

func TestLoading(t *testing.T) {
	s := open(t)
	for _, c := range []struct {
		load    web.Load
		want    string
		fetches bool
	}{
		{web.Load{}, "Loading the search", true},
		{web.Load{}, "Loading the search", false}, // the next letter
		{web.Load{Slow: true}, "Loading the search", false},
		{web.Load{Failed: true, Reason: "offline"}, "The search did not load: offline. Type again to try once more.", false},
		{web.Load{}, "Loading the search", true},
		{web.Load{Failed: true, Gone: true, Reason: "offline"}, "There is a newer version of this page. Load it again to search.", false},
	} {
		// The list comes at the same time as the search's code.
		_, fetches := webtest.Find(s.Loading(c.load), "fetch", "catalog")
		if got := text(s, "count"); got != c.want || fetches != c.fetches {
			t.Errorf("%+v: %q, want %q, and it fetches the list: %v, want %v", c.load, got, c.want, fetches, c.fetches)
		}
	}
	s.Loading(web.Load{})
	s.Fire("slow", web.Event{OK: true})
	if got := text(s, "count"); got != "Loading the search takes longer than usual" {
		t.Errorf("got %q", got)
	}
}

func TestSearch(t *testing.T) {
	list, err := json.Marshal(catalog(100))
	if err != nil {
		t.Fatal(err)
	}
	s := open(t)
	fetches := 0
	typed := func(q string) []web.Effect {
		list := s.Fire("query", web.Event{Value: q, OK: true})
		if _, ok := webtest.Find(list, "fetch", "catalog"); ok {
			fetches++
		}
		return list
	}
	typed("m")
	typed("mo")
	if fetches != 1 {
		t.Errorf("%d requests for two letters", fetches)
	}
	for _, e := range []web.Event{{Body: "offline"}, {Status: 503, Body: "x"}, {OK: true, Status: 200, Body: "<html>"}} {
		s.Fire("catalog", e)
		if !strings.HasPrefix(text(s, "count"), "The list of courses did not load: ") {
			t.Errorf("%+v: %q", e, text(s, "count"))
		}
		before := fetches
		typed("moo")
		if fetches != before+1 {
			t.Error("typing again didn't try again")
		}
	}
	typed("moon") // while the list is on its way
	shown := s.Fire("catalog", web.Event{OK: true, Status: 200, Body: string(list)})
	if got := text(s, "count"); got != "34 courses. These are the first 20." {
		t.Errorf("got %q", got)
	}
	items := 0
	for _, e := range shown {
		if e.Op == "add" && e.ID == "results" {
			items++
		}
	}
	if items != 20 {
		t.Errorf("%d results", items)
	}
	if href, _ := webtest.Find(shown, "attr", "link-1"); href.Text != "/course/4/" {
		t.Errorf("the second result goes to %q", href.Text)
	}
	before := fetches
	for q, want := range map[string]string{
		"  MOON   practice 100 ": "1 course", "xyz": "No course has these words", "": "", "   ": "", "ירח": "No course has these words", "גשר": "33 courses. These are the first 20.",
	} {
		typed(q)
		if got := text(s, "count"); got != want {
			t.Errorf("%q: got %q, want %q", q, got, want)
		}
	}
	typed("")
	s.Fire("lang", web.Event{Value: "he"})
	if got := text(s, "count"); got != "33 courses. These are the first 20." {
		t.Errorf("Hebrew: got %q", got)
	}
	s.Fire("lang", web.Event{})
	if first, _ := webtest.Find(s.Steps[len(s.Steps)-1].Effects, "show", "first"); !first.On {
		t.Errorf("the first courses are not back: %+v", s.Steps[len(s.Steps)-1].Effects)
	}
	if fetches != before {
		t.Error("the list was fetched again")
	}
}

// Find gives the same as asking each course on its own.
func TestFind(t *testing.T) {
	list := catalog(10000).Courses
	var texts []string
	for _, c := range list {
		texts = append(texts, search.Text(c))
	}
	for _, q := range []string{"", "moon", "sound air", "practice 9", "9999", "PUSH travels", "קשת", "קורס 50", "moon מאבן"} {
		for _, lang := range []string{"", "en", "he", "fr"} {
			var want []int
			for i, c := range list {
				ok := lang == "" || c.Lang == lang
				for w := range strings.FieldsSeq(q) {
					ok = ok && strings.Contains(strings.ToLower(c.Title+" "+c.Summary), strings.ToLower(w))
				}
				if ok {
					want = append(want, i)
				}
			}
			found, total := search.Find(list, texts, q, lang, 20)
			if total != len(want) || fmt.Sprint(found) != fmt.Sprint(want[:min(20, len(want))]) {
				t.Errorf("%q in %q: %d courses %v, want %d", q, lang, total, found, len(want))
			}
		}
	}
}

func BenchmarkFind(b *testing.B) {
	list := catalog(10000).Courses
	var texts []string
	for _, c := range list {
		texts = append(texts, search.Text(c))
	}
	for i := range b.N {
		search.Find(list, texts, "practice "+strconv.Itoa(i%100), "", 20)
	}
}
