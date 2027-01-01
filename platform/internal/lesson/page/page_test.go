package page_test

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/api"
	"github.com/gav4you/go-web/platform/internal/client"
	"github.com/gav4you/go-web/platform/internal/course"
	"github.com/gav4you/go-web/platform/internal/lesson"
	"github.com/gav4you/go-web/platform/internal/lesson/page"
	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/webtest"
)

// sites holds the static site and the one of the native server.
var sites = sync.OnceValues(func() (list [2]*client.Site, err error) {
	prog, err := emit.Load("../../..", client.Sources...)
	if err != nil {
		return list, err
	}
	for i := range list {
		if list[i], err = client.New(prog, client.Options{Courses: 3, Native: i == 1}); err != nil {
			return list, err
		}
	}
	return list, nil
})

func site(t *testing.T, native bool) *client.Site {
	t.Helper()
	list, err := sites()
	if err != nil {
		t.Fatal(err)
	}
	if native {
		return list[1]
	}
	return list[0]
}

// disk is what a browser keeps for one lesson. Its tabs share it.
type disk struct {
	text    string
	blocked bool
}

// request is a request that waits for an answer.
type request struct {
	action string
	r      *http.Request
}

// tab is an open lesson, with the parts of a browser that the page works with.
type tab struct {
	*webtest.Session[lesson.State]
	disk   *disk
	server http.Handler
	out    []request
	seen   int               // steps whose requests are carried out
	text   map[string]string // of each element that was set
	hidden map[string]bool
	attr   map[string]string // "element attribute"
	media  []web.Effect
	puts   int
	asked  int
}

var (
	data   = regexp.MustCompile(`(?s)id="goweb-data">(.*?)</script>`)
	hidden = regexp.MustCompile(`<[a-z]+ id="([^"]+)"[^>]* hidden[ >]`)
)

// open opens the page of course 1, or of another one.
func open(t *testing.T, server http.Handler, d *disk, visit string, id ...int) *tab {
	t.Helper()
	path := "/course/1/"
	if len(id) > 0 {
		path = fmt.Sprintf("/course/%d/", id[0])
	}
	w := httptest.NewRecorder()
	server.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1"+path, nil))
	found := data.FindSubmatch(w.Body.Bytes())
	if w.Code != 200 || found == nil {
		t.Fatalf("%s: HTTP %d", path, w.Code)
	}
	x := &tab{disk: d, server: server, text: map[string]string{}, hidden: map[string]bool{}, attr: map[string]string{}}
	for _, m := range hidden.FindAllSubmatch(w.Body.Bytes(), -1) {
		x.hidden[string(m[1])] = true
	}
	x.Session = webtest.Open(page.Page, web.Start{Data: string(found[1]), Saved: d.text, Blocked: d.blocked, Visit: visit})
	x.follow()
	return x
}

// native is the real server. A static site has the same pages without the API.
func native(t *testing.T) http.Handler { return api.Handler(site(t, true), new(api.Store)) }

func static(t *testing.T) http.Handler {
	s := site(t, false)
	mux := http.NewServeMux()
	for _, c := range s.Courses {
		f, err := s.CoursePage(c, course.Progress{})
		if err != nil {
			t.Fatal(err)
		}
		l := s.StaticLesson(c)
		mux.HandleFunc("GET /course/"+strconv.Itoa(c.ID)+"/", func(w http.ResponseWriter, r *http.Request) { w.Write(f.Data) })
		mux.HandleFunc("GET /"+l.Path, func(w http.ResponseWriter, r *http.Request) { w.Write(l.Data) })
	}
	return mux
}

func (x *tab) do(name string, e web.Event) *tab {
	if e.ID == "" {
		for _, a := range page.Page.Actions {
			if a.Name == name && a.On != "" {
				e.ID = a.ID
			}
		}
	}
	x.Fire(name, e)
	x.follow()
	return x
}

func (x *tab) press(name string) *tab      { return x.do(name, web.Event{OK: true}) }
func (x *tab) at(name string, ms int) *tab { return x.do(name, web.Event{OK: true, Num: ms}) }

// follow carries out what the page asked for.
func (x *tab) follow() {
	for x.seen < len(x.Steps) {
		list := x.Steps[x.seen].Effects
		x.seen++
		for _, e := range list {
			switch e.Op {
			case "text", "value":
				x.text[e.ID] = e.Text
			case "show":
				x.hidden[e.ID] = !e.On
			case "enable":
				x.attr[e.ID+" disabled"] = strconv.FormatBool(!e.On)
			case "attr":
				x.attr[e.ID+" "+e.Name] = e.Text
				if !e.On {
					delete(x.attr, e.ID+" "+e.Name)
				}
			case "save":
				if x.disk.blocked {
					x.do("saved", web.Event{Body: "full"})
				} else {
					x.disk.text = e.Text
				}
			case "forget":
				x.disk.text = ""
			case "fetch":
				x.asked++
				x.out = append(x.out, request{e.ID, httptest.NewRequest("GET", "http://127.0.0.1"+e.Name, nil)})
			case "put":
				x.puts++
				r := httptest.NewRequest("PUT", "http://127.0.0.1"+e.Name, strings.NewReader(e.Text))
				r.Header.Set("Content-Type", "application/json")
				x.out = append(x.out, request{e.ID, r})
			case "cancel":
				x.out = slices.DeleteFunc(x.out, func(r request) bool { return r.action == e.ID })
			}
			if strings.HasPrefix(e.Op, "media.") {
				x.media = append(x.media, e)
			}
		}
	}
}

