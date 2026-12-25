// Package home holds the state of the home page, and what its parts share.
//
// The first courses are part of the page. The full list is only fetched when
// someone starts to search.
package home

import "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/course"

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
