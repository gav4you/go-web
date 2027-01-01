// Package film plays a film with package media, and writes down what it hears.
package film

import (
	"strconv"
	"strings"

	"PLATFORM/web"
	"PLATFORM/web/media"
)

type State struct {
	Said []string
	At   int
}

func say(s *State, b *web.Browser, text string) {
	s.Said = append(s.Said, text)
	b.SetText("out", strings.Join(s.Said, ", "))
}

func open(s *State, b *web.Browser, start web.Start) {}

// place gets the place in milliseconds that somebody has written down.
func place(s *State, b *web.Browser, e web.Event) { s.At, _ = strconv.Atoi(e.Value) }

func play(s *State, b *web.Browser, e web.Event)  { media.Play(b, "film") }
func pause(s *State, b *web.Browser, e web.Event) { media.Pause(b, "film") }
func seek(s *State, b *web.Browser, e web.Event)  { media.Seek(b, "film", s.At) }

func again(s *State, b *web.Browser, e web.Event) {
	media.Load(b, "film")
	media.Play(b, "film")
}

func english(s *State, b *web.Browser, e web.Event) { media.Captions(b, "film", "en") }

// These hear what the film does. Its place is in e.Num, in milliseconds.
func does(s *State, b *web.Browser, e web.Event) {
	b.SetText("place", strconv.Itoa(e.Num))
	say(s, b, e.Name)
}

func moves(s *State, b *web.Browser, e web.Event) { b.SetText("place", strconv.Itoa(e.Num)) }

func fails(s *State, b *web.Browser, e web.Event) {
	b.SetText("place", strconv.Itoa(e.Num))
	say(s, b, e.Name+": "+e.Body)
}

func captioned(s *State, b *web.Browser, e web.Event) {
	if e.Value == "" {
		say(s, b, "no captions")
		return
	}
	say(s, b, "captions in "+e.Value)
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "at", On: "input", ID: "at", Do: place},
	{Name: "play", On: "click", ID: "play", Do: play},
	{Name: "pause", On: "click", ID: "pause", Do: pause},
	{Name: "seek", On: "click", ID: "seek", Do: seek},
	{Name: "again", On: "click", ID: "again", Do: again},
	{Name: "english", On: "click", ID: "english", Do: english},
	{Name: "playing", Do: does},
	{Name: "waiting", Do: does},
	{Name: "paused", Do: does},
	{Name: "time", Do: moves},
	{Name: "seeked", Do: does},
	{Name: "ended", Do: does},
	{Name: "broken", Do: fails},
	{Name: "refused", Do: fails},
	{Name: "captioned", Do: captioned},
}}