// take removes the request that waits longest.
func (x *tab) take(t *testing.T, action string) request {
	t.Helper()
	for i, r := range x.out {
		if r.action == action {
			x.out = slices.Delete(x.out, i, i+1)
			return r
		}
	}
	t.Fatalf("nothing was asked for %s", action)
	return request{}
}

// answer lets the server answer a request.
func (x *tab) answer(t *testing.T, action string) *tab {
	t.Helper()
	r := x.take(t, action)
	w := httptest.NewRecorder()
	x.server.ServeHTTP(w, r.r)
	return x.do(action, web.Event{ID: r.r.URL.Path, OK: w.Code < 300, Status: w.Code, Body: w.Body.String()})
}

// lose loses the answer to a request, after the server got it or not.
func (x *tab) lose(t *testing.T, action string, arrives bool) *tab {
	t.Helper()
	r := x.take(t, action)
	if arrives {
		x.server.ServeHTTP(httptest.NewRecorder(), r.r)
	}
	return x.do(action, web.Event{ID: r.r.URL.Path, Body: "no reply in time"})
}

func (x *tab) saved(t *testing.T) lesson.Saved {
	t.Helper()
	var s lesson.Saved
	if err := json.Unmarshal([]byte(x.disk.text), &s); err != nil {
		t.Fatalf("the browser stores %q: %v", x.disk.text, err)
	}
	return s
}

