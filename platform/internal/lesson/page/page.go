// Package page opens a lesson page. Everything here is part of the opening
// download, so it holds no more than what the page shows before Play.
package page

import (
	"encoding/json"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/course"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson/player"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson/scene"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson/sync"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

// Page connects the elements of the page to the functions that handle them.
var Page = web.Page[lesson.State]{
	Open:    Open,
	Loading: Loading,
	Actions: []web.Action[lesson.State]{
		{Name: "clear", On: "click", ID: "clear", Do: Clear},
		{Name: "cancel", On: "click", ID: "cancel", Do: Cancel},
		{Name: "leave", On: "pagehide", Do: Leave},
		{Name: "elsewhere", On: "storage", Do: Elsewhere},
		{Name: "saved", Do: NotSaved},

		{Name: "play", On: "click", ID: "play", Do: player.Play},
		{Name: "lesson", Do: player.Arrived},
		{Name: "move", Do: player.Move},
		{Name: "refused", Do: player.Refused},
		{Name: "playing", On: "playing", ID: "video", Do: player.Playing},
		{Name: "paused", On: "pause", ID: "video", Do: player.Paused},
		{Name: "time", On: "timeupdate", ID: "video", Do: player.Time},
		{Name: "seeked", On: "seeked", ID: "video", Do: player.Seeked},
		{Name: "ended", On: "ended", ID: "video", Do: player.Ended},
		{Name: "broken", On: "error", ID: "video", Do: player.Broken},
		{Name: "keys", On: "keydown", ID: "video", Keys: "ArrowLeft ArrowRight", Do: player.Keys},
		{Name: "captions", On: "change", ID: "captions", Do: player.Captions},
		{Name: "captioned", Do: player.Captioned},
		{Name: "jump", On: "click", ID: "transcript", Do: player.Jump},

		{Name: "send", On: "click", ID: "send", Do: sync.Send},
		{Name: "stored", Do: sync.Stored},
		{Name: "theirs", On: "click", ID: "theirs", Do: sync.Theirs},
		{Name: "mine", On: "click", ID: "mine", Do: sync.Mine},

		{Name: "scene", On: "click", ID: "open-scene", Do: scene.Open},
		{Name: "surface", Do: scene.Surface},
		{Name: "earlier", On: "click", ID: "earlier", Do: scene.Earlier},
		{Name: "later", On: "click", ID: "later", Do: scene.Later},
		{Name: "day", On: "input", ID: "day", Do: scene.Day},
		{Name: "walk", On: "keydown", ID: "scene", Keys: "ArrowLeft ArrowRight ArrowUp ArrowDown Home End Escape", Do: scene.Keys},
		{Name: "close", On: "click", ID: "close-scene", Do: scene.Close},
	},
}

// Open shows where the person stopped last time.
func Open(s *lesson.State, b *web.Browser, start web.Start) {
	if err := json.Unmarshal([]byte(start.Data), &s.Setup); err != nil {
		panic("the page's own data can't be read: " + err.Error())
	}
	s.Visit = start.Visit
	s.Blocked = start.Blocked
	s.Line = -1
	s.Now = s.Setup.Stored
	s.Now.Course = s.Setup.Course
	s.Base = s.Now.Version
	if saved, ok := read(s, start.Saved); ok {
		// A change that never reached the server counts, even if the server moved
		// on since. The server says so when it is sent.
		unsent := saved.Unsent && s.Setup.Progress != "" && saved.Progress != s.Now
		if unsent {
			s.Unsent = true
			s.Base = saved.Base
		}
		if unsent || saved.Progress.Version > s.Now.Version {
			s.Now = saved.Progress
		}
	}
	s.At = s.Now.Position
	w := s.Setup.Words
	if s.Blocked {
		lesson.Say(b, w.Blocked)
	}
	if s.Unsent {
		b.SetText("server", w.Unsent)
		b.Show("send", true)
	}
	lesson.Offer(s, b)
	b.Enable("play", true)
}

// read reads what the browser stored. It may be old, from another version of
// the page or changed by hand, so it only counts when it makes sense.
func read(s *lesson.State, text string) (lesson.Saved, bool) {
	var saved lesson.Saved
	if text == "" {
		return saved, false
	}
	err := json.Unmarshal([]byte(text), &saved)
	p := saved.Progress
	return saved, err == nil && p.Course == s.Setup.Course && p.Valid(s.Setup.Length)
}

// Elsewhere runs when another tab stored a new position for this lesson.
func Elsewhere(s *lesson.State, b *web.Browser, e web.Event) {
	saved, ok := read(s, e.Value)
	if !ok || s.Setup.Progress != "" || saved.Progress.Version < s.Now.Version {
		return
	}
	if s.Phase == lesson.Playing {
		s.Now.Version = saved.Progress.Version // the next change here is newer
		return
	}
	s.Now = saved.Progress
	s.At = s.Now.Position
	lesson.Move(s, b)
	lesson.Offer(s, b)
	lesson.Say(b, s.Setup.Words.Elsewhere)
}

// Leave keeps the place when the page is closed or left while the video plays.
func Leave(s *lesson.State, b *web.Browser, e web.Event) {
	if s.Phase == lesson.Playing && s.At != s.Now.Position {
		lesson.Change(s, b, s.At, s.Now.Done)
	}
}

// Loading runs while code for a feature is on its way, and when it failed.
func Loading(s *lesson.State, b *web.Browser, load web.Load) {
	w := s.Setup.Words
	switch load.Feature {
	case "sync":
		if load.Failed {
			s.Held = true
			b.SetText("server", w.Unsent+" "+load.Reason)
			b.Show("send", true)
		}
		return
	case "scene":
		if load.Failed {
			b.SetText("scene-status", w.Failed+" "+load.Reason)
		} else {
			b.SetText("scene-status", w.Loading)
		}
		return
	}
	if load.Failed {
		b.Cancel("lesson")
		s.Asked = false
		s.Phase = lesson.Failed
		lesson.Say(b, w.Failed+" "+load.Reason)
		b.Show("cancel", false)
		b.Enable("play", true)
		lesson.Offer(s, b)
		return
	}
	s.Phase = lesson.Loading
	lesson.Say(b, w.Loading)
	b.Enable("play", false)
	b.Show("cancel", true)
	lesson.Ask(s, b)
}

// Cancel gives up on a Play that has not started. Whatever still arrives for it
// is ignored.
func Cancel(s *lesson.State, b *web.Browser, e web.Event) {
	if s.Phase != lesson.Loading {
		return
	}
	b.Cancel("play")
	b.Cancel("jump")
	b.Cancel("lesson")
	s.Asked = false
	s.Phase = lesson.Idle
	lesson.Say(b, s.Setup.Words.Canceled)
	b.Show("cancel", false)
	b.Enable("play", true)
	lesson.Offer(s, b)
	b.Focus("play")
}

// Clear forgets the position.
func Clear(s *lesson.State, b *web.Browser, e web.Event) {
	if s.Setup.Progress != "" {
		lesson.Change(s, b, 0, false)
	} else {
		s.Now = course.Progress{Course: s.Setup.Course}
		s.At = 0
		b.Forget()
	}
	lesson.Move(s, b)
	lesson.Offer(s, b)
	lesson.Say(b, s.Setup.Words.Cleared)
	b.Focus("play")
}

// NotSaved runs when the browser refuses to store something.
func NotSaved(s *lesson.State, b *web.Browser, e web.Event) {
	s.Blocked = true
	lesson.Say(b, s.Setup.Words.Blocked)
}
