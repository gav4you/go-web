package webtest_test

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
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
		"Work":     func(b *web.Browser) { b.Work("frist", "count", "") },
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

// works is a page with jobs. One of them never ends.
var works = web.Page[state]{
	Open: func(s *state, b *web.Browser, start web.Start) {
		b.Work("said", "count", "3")
		b.Work("said", "forever", "")
	},
	Actions: []web.Action[state]{
		{Name: "said", Do: func(s *state, b *web.Browser, e web.Event) {
			s.Log += fmt.Sprintf("%s %t %t %q|", e.ID, e.OK, e.Part, e.Body)
			if !e.Part {
				b.Cancel("said")
			}
		}},
	},
	Jobs: []web.Job{
		{Name: "count", Do: func(input string, tell func(string)) (string, error) {
			n, err := strconv.Atoi(input)
			for i := range n {
				tell(strconv.Itoa(i / 2))
			}
			return "\xff" + input, err
		}},
		{Name: "forever", Do: func(input string, tell func(string)) (string, error) {
			for {
				tell("on and on")
			}
		}},
	},
}

func TestWork(t *testing.T) {
	s := webtest.Open(works, web.Start{})
	e, ok := webtest.Find(s.Steps[0].Effects, "work", "said")
	if !ok || e.Name != "count" || e.Text != "3" {
		t.Fatalf("the page asks for %+v", s.Steps[0].Effects)
	}
	for _, x := range s.Work(e) {
		s.Fire(e.ID, x)
	}
	if want := `count true true "0"|count true true "1"|count true false "` + "\ufffd" + `3"|`; s.State.Log != want {
		t.Errorf("got  %s\nwant %s", s.State.Log, want)
	}
	want := []web.Event{{Name: "said", ID: "count", Status: 200, Body: `strconv.Atoi: parsing "x": invalid syntax`}}
	if got := s.Work(web.Effect{Op: "work", ID: "said", Name: "count", Text: "x"}); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	for want, ask := range map[string]func(){
		`the page has no job "cuont"`: func() { s.Work(web.Effect{Op: "work", ID: "said", Name: "cuont"}) },
		`this isn't what Browser.Work asks for: {Op:text ID:said Name:count Text: Num:0 On:false List:[]}`: func() { s.Work(web.Effect{Op: "text", ID: "said", Name: "count"}) },
	} {
		func() {
			defer func() {
				if x := recover(); x != want {
					t.Errorf("got %v, want %s", x, want)
				}
			}()
			ask()
		}()
	}
}

