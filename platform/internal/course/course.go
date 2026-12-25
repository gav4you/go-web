// Package course is the model of the demonstration site: courses with one
// lesson each, and how far someone is in them. The native server, the static
// export and the browser all use these types.
//
// All courses are invented.
package course

// Course is one course.
type Course struct {
	ID      int
	Lang    string // the language of the text, "en" or "he"
	Title   string
	Summary string
	Lines   []Line
	Clip    Clip
	Scene   string // the 3D model that goes with it, or ""
}

// Line is one sentence of the lesson and the time it belongs to.
type Line struct {
	At   int // milliseconds
	Text string
}

// Clip names the files of a video, without their extension.
type Clip struct {
	Name   string
	Length int // milliseconds
}

// Lesson is what the player needs. It is fetched when someone presses Play.
type Lesson struct {
	Course   int     `json:"course"`
	Sources  []File  `json:"sources"`
	Captions []Track `json:"captions"`
}

// File is one version of a video.
type File struct {
	URL  string `json:"url"`
	Type string `json:"type"`
}

// Track is a set of captions in one language.
type Track struct {
	URL   string `json:"url"`
	Lang  string `json:"lang"`
	Label string `json:"label"`
}

// Catalog is the list of all courses. It is only fetched for a search.
type Catalog struct {
	Courses []Entry `json:"courses"`
}

// Entry is what the list knows about a course.
type Entry struct {
	ID      int    `json:"id"`
	Lang    string `json:"lang"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
}

// Direction returns the direction in which a language is written.
func Direction(lang string) string {
	if lang == "he" {
		return "rtl"
	}
	return "ltr"
}
