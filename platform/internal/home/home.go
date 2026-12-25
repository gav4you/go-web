// Package home holds the state of the home page, and what its parts share.
//
// The first courses are part of the page. The full list is only fetched when
// someone starts to search.
package home

import (
	"github.com/gav4you/go-web/platform/internal/course"
	"github.com/gav4you/go-web/platform/web"
)

// Setup is the page's own data.
type Setup struct {
	Catalog string `json:"catalog"` // where to fetch the list of all courses
	Course  string `json:"course"`  // the address of a course, without its number
	Total   int    `json:"total"`
}

// State is everything the page remembers while it is open.
type State struct {
	Setup Setup
	Query string
	Lang  string // only courses in this language, or "" for all
	Asked bool   // the list is on its way
	Wrong bool   // the last answer was wrong, and so may be what the browser kept
	List  []course.Entry
	Texts []string // what each entry is searched by
}

const (
	patience = 15000 // milliseconds to wait for the list
	slow     = 4000  // milliseconds after which people hear that it takes longer
)

// Load fetches the list of courses, unless it is on its way, and says so. The page
// calls it as soon as someone starts to type, so that the list and the search's
// code come at the same time.
func Load(s *State, b *web.Browser) {
	if s.Asked {
		return
	}
	s.Asked = true
	b.SetText("count", "Loading the search")
	b.After("slow", slow)
	if s.Wrong {
		b.Refetch("catalog", s.Setup.Catalog, patience)
	} else {
		b.Fetch("catalog", s.Setup.Catalog, patience)
	}
}
