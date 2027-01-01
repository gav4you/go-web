package webtest_test

import (
	"encoding/json"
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
		{Name: "typo", Do: func(s *state, b *web.Browser, e web.Event) { b.After("frist", 100) }},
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
	s := webtest.Open(page, web.Start{})
	defer func() {
		if x := recover(); x != `the page has no action "frist"` {
			t.Errorf("the test went on: %v", x)
		}
	}()
	s.Fire("typo", web.Event{})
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
