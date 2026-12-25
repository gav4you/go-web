// Package lesson holds the state of a lesson page, and what its parts share.
//
// The page is made of four parts: page opens it, player plays the video, sync
// sends progress to a server, and scene shows a 3D model. The last three are
// downloaded when they are first needed.
package lesson

import (
	"encoding/json"
	"strconv"

	"github.com/gav4you/go-web/platform/internal/course"
	"github.com/gav4you/go-web/platform/web"
)

// Setup is the page's own data. The server or the export writes it.
type Setup struct {
	Course int    `json:"course"`
	Length int    `json:"length"` // of the video, in milliseconds
	Lines  []int  `json:"lines"`  // when each line of the transcript starts
	Lesson string `json:"lesson"` // where to fetch the course.Lesson
	// Progress is where to send progress. It is empty on a static host, where
	// the browser is the only store.
	Progress string `json:"progress"`
	// Stored is what the server had when it wrote the page.
	Stored course.Progress `json:"stored"`
	// Picture is shown when the browser can't draw the 3D model.
	Picture string `json:"picture"`
	Words   Words  `json:"words"`
}

// Words holds the messages in the language of the course.
type Words struct {
	Play      string `json:"play"`
	Continue  string `json:"continue"` // followed by a time
	Loading   string `json:"loading"`
	Slow      string `json:"slow"`    // follows Loading after some seconds
	Waiting   string `json:"waiting"` // while the video has to wait for data
	Playing   string `json:"playing"`
	Paused    string `json:"paused"`
	Ended     string `json:"ended"`
	Canceled  string `json:"canceled"`
	Failed    string `json:"failed"` // followed by a reason
	Newer     string `json:"newer"`
	NoVideo   string `json:"novideo"`
	Cut       string `json:"cut"`
	Again     string `json:"again"`
	Refused   string `json:"refused"`
	Blocked   string `json:"blocked"`
	Cleared   string `json:"cleared"`
	Elsewhere string `json:"elsewhere"`
	Unsent    string `json:"unsent"`
	Sending   string `json:"sending"`
	Sent      string `json:"sent"`
	Conflict  string `json:"conflict"`
	Phases    string `json:"phases"` // of the Moon, separated by commas
	Lit       string `json:"lit"`    // with {day} and {lit}
	Walked    string `json:"walked"` // with {turn}
	NoGL      string `json:"nogl"`
}

// Phase says what the player is doing.
type Phase int

const (
	Idle Phase = iota
	Loading
	Playing
	Paused
	Ended
	Failed
)

// State is everything the page remembers while it is open.
type State struct {
	Setup Setup
	Visit string // names this visit, to give every change a key of its own
	Phase Phase
	Asked bool   // the lesson's data is on its way
	Wrong bool   // the last answer was wrong, and so may be what the browser kept
	Ready bool   // the video has its files
	Tries int    // how often the video failed
	At    int    // position in milliseconds
	Line  int    // the line of the transcript that is marked, or -1
	Lang  string // of the captions, or empty

	Blocked bool // the browser stores nothing
	Now     course.Progress
	Changes int // number of changes made in this visit

	// Progress on a server.
	Unsent  bool            // Now has not reached the server
	Sending bool            // a change is on its way
	Held    bool            // nothing is sent until the person says so
	Base    int             // the version that the server had before Now
	Theirs  course.Progress // what another page stored in its place

	// The 3D model.
	Shown   bool // it is open
	Drawing bool // the browser can draw it
	Day     int  // since the new Moon
	Turn    int  // degrees that the viewer walked around the Moon
}

// Saved is what the browser stores between visits.
type Saved struct {
	Progress course.Progress `json:"progress"`
	Unsent   bool            `json:"unsent"`
	Base     int             `json:"base"`
}

// Say shows a message to the person. Screen readers read it out.
func Say(b *web.Browser, message string) { b.SetText("status", message) }

const (
	patience = 8000 // milliseconds to wait for the lesson's data
	slow     = 4000 // milliseconds after which people hear that it takes longer
)

// Load fetches what the player needs, unless it is there or on its way, and says
// so. The page calls it as soon as someone presses Play, so that the data and the
// player's code come at the same time.
func Load(s *State, b *web.Browser) {
	if s.Phase != Loading {
		s.Phase = Loading
		Say(b, s.Setup.Words.Loading)
		b.Enable("play", false)
		b.Show("cancel", true)
		b.Cancel("slow")
		b.After("slow", slow)
	}
	if s.Ready || s.Asked {
		return
	}
	s.Asked = true
	if s.Setup.Progress != "" && !s.Unsent {
		// There is nothing to send yet. But when somebody leaves in the first seconds,
		// it's too late to get the code that sends the place.
		b.Fire("send")
	}
	if s.Wrong {
		b.Refetch("lesson", s.Setup.Lesson, patience)
	} else {
		b.Fetch("lesson", s.Setup.Lesson, patience)
	}
}

// Change records a new position, here and for the server. A file can be a few
// milliseconds longer than its lesson.
func Change(s *State, b *web.Browser, at int, done bool) {
	at = min(at, s.Setup.Length)
	s.Changes++
	s.At = at
	s.Now = course.Progress{
		Course:   s.Setup.Course,
		Position: at,
		Done:     done,
		Version:  s.Now.Version + 1,
		Key:      s.Visit + "-" + strconv.Itoa(s.Changes),
	}
	s.Unsent = s.Setup.Progress != ""
	// Store it before anything is sent, so that closing the page loses nothing.
	Store(s, b)
	if s.Unsent && !s.Sending && !s.Held {
		b.Fire("send")
	}
}

// Store writes the current progress into the browser.
func Store(s *State, b *web.Browser) {
	if s.Blocked {
		return
	}
	data, _ := json.Marshal(Saved{Progress: s.Now, Unsent: s.Unsent, Base: s.Base})
	b.Save(string(data))
}

// Move takes the video to s.At, if it is there.
func Move(s *State, b *web.Browser) {
	if s.Ready {
		b.Fire("move")
	}
}

// Offer puts the right words on the Play button.
func Offer(s *State, b *web.Browser) {
	w := s.Setup.Words
	switch {
	case s.Phase == Failed:
		b.SetText("play", w.Again)
	case s.At > 0:
		b.SetText("play", w.Continue+" "+course.Clock(s.At))
	default:
		b.SetText("play", w.Play)
	}
	b.Show("clear", s.At > 0 || s.Now.Done)
}