func check[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func (x *tab) ops() string {
	var list []string
	for _, e := range x.media {
		what := e.Text
		if e.Op == "media.seek" {
			what = strconv.Itoa(e.Num)
		}
		list = append(list, strings.TrimSpace(strings.TrimPrefix(e.Op, "media.")+" "+what))
	}
	x.media = nil
	return strings.Join(list, ", ")
}

func TestPlayAndResume(t *testing.T) {
	server, d := static(t), new(disk)
	x := open(t, server, d, "a")
	check(t, "button", x.text["play"], "Play")
	check(t, "button is off", x.attr["play disabled"], "false")
	check(t, "forget is hidden", x.hidden["clear"], true)
	check(t, "requests on opening", x.asked, 0)

	x.press("play")
	check(t, "status", x.text["status"], "Getting the lesson ready")
	check(t, "button is off", x.attr["play disabled"], "true")
	check(t, "cancel is hidden", x.hidden["cancel"], false)
	x.answer(t, "lesson")
	check(t, "player", x.ops(), "load, captions, seek 0, play")
	check(t, "first file", x.attr["source-0 type"], "video/webm")
	check(t, "second file", x.attr["source-1 type"], "video/mp4")
	check(t, "first captions", x.attr["track-0 srclang"]+x.attr["track-1 srclang"], "enhe")
	check(t, "poster is hidden", x.hidden["poster"], true)
	x.press("playing")
	for ms := 0; ms <= 5250; ms += 250 {
		x.at("time", ms)
	}
	check(t, "stored while it plays", x.saved(t).Progress.Position, 4000)
	x.at("paused", 5300)
	check(t, "status", x.text["status"], "Paused")
	check(t, "button", x.text["play"], "Continue from 0:05")
	check(t, "marked line", x.attr["line-1 aria-current"], "true")

	// The page is loaded again.
	y := open(t, server, d, "b")
	check(t, "button", y.text["play"], "Continue from 0:05")
	check(t, "forget is hidden", y.hidden["clear"], false)
	y.press("play").answer(t, "lesson")
	check(t, "player", y.ops(), "load, captions, seek 5300, play")
	y.press("playing").at("ended", 24000)
	check(t, "done", y.saved(t).Progress, course.Progress{Course: 1, Done: true, Version: 4, Key: "b-1"})

	// Playing again doesn't fetch the lesson again.
	y.press("play")
	check(t, "player", y.ops(), "seek 0, play")
	check(t, "fetches", y.asked, 1)

	z := open(t, server, d, "c")
	check(t, "button", z.text["play"], "Play")
	z.press("clear")
	check(t, "stored", d.text, "")
	check(t, "forget is hidden", z.hidden["clear"], true)
}

func TestCancel(t *testing.T) {
	x := open(t, static(t), new(disk), "a")
	x.press("play").press("cancel")
	check(t, "requests that still wait", len(x.out), 0)
	check(t, "status", x.text["status"], "Canceled")
	check(t, "button is off", x.attr["play disabled"], "false")
	x.press("cancel") // a second press on a button that is about to go
	x.press("play").answer(t, "lesson")
	check(t, "player", x.ops(), "load, captions, seek 0, play")
	check(t, "fetches", x.asked, 2)
}

// A line of the transcript that is picked while the lesson is on its way changes
// where it starts, and nothing is fetched twice.
func TestJump(t *testing.T) {
	x := open(t, static(t), new(disk), "a")
	pick := func(value string) { x.do("jump", web.Event{OK: true, Value: value}) }
	x.press("play")
	pick("5000")
	pick("16000")
	check(t, "fetches", x.asked, 1)
	x.answer(t, "lesson")
	check(t, "player", x.ops(), "load, captions, seek 16000, play")
	x.press("playing")
	for _, bad := range []string{"", "x", "-1", "24001", "1e3"} {
		pick(bad)
	}
	check(t, "player", x.ops(), "")
	pick("10500")
	check(t, "player", x.ops(), "seek 10500, play")
	x.at("time", 10500)
	check(t, "marked line", x.attr["line-2 aria-current"], "true")
	check(t, "stored", x.saved(t).Progress.Position, 10500)
}

func TestFailures(t *testing.T) {
	x := open(t, static(t), new(disk), "a")
	good := string(site(t, false).StaticLesson(course.Course{ID: 1, Lang: "en", Clip: course.Clip{Name: "moon"}}).Data)
	for _, e := range []web.Event{
		{Body: "Failed to fetch"},
		{Status: 500, Body: "oops"},
		{Status: 404, Body: good},
		{OK: true, Status: 200, Body: ""},
		{OK: true, Status: 200, Body: "<!doctype html>"},
		{OK: true, Status: 200, Body: good[:len(good)-5]},
		{OK: true, Status: 200, Body: "null"},
		{OK: true, Status: 200, Body: `{"course":2,"sources":[{"url":"x","type":"y"}]}`},
		{OK: true, Status: 200, Body: `{"course":1,"sources":[]}`},
	} {
		x.press("play").take(t, "lesson")
		x.do("lesson", e)
		if !strings.HasPrefix(x.text["status"], "The lesson did not load: ") || x.text["play"] != "Try again" || x.attr["play disabled"] != "false" || !x.hidden["cancel"] {
			t.Errorf("%+v: status %q, button %q", e, x.text["status"], x.text["play"])
		}
		check(t, "player", x.ops(), "")
	}
	// The files themselves can fail too, before the first picture or later. The
	// next attempt starts with the next one, and with new addresses.
	first := regexp.MustCompile(`^/media/moon-[0-9a-f]{16}(.*)$`)
	for _, want := range []string{".webm", ".mp4?retry=1", ".webm?retry=2"} {
		x.press("play").answer(t, "lesson")
		check(t, "player", x.ops(), "load, captions, seek 0, play")
		if file := first.FindStringSubmatch(x.attr["source-0 src"]); file == nil || file[1] != want {
			t.Errorf("the first file is %s, want %s", x.attr["source-0 src"], want)
		}
		x.do("broken", web.Event{Body: "no supported source"})
		check(t, "player", x.ops(), "load") // without files, so it stops
		check(t, "status", x.text["status"], "The lesson did not load: the video can't be played")
		check(t, "video is hidden", x.hidden["video"], true)
		check(t, "button", x.text["play"], "Try again")
	}
}

// The connection can break while the video plays. Firefox then plays what it
// has and says that the video ended.
func TestCut(t *testing.T) {
	x := open(t, static(t), new(disk), "a")
	x.press("play").answer(t, "lesson").press("playing").do("captions", web.Event{Value: "he"}).at("time", 3000)
	check(t, "status", x.text["status"], "Playing")
	x.ops()
	x.at("broken", 3400)
	for range 2 {
		check(t, "status", x.text["status"], "The video stopped loading. Your place is kept.")
		check(t, "button", x.text["play"]+x.attr["play disabled"], "Try againfalse")
		check(t, "button is hidden", x.hidden["play"], false)
		check(t, "video is hidden", x.hidden["video"], true)
		check(t, "stored", x.saved(t).Progress, course.Progress{Course: 1, Position: 3400, Version: 2, Key: "a-2"})
		// None of what still arrives is about a video that is there.
		x.press("playing").at("time", 24008).at("paused", 24008).at("ended", 24008).at("broken", 0)
	}
	check(t, "player", x.ops(), "load")
	check(t, "files", x.attr["source-0 type"]+" "+x.attr["source-1 type"], "video/webm video/mp4")
	x.press("play").answer(t, "lesson")
	check(t, "player", x.ops(), "load, captions he, seek 3400, play")
	check(t, "files", x.attr["source-0 type"]+" "+x.attr["source-1 type"], "video/mp4 video/webm")

	// A video that is over long before the lesson is, was cut, too.
	x.press("playing").at("ended", 9000)
	check(t, "status", x.text["status"], "The video stopped loading. Your place is kept.")
	check(t, "place", x.saved(t).Progress.Position, 9000)
	check(t, "done", x.saved(t).Progress.Done, false)

	// The video starts at a line of the transcript, but the file is damaged there.
	x.do("jump", web.Event{Value: "20500"}).answer(t, "lesson").at("broken", 20500)
	check(t, "status", x.text["status"], "The video stopped loading. Your place is kept.")
	check(t, "place", x.saved(t).Progress.Position, 20500)
	x.press("play").answer(t, "lesson")
	check(t, "files", x.attr["source-0 type"]+" "+x.attr["source-1 type"], "video/mp4 video/webm")
	x.press("playing").at("ended", 23500)
	check(t, "done", x.saved(t).Progress.Done, true)

	// Safari's engine can fail on the very last picture.
	x.press("clear").press("play").press("playing").at("time", 23900).at("broken", 24013)
	check(t, "status", x.text["status"], "You finished this lesson")
	check(t, "button", x.text["play"]+x.attr["play disabled"], "Playfalse")
	check(t, "video is hidden", x.hidden["video"], true)
	check(t, "place", x.saved(t).Progress.Position, 0)
	check(t, "done", x.saved(t).Progress.Done, true)
	x.ops()
	x.press("play").answer(t, "lesson")
	check(t, "player", x.ops(), "load, captions he, seek 0, play")
}

// A browser can refuse to play without another press, and the video can be
// paused before its first picture.
func TestRefusedAndPausedEarly(t *testing.T) {
	d := &disk{text: `{"progress":{"course":1,"position":9000,"done":false,"version":3,"key":"z-1"}}`}
	x := open(t, static(t), d, "a")
	x.press("play").answer(t, "lesson").do("refused", web.Event{})
	check(t, "button is off", x.attr["play disabled"], "false")
	check(t, "button", x.text["play"], "Continue from 0:09")
	x.ops()
	x.press("play")
	check(t, "player", x.ops(), "seek 9000, play")

	x = open(t, static(t), d, "b")
	x.press("play").answer(t, "lesson").at("paused", 0)
	check(t, "status", x.text["status"], "Paused")
	check(t, "button is off", x.attr["play disabled"], "false")
	check(t, "place", x.State.At, 9000)
	check(t, "stored", x.saved(t).Progress.Position, 9000)
}

// Files are a little longer than their lesson, so the player can report a place
// after its end.
func TestAfterTheEnd(t *testing.T) {
	d := new(disk)
	x := open(t, native(t), d, "a")
	x.press("play").answer(t, "lesson").press("playing").at("time", 24008).answer(t, "stored")
	check(t, "stored", x.saved(t).Progress.Position, 24000)
	check(t, "server", x.text["server"], "Your place is saved on the server")
	x.at("paused", 24008).at("seeked", 24008)
	check(t, "sent", x.puts, 1)
}

func TestBlockedStorage(t *testing.T) {
	x := open(t, static(t), &disk{blocked: true}, "a")
	check(t, "status", x.text["status"], "Your browser does not let this page remember your place")
	x.press("play").answer(t, "lesson").press("playing").at("time", 3000).at("paused", 3500)
	check(t, "button", x.text["play"], "Continue from 0:03")
	for _, s := range x.Steps {
		if _, ok := webtest.Find(s.Effects, "save", ""); ok {
			t.Error("the page tried to store something")
		}
	}
	// Storage that fills up later is noticed once.
	d := new(disk)
	x = open(t, static(t), d, "a")
	x.press("play").answer(t, "lesson").press("playing")
	d.blocked = true
	x.at("time", 3000)
	check(t, "status", x.text["status"], "Your browser does not let this page remember your place")
	steps := len(x.Steps)
	x.at("time", 6000)
	check(t, "steps", len(x.Steps), steps+1)
}

// What the browser stores can be old, damaged or changed by hand.
func TestDamagedStorage(t *testing.T) {
	server := static(t)
	for text, at := range map[string]int{
		"": 0, " ": 0, "null": 0, "{}": 0, "[]": 0, "0": 0, `"x"`: 0, "{": 0, `{"progress":5}`: 0, `{"progress":null}`: 0, "\x00": 0,
		`{"progress":{"course":1,"position":9000,"version":3,"key":"k"}}`:                               9000,
		`{"progress":{"course":1,"position":9e3,"version":3,"key":"k","more":[1]}}`:                     0,
		`{"progress":{"course":2,"position":9000,"version":3,"key":"k"}}`:                               0,
		`{"progress":{"course":1,"position":24000,"version":3,"key":"k"}}`:                              24000,
		`{"progress":{"course":1,"position":24001,"version":3,"key":"k"}}`:                              0,
		`{"progress":{"course":1,"position":-1,"version":3,"key":"k"}}`:                                 0,
		`{"progress":{"course":1,"position":9000.5,"version":3,"key":"k"}}`:                             0,
		`{"progress":{"course":1,"position":99999999999999999999,"version":3,"key":"k"}}`:               0,
		`{"progress":{"course":1,"position":9000,"version":0,"key":"k"}}`:                               0,
		`{"progress":{"course":1,"position":9000,"version":9007199254740993,"key":"k"}}`:                0,
		`{"progress":{"course":1,"position":9000,"version":3,"key":""}}`:                                0,
		`{"progress":{"course":1,"position":9000,"version":3,"key":"` + strings.Repeat("k", 65) + `"}}`: 0,
		`{"progress":{"course":1,"position":"9000","version":3,"key":"k"}}`:                             0,
	} {
		x := open(t, server, &disk{text: text}, "a")
		check(t, "place after "+text, x.State.At, at)
		x.press("play").answer(t, "lesson").press("playing").at("time", 2000)
		if at != 9000 { // that one is before the stored place, so it counts as going back
			check(t, "stored after "+text, x.saved(t).Progress.Position, 2000)
		}
	}
}

func TestOtherTab(t *testing.T) {
	server, d := static(t), new(disk)
	a, b := open(t, server, d, "a"), open(t, server, d, "b")
	a.press("play").answer(t, "lesson").press("playing").at("time", 7000)
	b.do("elsewhere", web.Event{Value: d.text})
	check(t, "button", b.text["play"], "Continue from 0:07")
	check(t, "status", b.text["status"], "You went on with this lesson in another tab")
	for _, text := range []string{"", "x", `{"progress":{"course":1,"position":1,"version":0,"key":"k"}}`, `{"progress":{"course":3,"position":1,"version":9,"key":"k"}}`} {
		b.do("elsewhere", web.Event{Value: text})
		check(t, "place", b.State.At, 7000)
	}
	// The tab that plays keeps its own place, and its next change is the newest.
	b.press("play").answer(t, "lesson").press("playing").at("time", 12000)
	a.do("elsewhere", web.Event{Value: d.text})
	check(t, "place", a.State.At, 7000)
	a.at("time", 9500)
	check(t, "version", a.saved(t).Progress.Version, 3)
	// A paused player follows, so that its own button goes on from there too.
	b.at("paused", 12500)
	b.ops()
	a.at("time", 15000)
	b.do("elsewhere", web.Event{Value: d.text})
	check(t, "player", b.ops(), "seek 15000")
	steps := len(b.Steps)
	b.at("seeked", 15000)
	check(t, "changes", b.State.Changes, 2)
	check(t, "steps", len(b.Steps), steps+1)
}

func TestLeave(t *testing.T) {
	d := new(disk)
	x := open(t, static(t), d, "a")
	x.press("leave")
	check(t, "stored", d.text, "")
	x.press("play").answer(t, "lesson").press("playing").at("time", 1700)
	check(t, "stored", d.text, "")
	x.press("leave")
	check(t, "stored", x.saved(t).Progress.Position, 1700)
}

func TestKeysAndCaptions(t *testing.T) {
	x := open(t, static(t), new(disk), "a", 2)
	x.press("play").answer(t, "lesson").press("playing").at("time", 9000)
	x.ops()
	for _, key := range []string{"ArrowLeft", "ArrowLeft", "ArrowRight", "ArrowRight", "ArrowRight", "ArrowRight"} {
		x.do("keys", web.Event{OK: true, Value: key})
	}
	check(t, "player", x.ops(), "seek 4000, seek 0, seek 5000, seek 10000, seek 15000, seek 20000")
	x.do("captions", web.Event{Value: "he"}).do("captions", web.Event{})
	if len(x.media) != 2 || x.media[0].Text != "he" || x.media[1].Text != "" {
		t.Errorf("captions: %+v", x.media)
	}
	check(t, "button", x.text["play"], "לנגן")

	// A phone switches captions on by itself, or someone uses the browser's own
	// button. The choice stays when the video has to be loaded again.
	x.do("captioned", web.Event{Value: "en"})
	check(t, "chosen captions", x.text["captions"], "en")
	check(t, "player", x.ops(), "captions he, captions")
	x.at("broken", 9400).press("play").answer(t, "lesson")
	check(t, "player", x.ops(), "load, load, captions en, seek 9400, play")
}

func TestServer(t *testing.T) {
	server, d := native(t), new(disk)
	x := open(t, server, d, "a")
	x.press("play").answer(t, "lesson").press("playing")
	for ms := 250; ms <= 20000; ms += 250 {
		x.at("time", ms)
		if len(x.out) > 1 {
			t.Fatal("two changes are on their way at once")
		}
		if ms%3000 == 0 && len(x.out) == 1 {
			x.answer(t, "stored")
		}
	}
	check(t, "server, without a press", strings.Contains(x.text["server"], "Saving"), false)
	for len(x.out) > 0 {
		x.answer(t, "stored")
	}
	check(t, "server", x.text["server"], "Your place is saved on the server")
	check(t, "still to send", x.saved(t).Unsent, false)

	// Another browser goes on where this one stopped.
	y := open(t, server, new(disk), "b")
	check(t, "button", y.text["play"], "Continue from "+course.Clock(x.State.Now.Position))
	check(t, "version", y.State.Base, x.State.Base)
	y.press("clear").answer(t, "stored")
	z := open(t, server, d, "c")
	check(t, "button", z.text["play"], "Play")
}

// A change whose answer got lost keeps its key, and the server counts it once.
func TestLostAnswer(t *testing.T) {
	for _, arrives := range []bool{true, false} {
		for _, moved := range []bool{true, false} {
			server, d := native(t), new(disk)
			x := open(t, server, d, "a")
			x.press("play").answer(t, "lesson").press("playing").at("time", 3000)
			x.lose(t, "stored", arrives)
			check(t, "send again is hidden", x.hidden["send"], false)
			want := 3000
			if moved {
				x.at("time", 6000) // nothing is sent by itself now
				want = 6000
			}
			check(t, "requests", x.puts, 1)
			x.at("paused", want)

			// The page is loaded again, with the change still in the browser.
			x = open(t, server, d, "b")
			check(t, "place", x.State.At, want)
			if arrives && !moved {
				check(t, "server", x.text["server"], "") // the page came with it
				continue
			}
			check(t, "server", x.text["server"], "Your place is saved in this browser, but not on the server yet.")
			x.press("send")
			check(t, "server", x.text["server"], "Saving your place on the server")
			for len(x.out) > 0 {
				x.answer(t, "stored")
			}
			if x.State.Held { // the server has the first change, from a page that is gone
				check(t, "keep this place is hidden", x.hidden["mine"], false)
				x.press("mine").answer(t, "stored")
			}
			y := open(t, server, new(disk), "c")
			check(t, "place on the server", y.State.At, want)
			check(t, "still to send", x.State.Unsent, false)
		}
	}
}

// Sending again from the same page repeats the same change.
func TestSendAgain(t *testing.T) {
	for _, arrives := range []bool{true, false} {
		x := open(t, native(t), new(disk), "a")
		x.press("play").answer(t, "lesson").press("playing").at("time", 3000)
		before := x.State.Now
		x.lose(t, "stored", arrives).press("send")
		x.press("send").answer(t, "stored") // a second press, before the button is gone
		check(t, "change", x.State.Now, before)
		check(t, "server", x.text["server"], "Your place is saved on the server")
		x.press("send") // there is nothing left to send
		check(t, "requests", x.puts, 2)
		// The answer to the first change can also come after a later one was made.
		x.at("time", 6000).lose(t, "stored", arrives).at("time", 9000).press("send")
		for len(x.out) > 0 {
			x.answer(t, "stored")
		}
		check(t, "still to send", x.State.Unsent, false)
		check(t, "place on the server", open(t, x.server, new(disk), "b").State.At, 9000)
	}
}

// A change that waited in the browser doesn't replace what another browser
// stored in the meantime. The person is asked.
func TestUnsentAndMovedOn(t *testing.T) {
	server, d := native(t), new(disk)
	x := open(t, server, d, "a")
	x.press("play").answer(t, "lesson").press("playing").at("time", 3000).lose(t, "stored", false)
	y := open(t, server, new(disk), "b")
	y.press("play").answer(t, "lesson").press("playing").at("time", 9000).answer(t, "stored")
	x = open(t, server, d, "c")
	check(t, "place", x.State.At, 3000)
	x.press("send").answer(t, "stored")
	check(t, "server", x.text["server"], "The server has another place for this lesson: 0:09")
	check(t, "place on the server", open(t, server, new(disk), "d").State.At, 9000)
}

func TestConflict(t *testing.T) {
	for _, choice := range []string{"mine", "theirs"} {
		server := native(t)
		a, b := open(t, server, new(disk), "a"), open(t, server, new(disk), "b")
		a.press("play").answer(t, "lesson").press("playing").at("time", 3000).answer(t, "stored")
		b.press("play").answer(t, "lesson").press("playing").at("time", 9000).answer(t, "stored")
		check(t, "server", b.text["server"], "The server has another place for this lesson: 0:03")
		check(t, "buttons are hidden", b.hidden["theirs"] || b.hidden["mine"], false)
		b.at("time", 12000)
		check(t, "requests that wait", len(b.out), 0)
		b.ops()
		b.press(choice)
		if choice == "mine" {
			b.answer(t, "stored")
			check(t, "place", open(t, server, new(disk), "c").State.At, 12000)
			check(t, "player", b.ops(), "")
		} else {
			check(t, "requests", b.puts, 1)
			check(t, "player", b.ops(), "seek 3000")
			check(t, "place", b.saved(t).Progress.Position, 3000)
		}
		check(t, "server", b.text["server"], "Your place is saved on the server")
		check(t, "buttons are hidden", b.hidden["theirs"] && b.hidden["mine"], true)
	}
}

// A broken server can say anything. The page keeps its change and stops asking.
func TestOddAnswers(t *testing.T) {
	x := open(t, native(t), new(disk), "a")
	x.press("play").answer(t, "lesson").press("playing").at("time", 3000)
	for _, e := range []web.Event{
		{Body: "Failed to fetch"},
		{OK: true, Status: 200, Body: ""},
		{OK: true, Status: 200, Body: "<!doctype html>"},
		{OK: true, Status: 200, Body: `{"course":1,"position":3000,"version":0,"key":"a-1"}`},
		{OK: true, Status: 200, Body: `{"course":2,"position":3000,"version":1,"key":"a-1"}`},
		{OK: true, Status: 200, Body: `{"course":1,"position":3000,"version":0,"key":"a-0"}`},
		{Status: 409, Body: `{"course":1,"position":3000,"version":0,"key":"a-1"}`},
		{Status: 409, Body: `{"error":"no"}`},
		{Status: 500, Body: `{"course":1,"position":3000,"version":9,"key":"a-1"}`},
		{Status: 422, Body: `{"error":"not valid"}`},
	} {
		x.take(t, "stored")
		x.do("stored", e)
		check(t, fmt.Sprintf("requests after %+v", e), len(x.out), 0)
		check(t, "still to send", x.saved(t).Unsent, true)
		check(t, "send again is hidden", x.hidden["send"], false)
		x.press("send")
	}
	x.answer(t, "stored")
	check(t, "still to send", x.saved(t).Unsent, false)
}

// Two browsers with two tabs each work on one lesson, over a network that loses
// requests and answers, and pages are closed at any time. Whatever happens, a
// page never says that a place is on the server when it isn't, the server never
// takes a change twice, and a person who presses the buttons gets their place
// onto the server.
func TestManyPages(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	rounds := 300
	if testing.Short() {
		rounds = 30
	}
	for round := range rounds {
		store := new(api.Store)
		real := api.Handler(site(t, true), store)
		taken := map[string]int{} // how often the server took each change
		server := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			before := store.Get(1)
			real.ServeHTTP(w, r)
			if after := store.Get(1); after != before {
				taken[after.Key]++
				if taken[after.Key] > 1 {
					t.Fatalf("round %d: the server took %s twice", round, after.Key)
				}
			}
		})
		disks := []*disk{{}, {}}
		tabs := make([]*tab, 4)
		visits := 0
		reopen := func(i int) {
			visits++
			tabs[i] = open(t, server, disks[i/2], "v"+strconv.Itoa(visits))
		}
		for i := range tabs {
			reopen(i)
		}
		for range 60 {
			i := random.IntN(len(tabs))
			x := tabs[i]
			switch random.IntN(10) {
			case 0:
				reopen(i)
			case 1:
				x.press("leave")
				reopen(i)
			case 2, 3, 4, 5:
				if !x.State.Ready {
					x.press("play").answer(t, "lesson")
				}
				if x.State.Phase != lesson.Playing {
					x.press("playing")
				}
				x.at("time", random.IntN(24000))
			case 6:
				x.at("paused", random.IntN(24000))
			case 7:
				if !x.hidden["send"] && x.State.Unsent {
					x.press("send")
				}
				if x.text["server"] != "" && x.State.Theirs.Version > 0 && x.State.Held && !x.hidden["mine"] {
					x.press([]string{"mine", "theirs"}[random.IntN(2)])
				}
			default:
				if len(x.out) > 0 {
					switch random.IntN(4) {
					case 0:
						x.lose(t, "stored", true)
					case 1:
						x.lose(t, "stored", false)
					default:
						x.answer(t, "stored")
					}
				}
			}
			if len(x.out) > 1 {
				t.Fatalf("round %d: %d changes are on their way at once", round, len(x.out))
			}
			x = tabs[i]
			if s := x.State; !s.Unsent && s.Now.Version > 0 && taken[s.Now.Key] == 0 {
				t.Fatalf("round %d: the page says that %s is on the server, but it never was", round, s.Now.Key)
			}
			if s := x.State; s.Unsent && !s.Sending && x.hidden["send"] && x.hidden["mine"] {
				t.Fatalf("round %d: a change waits and there is no button to send it", round)
			}
		}
		// The network works again, and someone presses the buttons of one page.
		x := tabs[random.IntN(len(tabs))]
		want := x.State.Now
		for n := 0; x.State.Unsent; n++ {
			if n > 5 {
				t.Fatalf("round %d: the place never gets to the server: %+v", round, x.State)
			}
			switch {
			case len(x.out) > 0:
				x.answer(t, "stored")
			case x.State.Theirs.Version > 0 && !x.hidden["mine"]:
				x.press("mine")
			default:
				x.press("send")
			}
		}
		if got := store.Get(1); taken[want.Key] == 0 || (want.Key == got.Key && got.Position != want.Position) {
			t.Fatalf("round %d: the server has %+v instead of %+v", round, got, want)
		}
	}
}

