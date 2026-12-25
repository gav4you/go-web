// Package sync sends progress to a server. It is downloaded when there is
// something to send, so a page on a static host never asks for it.
//
// One change is on its way at a time. Nothing is sent again by itself: after a
// failure the person decides, and the change keeps its key, so that a server
// that did get it the first time doesn't count it twice.
package sync

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/course"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

const patience = 8000 // milliseconds to wait for the server

// Send sends the newest change, as the one that follows what the server had.
func Send(s *lesson.State, b *web.Browser, e web.Event) {
	if s.Sending || !s.Unsent {
		return
	}
	s.Held = false
	s.Sending = true
	s.Now.Version = s.Base + 1
	lesson.Store(s, b)
	if e.ID != "" { // someone pressed a button, so say that it did something
		b.SetText("server", s.Setup.Words.Sending)
	}
	b.Show("send", false)
	body, _ := json.Marshal(s.Now)
	b.Put("stored", s.Setup.Progress, string(body), patience)
}

// Stored gets the server's answer. Both a stored change and a conflict come with
// what the server has now.
func Stored(s *lesson.State, b *web.Browser, e web.Event) {
	s.Sending = false
	var now course.Progress
	err := json.Unmarshal([]byte(e.Body), &now)
	known := err == nil && now.Course == s.Setup.Course && now.Version > s.Base
	w := s.Setup.Words
	switch {
	case known && e.OK && now.Key == s.Now.Key:
		s.Base = now.Version
		s.Unsent = false
		lesson.Store(s, b)
		b.SetText("server", w.Sent)
	case known && (e.OK || e.Status == 409 && strings.HasPrefix(now.Key, s.Visit+"-")):
		// The server has an earlier change of this page. The page moved on while
		// that one was on its way, or its answer got lost.
		s.Base = now.Version
		Send(s, b, e)
	case known && e.Status == 409:
		s.Held = true
		s.Theirs = now
		b.SetText("server", w.Conflict+" "+course.Clock(now.Position))
		b.Show("theirs", true)
		b.Show("mine", true)
	default:
		s.Held = true
		reason := e.Body
		if e.Status != 0 {
			reason = "HTTP " + strconv.Itoa(e.Status)
		}
		b.SetText("server", w.Unsent+" "+reason)
		b.Show("send", true)
	}
}

// Theirs continues where another page stopped.
func Theirs(s *lesson.State, b *web.Browser, e web.Event) {
	settle(s, b)
	s.Now = s.Theirs
	s.At = s.Theirs.Position
	s.Unsent = false
	lesson.Store(s, b)
	lesson.Move(s, b)
	lesson.Offer(s, b)
	b.SetText("server", s.Setup.Words.Sent)
}

// Mine keeps the place of this page, as a change that follows the other one.
func Mine(s *lesson.State, b *web.Browser, e web.Event) {
	settle(s, b)
	Send(s, b, e)
}

func settle(s *lesson.State, b *web.Browser) {
	s.Held = false
	s.Base = s.Theirs.Version
	b.Show("theirs", false)
	b.Show("mine", false)
}
