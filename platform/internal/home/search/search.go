// Package search finds courses by their words. It is downloaded when someone
// starts to type.
package search

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/course"
	"github.com/gav4you/go-web/platform/internal/home"
	"github.com/gav4you/go-web/platform/web"
)

const (
	patience = 15000 // milliseconds to wait for the list
	slow     = 4000  // milliseconds after which people hear that it takes longer
	most     = 20    // results to show
)

// Type runs for every change of the search field.
func Type(s *home.State, b *web.Browser, e web.Event) {
	s.Query = e.Value
	update(s, b)
}

// Choose limits the results to one language.
func Choose(s *home.State, b *web.Browser, e web.Event) {
	s.Lang = e.Value
	update(s, b)
}

func update(s *home.State, b *web.Browser) {
	if len(s.List) > 0 {
		show(s, b)
		return
	}
	if s.Asked {
		return
	}
	s.Asked = true
	b.SetText("count", "Loading the list of courses")
	b.After("slow", slow)
	if s.Wrong {
		b.Refetch("catalog", s.Setup.Catalog, patience)
	} else {
		b.Fetch("catalog", s.Setup.Catalog, patience)
	}
}

// Slow runs when the list has not arrived for some seconds.
func Slow(s *home.State, b *web.Browser, e web.Event) {
	b.SetText("count", "Loading the list of courses takes longer than usual")
}

// Arrived gets the list of all courses.
func Arrived(s *home.State, b *web.Browser, e web.Event) {
	b.Cancel("slow")
	s.Asked = false
	var c course.Catalog
	err := json.Unmarshal([]byte(e.Body), &c)
	s.Wrong = !e.OK || err != nil
	if s.Wrong {
		reason := e.Body
		if e.Status != 0 {
			reason = "HTTP " + strconv.Itoa(e.Status)
		}
		b.SetText("count", "The list of courses did not load: "+reason+". Type again to try once more.")
		return
	}
	s.List = c.Courses
	for _, c := range s.List {
		s.Texts = append(s.Texts, Text(c))
	}
	show(s, b)
}

// Text returns what an entry is searched by.
func Text(c course.Entry) string {
	return strings.ToLower(c.Title + " " + c.Summary)
}

// Find returns the positions in list of the courses that contain every word of
// the query, and how many there are in total.
func Find(list []course.Entry, texts []string, query, lang string, limit int) ([]int, int) {
	words := strings.Fields(strings.ToLower(query))
	var found []int
	total := 0
next:
	for i, c := range list {
		if lang != "" && c.Lang != lang {
			continue
		}
		for _, w := range words {
			if !strings.Contains(texts[i], w) {
				continue next
			}
		}
		total++
		if len(found) < limit {
			found = append(found, i)
		}
	}
	return found, total
}

func show(s *home.State, b *web.Browser) {
	searching := strings.TrimSpace(s.Query) != "" || s.Lang != ""
	b.Show("first", !searching)
	b.Show("results", searching)
	b.Empty("results")
	if !searching {
		b.SetText("count", "")
		return
	}
	found, total := Find(s.List, s.Texts, s.Query, s.Lang, most)
	switch {
	case total == 0:
		b.SetText("count", "No course has these words")
	case total == 1:
		b.SetText("count", "1 course")
	case total > most:
		b.SetText("count", strconv.Itoa(total)+" courses. These are the first "+strconv.Itoa(most)+".")
	default:
		b.SetText("count", strconv.Itoa(total)+" courses")
	}
	for i, at := range found {
		c := s.List[at]
		n := strconv.Itoa(i)
		b.Add("results", "li", "item-"+n)
		b.Add("item-"+n, "a", "link-"+n)
		b.SetAttr("link-"+n, "href", s.Setup.Course+strconv.Itoa(c.ID)+"/")
		b.SetAttr("link-"+n, "lang", c.Lang)
		b.SetAttr("link-"+n, "dir", course.Direction(c.Lang))
		b.SetText("link-"+n, c.Title)
		b.Add("item-"+n, "p", "about-"+n)
		b.SetAttr("about-"+n, "lang", c.Lang)
		b.SetAttr("about-"+n, "dir", course.Direction(c.Lang))
		b.SetText("about-"+n, c.Summary)
	}
}
