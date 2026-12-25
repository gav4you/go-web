// Package player plays the video of a lesson. It is downloaded the first time
// someone presses Play or picks a line of the transcript.
package player

import (
	"encoding/json"
	"strconv"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/course"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web/media"
)

const (
	saving = 2000 // milliseconds of video between two saves
	step   = 5000 // milliseconds that an arrow key skips
	last   = 1000 // milliseconds before the end of the lesson from which it counts as over
)

// Play starts the video, or fetches what it needs first.
func Play(s *lesson.State, b *web.Browser, e web.Event) {
	if s.Ready {
		start(s, b)
		return
	}
	s.Phase = lesson.Loading
	lesson.Say(b, s.Setup.Words.Loading)
	b.Enable("play", false)
	b.Show("cancel", true)
	lesson.Ask(s, b)
}

func start(s *lesson.State, b *web.Browser) {
	media.Seek(b, "video", s.At)
	media.Play(b, "video")
	b.Focus("video")
}

// Arrived gets the lesson's data and hands the files to the browser's player.
func Arrived(s *lesson.State, b *web.Browser, e web.Event) {
	s.Asked = false
	s.Wrong = true
	b.Show("cancel", false)
	if !e.OK {
		reason := e.Body
		if e.Status != 0 {
			reason = "HTTP " + strconv.Itoa(e.Status)
		}
		wrong(s, b, reason)
		return
	}
	var l course.Lesson
	if err := json.Unmarshal([]byte(e.Body), &l); err != nil {
		wrong(s, b, err.Error())
		return
	}
	if l.Course != s.Setup.Course || len(l.Sources) == 0 {
		wrong(s, b, "wrong data")
		return
	}
	s.Wrong = false
	if s.Tries == 0 {
		// The page itself has no video element, because Safari shows it much later
		// with one: 1.7 seconds after someone left a lesson that was playing.
		b.Add("screen", "video", "video")
		b.SetAttr("video", "aria-labelledby", "title")
		b.SetAttr("video", "playsinline", "")
		b.SetAttr("video", "preload", "none")
		b.SetAttr("video", "tabindex", "0")
	}
	for i, t := range l.Captions {
		id := "track-" + strconv.Itoa(i)
		b.Add("video", "track", id)
		b.SetAttr(id, "kind", "captions")
		b.SetAttr(id, "srclang", t.Lang)
		b.SetAttr(id, "label", t.Label)
		b.SetAttr(id, "src", t.URL)
	}
	for i := range l.Sources {
		// The browser takes the first file that it can play. After a failure the next
		// one goes first, and all have new addresses, because the browser may have
		// kept a damaged file, or the answer that one is missing.
		f := l.Sources[(i+s.Tries)%len(l.Sources)]
		id := "source-" + strconv.Itoa(i)
		b.Add("video", "source", id)
		b.SetAttr(id, "type", f.Type)
		if s.Tries > 0 {
			f.URL += "?retry=" + strconv.Itoa(s.Tries)
		}
		b.SetAttr(id, "src", f.URL)
	}
	media.Load(b, "video")
	media.Captions(b, "video", s.Lang)
	s.Ready = true
	b.Show("poster", false)
	b.Show("video", true)
	b.Enable("captions", true)
	start(s, b)
}

func wrong(s *lesson.State, b *web.Browser, reason string) {
	fail(s, b, s.Setup.Words.Failed+" "+reason)
}

func fail(s *lesson.State, b *web.Browser, message string) {
	s.Phase = lesson.Failed
	lesson.Say(b, message)
	b.Show("play", true)
	b.Enable("play", true)
	lesson.Offer(s, b)
}

// Move takes the video to a place that was chosen outside of it.
func Move(s *lesson.State, b *web.Browser, e web.Event) { media.Seek(b, "video", s.At) }

// Playing runs when the picture moves.
func Playing(s *lesson.State, b *web.Browser, e web.Event) {
	if !s.Ready {
		return
	}
	s.Phase = lesson.Playing
	lesson.Say(b, s.Setup.Words.Playing)
	b.Show("play", false)
	b.Show("clear", false)
	// Safari needs a tenth of a second for its controls. Before this, that would
	// delay the answer to the press on Play.
	b.SetAttr("video", "controls", "")
}

// Refused runs when the browser wants another press before it plays.
func Refused(s *lesson.State, b *web.Browser, e web.Event) {
	s.Phase = lesson.Paused
	lesson.Say(b, s.Setup.Words.Refused)
	b.Show("play", true)
	b.Enable("play", true)
	lesson.Offer(s, b)
}

