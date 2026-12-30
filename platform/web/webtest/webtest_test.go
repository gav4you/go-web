package webtest_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/webtest"
)

type state struct{ Log string }

func log(s *state, b *web.Browser, e web.Event) { s.Log += e.Name + " " }

// The page asks for actions that ask for others. Cancel drops the ones that wait.
var page = web.Page[state]{
	Open: func(s *state, b *web.Browser, start web.Start) {
		b.Fire("first")
		b.Fire("never")
		b.Fire("second")
		b.Cancel("never")
	},
	Actions: []web.Action[state]{
		{Name: "first", Do: func(s *state, b *web.Browser, e web.Event) {
			log(s, b, e)
			b.Fire("third")
			b.Fire("fourth")
		}},
		{Name: "second", Do: func(s *state, b *web.Browser, e web.Event) {
			log(s, b, e)
			b.Cancel("fourth")
		}},
		{Name: "third", Do: log},
		{Name: "fourth", Do: log},
		{Name: "never", Do: log},
	},
}

func TestOrder(t *testing.T) {
	s := webtest.Open(page, web.Start{})
	if want := "first second third "; s.State.Log != want {
		t.Errorf("actions ran in the order %q, want %q", s.State.Log, want)
	}
}

// A browser stops the page when it names an action that doesn't exist.
func TestUnknownAction(t *testing.T) {
	for name, ask := range map[string]func(b *web.Browser){
		"After":    func(b *web.Browser) { b.After("frist", 100) },
		"Cancel":   func(b *web.Browser) { b.Cancel("frist") },
		"Fetch":    func(b *web.Browser) { b.Fetch("frist", "/x", 5000) },
		"Fire":     func(b *web.Browser) { b.Fire("frist") },
		"Match":    func(b *web.Browser) { b.Match("frist", "print") },
		"Measure":  func(b *web.Browser) { b.Measure("frist", "x") },
		"Post":     func(b *web.Browser) { b.Post("frist", "/x", "{}", 5000) },
		"PostForm": func(b *web.Browser) { b.PostForm("frist", "/x", nil, 5000) },
		"Put":      func(b *web.Browser) { b.Put("frist", "/x", "{}", 5000) },
		"ReadText": func(b *web.Browser) { b.ReadText("frist", web.File{}) },
		"Send":     func(b *web.Browser) { b.Send(web.Request{Action: "frist", Address: "/x"}) },
	} {
		page := web.Page[state]{
			Open:    func(s *state, b *web.Browser, start web.Start) {},
			Actions: []web.Action[state]{{Name: "typo", Do: func(s *state, b *web.Browser, e web.Event) { ask(b) }}},
		}
		func() {
			defer func() {
				if x := recover(); x != `the page has no action "frist"` {
					t.Errorf("%s: the test went on: %v", name, x)
				}
			}()
			webtest.Open(page, web.Start{}).Fire("typo", web.Event{})
		}()
	}
}

func TestRequest(t *testing.T) {
	want := web.Request{Action: "first", Method: "PATCH", Address: "/x", Header: web.Header{"X-A": "b"}, Form: web.Form{"a": {"ä", "b"}}, Files: []web.File{{Field: "f", Size: 5}}, Cookies: true}
	page := web.Page[state]{
		Open:    func(s *state, b *web.Browser, start web.Start) { b.Send(want) },
		Actions: []web.Action[state]{{Name: "first", Do: log}},
	}
	e, ok := webtest.Find(webtest.Open(page, web.Start{}).Steps[0].Effects, "send", "first")
	if !ok || e.Name != "/x" || e.Num != 30000 {
		t.Errorf("the page asks for %+v", e)
	}
	want.Timeout = 30000
	if got := webtest.Request(e); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	defer func() {
		if recover() == nil {
			t.Error("a text is taken for a request")
		}
	}()
	webtest.Request(web.Effect{Op: "text", Text: "{}"})
}

func TestReplay(t *testing.T) {
	steps := func() (list []json.RawMessage) {
		for _, x := range webtest.Open(page, web.Start{}).Steps {
			text := `["` + x.Name + `",` + webtest.Dump(x.Input) + "," + webtest.Dump(append([]web.Effect{}, x.Effects...)) + "," + x.State + "]"
			list = append(list, json.RawMessage(text))
		}
		return list
	}
	if err := webtest.Replay(page, steps()); err != nil {
		t.Error(err)
	}
	change := func(i int, old, new string) []json.RawMessage {
		list := steps()
		text := strings.Replace(string(list[i]), old, new, 1)
		if text == string(list[i]) {
			t.Fatalf("step %d has no %s: %s", i, old, text)
		}
		list[i] = json.RawMessage(text)
		return list
	}
	for want, list := range map[string][]json.RawMessage{
		`step 1 (first): the state differs: .Log is "fist " in the browser and "first " in Go`:    change(1, `"first "`, `"fist "`),
		`step 1 (first): the requests differ: [0].ID is "thrid" in the browser and "third" in Go`: change(1, "third", "thrid"),
		`Browser.Fire asked for ["third"], which never ran`:                                       steps()[:3],
		`no steps were recorded`: nil,
	} {
		if err := webtest.Replay(page, list); err == nil || err.Error() != want {
			t.Errorf("got  %v\nwant %s", err, want)
		}
	}
}

type place struct{ X, Y int }

// A map with pointers as keys has no order and no names: a recording lists its keys with
// the values that they lead to, and several can lead to the same one.
func TestPointersAsKeys(t *testing.T) {
	type state struct {
		Places map[*place]string
		Counts map[*int]int
		None   map[*place]string
	}
	page := web.Page[state]{Open: func(s *state, b *web.Browser, start web.Start) {
		one := 1
		s.Places = map[*place]string{{1, 2}: "a", {1, 2}: "b", nil: "c"}
		s.Counts = map[*int]int{&one: 5}
		s.None = map[*place]string{}
	}}
	step := func(places, counts, none string) []json.RawMessage {
		return []json.RawMessage{json.RawMessage(`["open",` + webtest.Dump(web.Start{}) + `,[],{"Places":` + places + `,"Counts":` + counts + `,"None":` + none + `}]`)}
	}
	const (
		places = `{"$keys":[[null,"c"],[{"X":1,"Y":2},"b"],[{"X":1,"Y":2},"a"]]}`
		counts = `{"$keys":[[1,5]]}`
	)
	if err := webtest.Replay(page, step(places, counts, `{}`)); err != nil {
		t.Error(err)
	}
	for want, list := range map[string][]json.RawMessage{
		`step 0 (open): the state differs: .Places has [{"X":1,"Y":2},"a"] only in the browser`: step(strings.Replace(places, `"b"`, `"a"`, 1), counts, `{}`),
		`step 0 (open): the state differs: .Places has [null,"c"] only in Go`:                   step(strings.Replace(places, `[null,"c"],`, "", 1), counts, `{}`),
		`step 0 (open): the state differs: .Counts has [1,6] only in the browser`:               step(places, `{"$keys":[[1,6]]}`, `{}`),
		`step 0 (open): the state differs: .None has [{"X":0,"Y":0},"x"] only in the browser`:   step(places, counts, `{"$keys":[[{"X":0,"Y":0},"x"]]}`),
	} {
		if err := webtest.Replay(page, list); err == nil || err.Error() != want {
			t.Errorf("got  %v\nwant %s", err, want)
		}
	}
}
