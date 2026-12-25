package scene

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/lesson"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web/webtest"
)

const names = "New Moon,Waxing crescent,First quarter,Waxing gibbous,Full Moon,Waning gibbous,Last quarter,Waning crescent"

func open(ok bool) (*lesson.State, *web.Browser) {
	s, b := new(lesson.State), new(web.Browser)
	s.Setup.Picture = "phases.webp"
	s.Setup.Words = lesson.Words{Phases: names, Lit: "Day {day}: {lit}%.", Walked: "From {turn} degrees.", NoGL: "A picture"}
	Open(s, b, web.Event{})
	b.Take()
	Surface(s, b, web.Event{OK: ok, Body: "no WebGL 2"})
	return s, b
}

// The Moon's bright part follows from the angle between the Sun and the Earth.
func TestLit(t *testing.T) {
	for day, got := range lit {
		want := 50 * (1 - math.Cos(2*math.Pi*float64(day)*100/month))
		if math.Abs(float64(got)-want) > 0.51 {
			t.Errorf("day %d: %d%%, want %.2f%%", day, got, want)
		}
	}
}

func TestPhase(t *testing.T) {
	list := strings.Split(names, ",")
	for day, want := range map[int]string{0: "New Moon", 1: "New Moon", 2: "Waxing crescent", 7: "First quarter", 11: "Waxing gibbous", 15: "Full Moon", 18: "Waning gibbous", 22: "Last quarter", 26: "Waning crescent", 29: "New Moon"} {
		if got := list[Phase(day)]; got != want {
			t.Errorf("day %d: %s, want %s", day, got, want)
		}
	}
}

func TestKeys(t *testing.T) {
	s, b := open(true)
	for _, c := range []struct {
		key       string
		day, turn int
	}{
		{"ArrowLeft", 0, 0}, {"ArrowRight", 1, 0}, {"ArrowRight", 2, 0}, {"End", 29, 0}, {"ArrowRight", 29, 0}, {"ArrowLeft", 28, 0},
		{"Home", 0, 0}, {"ArrowDown", 0, 345}, {"ArrowUp", 0, 0}, {"ArrowUp", 0, 15}, {"x", 0, 15},
	} {
		b.Take()
		Keys(s, b, web.Event{Value: c.key})
		if s.Day != c.day || s.Turn != c.turn {
			t.Errorf("%s: day %d, turn %d; want %d and %d", c.key, s.Day, s.Turn, c.day, c.turn)
		}
		if c.key == "x" {
			continue
		}
		list := b.Take()
		value, _ := webtest.Find(list, "value", "day")
		drawn, ok := webtest.Find(list, "gl.draw", "view")
		if value.Text != strconv.Itoa(c.day) || !ok || drawn.List[0] != float64(c.day)*100/2953 || drawn.List[1] != float64(c.turn)/360 {
			t.Errorf("%s: the slider got %q and the picture %v", c.key, value.Text, drawn.List)
		}
	}
	Keys(s, b, web.Event{Value: "Escape"})
	list := b.Take()
	if _, ok := webtest.Find(list, "gl.close", "view"); !ok || s.Shown {
		t.Error("Escape didn't close the model")
	}
	if e := list[len(list)-1]; e.Op != "focus" || e.ID != "open-scene" {
		t.Errorf("the focus went to %+v", e)
	}
	Close(s, b, web.Event{})
	Surface(s, b, web.Event{OK: true}) // a late answer
	if list := b.Take(); len(list) > 0 {
		t.Errorf("a closed model asked for %+v", list)
	}
}

func TestDay(t *testing.T) {
	s, b := open(true)
	for value, want := range map[string]int{"0": 0, "14": 14, "29": 29, "30": 29, "-1": 0} {
		Day(s, b, web.Event{Value: value})
		if s.Day != want {
			t.Errorf("%q: day %d, want %d", value, s.Day, want)
		}
	}
	Day(s, b, web.Event{Value: "14"})
	b.Take()
	Day(s, b, web.Event{Value: "x"})
	if list := b.Take(); len(list) > 0 || s.Day != 14 {
		t.Errorf("a wrong value asked for %+v", list)
	}
}

// Without WebGL a picture takes the model's place, and the text still follows
// the day.
func TestPicture(t *testing.T) {
	s, b := open(false)
	list := b.Take()
	src, _ := webtest.Find(list, "attr", "picture")
	why, _ := webtest.Find(list, "text", "scene-status")
	view, _ := webtest.Find(list, "show", "view")
	if src.Text != "phases.webp" || why.Text != "A picture (no WebGL 2)" || view.On {
		t.Errorf("got %+v, %+v, %+v", src, why, view)
	}
	for range 7 {
		Later(s, b, web.Event{})
	}
	Keys(s, b, web.Event{Value: "ArrowUp"})
	list = b.Take()
	if _, ok := webtest.Find(list, "gl.draw", "view"); ok {
		t.Error("something was drawn")
	}
	if text := list[len(list)-1]; text.Text != "First quarter. Day 7: 46%." {
		t.Errorf("got %+v", text)
	}
	// The graphics card can also stop later.
	s, b = open(true)
	b.Take()
	Surface(s, b, web.Event{Body: "the graphics card stopped"})
	if _, ok := webtest.Find(b.Take(), "attr", "picture"); !ok || s.Drawing {
		t.Error("the picture didn't take over")
	}
}