// Paused keeps the exact place. The video can also be paused before its first
// picture, when it isn't at that place yet.
func Paused(s *lesson.State, b *web.Browser, e web.Event) {
	if s.Phase != lesson.Playing && s.Phase != lesson.Loading {
		return
	}
	if s.Phase == lesson.Playing && e.Num < s.Setup.Length && e.Num != s.Now.Position {
		lesson.Change(s, b, e.Num, s.Now.Done)
	}
	s.Phase = lesson.Paused
	lesson.Say(b, s.Setup.Words.Paused)
	b.Show("play", true)
	b.Enable("play", true)
	lesson.Offer(s, b)
}

// Time follows the video.
func Time(s *lesson.State, b *web.Browser, e web.Event) {
	if s.Phase != lesson.Playing {
		return
	}
	mark(s, b, e.Num)
	s.At = e.Num
	if d := e.Num - s.Now.Position; d >= saving || d < 0 {
		lesson.Change(s, b, e.Num, s.Now.Done)
	}
}

// Seeked keeps a place that was chosen by hand.
func Seeked(s *lesson.State, b *web.Browser, e web.Event) {
	mark(s, b, e.Num)
	if s.Phase == lesson.Paused && e.Num != s.At && e.Num <= s.Setup.Length {
		lesson.Change(s, b, e.Num, s.Now.Done)
		lesson.Offer(s, b)
	}
}

// mark marks the line of the transcript that belongs to a position.
func mark(s *lesson.State, b *web.Browser, at int) {
	line := -1
	for i, start := range s.Setup.Lines {
		if start <= at {
			line = i
		}
	}
	if line == s.Line {
		return
	}
	if s.Line >= 0 {
		b.RemoveAttr("line-"+strconv.Itoa(s.Line), "aria-current")
	}
	if line >= 0 {
		b.SetAttr("line-"+strconv.Itoa(line), "aria-current", "true")
	}
	s.Line = line
}

// Ended marks the lesson as done.
func Ended(s *lesson.State, b *web.Browser, e web.Event) {
	if !s.Ready {
		return
	}
	if e.Num < s.Setup.Length-last {
		Broken(s, b, e) // the rest of the file is missing
		return
	}
	finish(s, b)
}

func finish(s *lesson.State, b *web.Browser) {
	s.Phase = lesson.Ended
	lesson.Change(s, b, 0, true)
	lesson.Say(b, s.Setup.Words.Ended)
	b.Show("play", true)
	b.Enable("play", true)
	lesson.Offer(s, b)
}

// Broken runs when the browser can't play any of the files, or can't go on.
func Broken(s *lesson.State, b *web.Browser, e web.Event) {
	if !s.Ready {
		return // it says the same thing in several ways
	}
	s.Ready = false
	s.Wrong = true
	s.Tries++
	// Firefox would play what it still has, and then say that the video ended.
	b.Empty("video")
	media.Load(b, "video")
	b.Show("video", false)
	b.Show("poster", true)
	if s.Phase == lesson.Loading && e.Num == 0 {
		wrong(s, b, s.Setup.Words.NoVideo)
		return
	}
	if s.Phase == lesson.Playing && e.Num >= s.Setup.Length-last {
		finish(s, b) // Safari's engine can fail on the last picture
		return
	}
	// This is where it stopped, or where the person skipped to.
	if e.Num > 0 && e.Num != s.Now.Position {
		lesson.Change(s, b, e.Num, s.Now.Done)
	}
	fail(s, b, s.Setup.Words.Cut)
}

// Keys skips with the arrow keys.
func Keys(s *lesson.State, b *web.Browser, e web.Event) {
	at := s.At + step
	if e.Value == "ArrowLeft" {
		at = s.At - step
	}
	at = max(0, min(at, s.Setup.Length))
	s.At = at
	media.Seek(b, "video", at)
}

// Captions switches the language of the captions.
func Captions(s *lesson.State, b *web.Browser, e web.Event) {
	s.Lang = e.Value
	media.Captions(b, "video", s.Lang)
}

// Captioned follows the browser when it switches the captions itself.
func Captioned(s *lesson.State, b *web.Browser, e web.Event) {
	s.Lang = e.Value
	b.SetValue("captions", s.Lang)
}

// Jump plays from a line of the transcript.
func Jump(s *lesson.State, b *web.Browser, e web.Event) {
	at, err := strconv.Atoi(e.Value)
	if err != nil || at < 0 || at > s.Setup.Length {
		return // a click between two lines
	}
	s.At = at
	Play(s, b, e)
}