// The page marks the line that belongs to each moment, and only that one.
func TestTranscript(t *testing.T) {
	for id, lines := range map[int][]int{1: {0, 5000, 10500, 16000, 20500}, 2: {0, 5000, 10000, 15000}} {
		x := open(t, static(t), new(disk), "a", id)
		x.press("play").answer(t, "lesson").press("playing")
		for ms := 0; ms <= 20000; ms += 100 {
			x.at("time", ms)
			want := 0
			for i, at := range lines {
				if at <= ms {
					want = i
				}
			}
			for i := range lines {
				if _, marked := x.attr[fmt.Sprintf("line-%d aria-current", i)]; marked != (i == want) {
					t.Fatalf("course %d at %d ms: line %d is marked: %v", id, ms, i, marked)
				}
			}
		}
	}
}

// Whoever waits for some seconds hears that it goes on, and nobody else does.
func TestSlow(t *testing.T) {
	x := open(t, static(t), new(disk), "a")
	x.press("play")
	after, _ := webtest.Find(x.Steps[len(x.Steps)-1].Effects, "after", "slow")
	check(t, "milliseconds until the message", after.Num, 4000)
	x.press("slow")
	check(t, "status", x.text["status"], "Getting the lesson ready. This takes longer than usual.")
	x.answer(t, "lesson").press("playing").press("slow")
	check(t, "status", x.text["status"], "Playing")

	x.at("waiting", 2000)
	check(t, "status", x.text["status"], "The video is waiting for data")
	x.at("playing", 2000)
	check(t, "status", x.text["status"], "Playing")

	x = open(t, static(t), new(disk), "b")
	x.press("play").press("cancel").press("slow").press("waiting")
	check(t, "status", x.text["status"], "Canceled")
}

