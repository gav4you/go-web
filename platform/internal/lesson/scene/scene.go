// Package scene shows the Moon as a 3D model. It is downloaded when someone
// opens the model, and playing the video never asks for it.
package scene

import (
	"strconv"
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web/gl"
)

const (
	month = 2953 // hundredths of a day from one new Moon to the next
	last  = 29   // the last day that the model shows
	step  = 15   // degrees that one key press walks around the Moon
)

// lit is how much of the side that faces the Earth is bright on each day, in
// percent.
var lit = [last + 1]int{0, 1, 4, 10, 17, 26, 36, 46, 57, 67, 76, 85, 92, 97, 99, 100, 98, 94, 89, 81, 72, 62, 52, 41, 31, 21, 13, 7, 3, 0}

// Open shows the model.
func Open(s *lesson.State, b *web.Browser, e web.Event) {
	if s.Shown {
		return
	}
	s.Shown = true
	s.Turn = 0
	b.SetText("scene-status", "")
	b.Show("open-scene", false)
	b.Show("scene", true)
	b.Show("view", true)
	b.Show("picture", false)
	gl.Open(b, "view", shader)
	b.Focus("view")
}

// Surface says whether the browser can draw. If it can't, a picture takes the
// place of the model. The rest works without it.
func Surface(s *lesson.State, b *web.Browser, e web.Event) {
	if !s.Shown {
		return
	}
	s.Drawing = e.OK
	if !e.OK {
		b.SetText("scene-status", s.Setup.Words.NoGL+" ("+e.Body+")")
		b.Show("view", false)
		b.SetAttr("picture", "src", s.Setup.Picture)
		b.Show("picture", true)
		b.Focus("day")
	}
	draw(s, b)
}

// Day moves the slider to another day.
func Day(s *lesson.State, b *web.Browser, e web.Event) {
	day, err := strconv.Atoi(e.Value)
	if err != nil {
		return
	}
	set(s, b, day)
}

// Earlier goes back one day.
func Earlier(s *lesson.State, b *web.Browser, e web.Event) { set(s, b, s.Day-1) }

// Later goes on one day.
func Later(s *lesson.State, b *web.Browser, e web.Event) { set(s, b, s.Day+1) }

// Keys works everywhere in the model.
func Keys(s *lesson.State, b *web.Browser, e web.Event) {
	switch e.Value {
	case "ArrowLeft":
		set(s, b, s.Day-1)
	case "ArrowRight":
		set(s, b, s.Day+1)
	case "Home":
		set(s, b, 0)
	case "End":
		set(s, b, last)
	case "ArrowUp":
		s.Turn = (s.Turn + step) % 360
		draw(s, b)
	case "ArrowDown":
		s.Turn = (s.Turn + 360 - step) % 360
		draw(s, b)
	case "Escape":
		Close(s, b, e)
	}
}

func set(s *lesson.State, b *web.Browser, day int) {
	s.Day = max(0, min(day, last))
	draw(s, b)
}

// Phase returns which of the eight phases of the Moon belongs to a day.
func Phase(day int) int { return (day*800 + month/2) / month % 8 }

func draw(s *lesson.State, b *web.Browser) {
	w := s.Setup.Words
	day := strconv.Itoa(s.Day)
	b.SetValue("day", day)
	text := strings.Split(w.Phases, ",")[Phase(s.Day)]
	text += ". " + strings.ReplaceAll(strings.ReplaceAll(w.Lit, "{day}", day), "{lit}", strconv.Itoa(lit[s.Day]))
	if s.Turn != 0 && s.Drawing {
		text += " " + strings.ReplaceAll(w.Walked, "{turn}", strconv.Itoa(s.Turn))
	}
	b.SetText("phase", text)
	if s.Drawing {
		age := float64(s.Day) * 100 / month
		gl.Draw(b, "view", []float64{age, float64(s.Turn) / 360})
	}
}

// Close removes the model and frees the graphics card.
func Close(s *lesson.State, b *web.Browser, e web.Event) {
	if !s.Shown {
		return
	}
	s.Shown = false
	s.Drawing = false
	gl.Close(b, "view")
	b.Show("scene", false)
	b.Show("open-scene", true)
	b.Focus("open-scene")
}