// Replay does each job again, as far as the browser has come.
func TestReplayWork(t *testing.T) {
	step := func(name string, input any, effects []web.Effect, log string) json.RawMessage {
		return json.RawMessage(`["` + name + `",` + webtest.Dump(input) + "," + webtest.Dump(append([]web.Effect{}, effects...)) + "," + webtest.Dump(state{Log: log}) + "]")
	}
	said := func(job string, ok, part bool, body string, status int) web.Event {
		return web.Event{Name: "said", ID: job, OK: ok, Part: part, Body: body, Status: status}
	}
	opens := step("open", web.Start{}, []web.Effect{{Op: "work", ID: "said", Name: "count", Text: "3"}, {Op: "work", ID: "said", Name: "forever"}}, "")
	stops := []web.Effect{{Op: "cancel", ID: "said"}}
	const first = `count true true "0"|`
	const both = first + `forever true true "on and on"|`
	for _, c := range []struct {
		name, want string
		steps      []json.RawMessage
	}{
		{"the same", "", []json.RawMessage{
			step("said", said("count", true, true, "0", 200), nil, first),
			step("said", said("forever", true, true, "on and on", 200), nil, both),
			step("said", said("count", true, true, "1", 200), nil, both+`count true true "1"|`),
			step("said", said("count", true, false, "\ufffd3", 200), stops, both+`count true true "1"|count true false "`+"\ufffd"+`3"|`),
		}},
		{"code that didn't come", "", []json.RawMessage{
			step("said", said("count", false, false, "the download failed", 404), stops, `count false false "the download failed"|`),
		}},
		{"another text", `step 1 (said): the job count says "1" in the browser and "0" in Go`, []json.RawMessage{
			step("said", said("count", true, true, "1", 200), nil, `count true true "1"|`),
		}},
		{"an end too early", `step 1 (said): the job count says "0" in the browser and "0" in Go`, []json.RawMessage{
			step("said", said("count", true, false, "0", 200), stops, `count true false "0"|`),
		}},
		{"a failure in one of them", `step 1 (said): the job count says "0" in the browser and "0" in Go`, []json.RawMessage{
			step("said", said("count", false, true, "0", 200), nil, `count false true "0"|`),
		}},
	} {
		err := webtest.Replay(works, append([]json.RawMessage{opens}, c.steps...))
		if got := fmt.Sprint(err); c.want == "" && err != nil || c.want != "" && got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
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

type length float64

// Numbers with a fraction, structs, arrays and what is in an interface have no name either. A
// recording says of the latter which type they have, if the page was built with that.
func TestOtherKeys(t *testing.T) {
	type state struct {
		Places  map[place]string
		Lengths map[length]int
		Rows    map[[2]int][]int
		Any     map[any]int
		Waves   map[complex128]complex64
	}
	page := web.Page[state]{Open: func(s *state, b *web.Browser, start web.Start) {
		s.Places = map[place]string{{1, 2}: "a", {}: "b"}
		s.Lengths = map[length]int{1e20: 1, length(math.Copysign(0, -1)): 2, length(math.NaN()): 3, 0.5: 4}
		s.Rows = map[[2]int][]int{}
		s.Any = map[any]int{1: 1, 1.0: 2, "a": 3, nil: 4, place{3, 4}: 5}
		s.Waves = map[complex128]complex64{1 + 2i: 0.5i, complex(math.Inf(-1), math.Inf(1)): 3}
	}}
	step := func(edit ...string) []json.RawMessage {
		text := `["open",` + webtest.Dump(web.Start{}) + `,[],{"Places":{"$keys":[[{"X":0,"Y":0},"b"],[{"X":1,"Y":2},"a"]]},` +
			`"Lengths":{"$keys":[[0.5,4],["NaN",3],[100000000000000000000,1],["-0",2]]},"Rows":{"$keys":[]},` +
			`"Any":{"$keys":[[{"$type":"float64","$":1},2],[{"$type":"int","$":1},1],[{"$type":"string","$":"a"},3],[null,4],[{"$type":"webtest_test.place","$":{"X":3,"Y":4}},5]]},` +
			`"Waves":{"$keys":[[{"r":"-Infinity","i":"Infinity"},{"r":3,"i":0}],[{"r":1,"i":2},{"r":0,"i":0.5}]]}}]`
		return []json.RawMessage{json.RawMessage(strings.NewReplacer(edit...).Replace(text))}
	}
	if err := webtest.Replay(page, step()); err != nil {
		t.Error(err)
	}
	if err := webtest.Replay(page, step(`"$type":"float64"`, `"$type":null`, `"$type":"int"`, `"$type":null`)); err != nil {
		t.Error("without the names of types:", err)
	}
	for want, list := range map[string][]json.RawMessage{
		`step 0 (open): the state differs: .Lengths has [0,2] only in the browser`:                         step(`"-0"`, `0`),
		`step 0 (open): the state differs: .Lengths has ["NaN",3] only in Go`:                              step(`["NaN",3],`, ``),
		`step 0 (open): the state differs: .Places has [{"X":1,"Y":3},"a"] only in the browser`:            step(`"Y":2`, `"Y":3`),
		`step 0 (open): the state differs: .Any has [{"$":1,"$type":"int"},2] only in the browser`:         step(`"$type":"float64"`, `"$type":"int"`),
		`step 0 (open): the state differs: .Waves has [{"i":2,"r":1},{"i":1.5,"r":0}] only in the browser`: step(`0.5}`, `1.5}`),
		`step 0 (open): the state differs: .Rows is null in the browser and {} in Go`:                      step(`{"$keys":[]}`, `null`),
		`step 0 (open): the state differs: .Rows has [[1,2],null] only in the browser`:                     step(`{"$keys":[]}`, `{"$keys":[[[1,2],null]]}`),
	} {
		if err := webtest.Replay(page, list); err == nil || err.Error() != want {
			t.Errorf("got  %v\nwant %s", err, want)
		}
	}
}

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