func TestLoading(t *testing.T) {
	x := open(t, native(t), new(disk), "a")
	step := func(l web.Load) {
		x.Loading(l)
		x.follow()
	}
	step(web.Load{Feature: "player"})
	check(t, "status", x.text["status"], "Getting the lesson ready")
	check(t, "cancel is hidden", x.hidden["cancel"], false)
	fetches := x.asked
	step(web.Load{Feature: "player", Slow: true})
	check(t, "fetches", x.asked, fetches)
	step(web.Load{Feature: "player", Failed: true, Reason: "offline"})
	check(t, "status", x.text["status"], "The lesson did not load: offline")
	check(t, "button", x.text["play"], "Try again")
	check(t, "button is off", x.attr["play disabled"], "false")
	step(web.Load{Feature: "scene"})
	check(t, "status of the model", x.text["scene-status"], "Getting the lesson ready")
	step(web.Load{Feature: "scene", Slow: true})
	check(t, "status of the model", x.text["scene-status"], "Getting the lesson ready. This takes longer than usual.")
	step(web.Load{Feature: "scene", Failed: true, Reason: "offline"})
	check(t, "status of the model", x.text["scene-status"], "The lesson did not load: offline")
	step(web.Load{Feature: "sync", Failed: true, Reason: "offline"}) // nothing to send yet
	check(t, "server", x.text["server"], "")
	check(t, "send again is hidden", x.hidden["send"], true)
	x.press("play").answer(t, "lesson").press("playing").at("time", 2000)
	step(web.Load{Feature: "sync"})
	check(t, "server", x.text["server"], "")
	step(web.Load{Feature: "sync", Slow: true})
	check(t, "server", x.text["server"], "Your place is saved in this browser, but not on the server yet.")
	step(web.Load{Feature: "sync", Failed: true, Reason: "offline"})
	check(t, "server", x.text["server"], "Your place is saved in this browser, but not on the server yet. offline")
	check(t, "send again is hidden", x.hidden["send"], false)

	newer := "There is a newer version of this page. Please load it again."
	for _, feature := range []string{"player", "scene", "sync"} {
		step(web.Load{Feature: feature, Failed: true, Gone: true, Reason: "the download failed"})
	}
	check(t, "status", x.text["status"], newer)
	check(t, "status of the model", x.text["scene-status"], newer)
	check(t, "server", x.text["server"], "Your place is saved in this browser, but not on the server yet. "+newer)
}
