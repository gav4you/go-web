// Package webtest runs a page as ordinary Go, without a browser.
//
// A Session does what the browser adapter does with the functions of a page: it
// runs one at a time and records what each asks for. It doesn't carry requests
// out. The test plays the browser and fires the events that would follow. Only a job
// can run here, too, see Session.Work.
//
// Replay takes the steps that a browser recorded, runs them again in Go, and
// reports where the two differ.
package webtest

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"iter"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/gav4you/go-web/platform/web"
)

// Recorder is a script for a browser under test. It has to run before the page
// does. The page has to be built with tracing on. The steps are in the global
// variable gowebSteps, in the form that Replay reads.
//
//go:embed record.js
var Recorder string

// Step is one function of the page that ran.
type Step struct {
	Name    string       // the action, or "open" or "loading"
	Input   any          // a web.Start, web.Load or web.Event
	Effects []web.Effect // what the function asked for
	State   string       // the state after it, as JSON
}

// Session is a page that is open.
type Session[S any] struct {
	State *S
	Steps []Step

	page    web.Page[S]
	browser web.Browser
}

// Open opens a page.
func Open[S any](p web.Page[S], start web.Start) *Session[S] {
	s := &Session[S]{State: new(S), page: p}
	s.follow(s.run("open", start))
	return s
}

// Fire runs an action, and then the actions that it asks for with Browser.Fire,
// in the order of a browser. It returns what the action itself asked for.
func (s *Session[S]) Fire(name string, e web.Event) []web.Effect {
	e.Name = name
	list := s.run(name, e)
	s.follow(list)
	return list
}

// Loading tells the page that code is being downloaded.
func (s *Session[S]) Loading(l web.Load) []web.Effect {
	list := s.run("loading", l)
	s.follow(list)
	return list
}

func (s *Session[S]) follow(list []web.Effect) {
	for waiting := after(nil, list); len(waiting) > 0; {
		name := waiting[0]
		waiting = after(waiting[1:], s.run(name, web.Event{Name: name, OK: true}))
	}
}

// after returns the actions that wait for their turn after some requests.
func after(waiting []string, list []web.Effect) []string {
	for _, e := range list {
		switch e.Op {
		case "fire":
			waiting = append(waiting, e.ID)
		case "cancel":
			waiting = slices.DeleteFunc(waiting, func(name string) bool { return name == e.ID })
		}
	}
	return waiting
}

// run runs one function of the page.
func (s *Session[S]) run(name string, input any) []web.Effect {
	switch x := input.(type) {
	case web.Start:
		s.page.Open(s.State, &s.browser, x)
	case web.Load:
		if s.page.Loading == nil {
			return nil
		}
		s.page.Loading(s.State, &s.browser, x)
	case web.Event:
		s.action(name).Do(s.State, &s.browser, x)
	}
	list := s.browser.Take()
	for _, e := range list {
		switch e.Op {
		case "fetch", "put", "post", "postform", "send", "stream", "listen", "read", "after", "frame", "cancel", "fire", "match", "measure", "visible", "copy", "canvas.file", "canvas.measure":
			s.action(e.ID) // a name that the page doesn't have stops it in a browser, too
		case "work":
			s.action(e.ID)
			s.job(e.Name)
		}
	}
	s.Steps = append(s.Steps, Step{name, input, list, Dump(s.State)})
	return list
}

func (s *Session[S]) action(name string) web.Action[S] {
	for _, a := range s.page.Actions {
		if a.Name == name {
			return a
		}
	}
	panic(fmt.Sprintf("the page has no action %q", name))
}

func (s *Session[S]) job(name string) web.Job {
	for _, j := range s.page.Jobs {
		if j.Name == name {
			return j
		}
	}
	panic(fmt.Sprintf("the page has no job %q", name))
}

// Work does a job that Browser.Work has asked for. e is that request, see Find. It returns
// what the action gets then: an event for each text that the job tells, and one with the
// result. So a test can hand them to Fire:
//
//	for _, x := range s.Work(e) {
//		s.Fire(e.ID, x)
//	}
func (s *Session[S]) Work(e web.Effect) []web.Event {
	if e.Op != "work" {
		panic(fmt.Sprintf("this isn't what Browser.Work asks for: %+v", e))
	}
	return slices.Collect(s.says(e))
}

// says does a job as far as somebody asks for what it says.
func (s *Session[S]) says(e web.Effect) iter.Seq[web.Event] {
	do := s.job(e.Name).Do
	return func(yield func(web.Event) bool) {
		event := func(text string, ok, part bool) {
			yield(web.Event{Name: e.ID, ID: e.Name, Status: 200, Body: whole(text), OK: ok, Part: part})
		}
		var last *string
		result, err := do(whole(e.Text), func(text string) {
			if last == nil || *last != text {
				event(text, true, true)
			}
			last = &text
		})
		if err != nil {
			event(err.Error(), false, false)
		} else {
			event(result, true, false)
		}
	}
}

// whole puts U+FFFD in the place of each byte that is no letter, as a browser does with
// everything that goes from one program to another.
func whole(text string) string { return string([]rune(text)) }

// Find returns the first request with an operation and an ID.
func Find(list []web.Effect, op, id string) (web.Effect, bool) {
	for _, e := range list {
		if e.Op == op && e.ID == id {
			return e, true
		}
	}
	return web.Effect{}, false
}

// Request returns what Browser.Send or Browser.Stream was asked to send. e is a request
// with the operation "send" or "stream", see Find.
func Request(e web.Effect) web.Request {
	var r web.Request
	if err := json.Unmarshal([]byte(e.Text), &r); e.Op != "send" && e.Op != "stream" || err != nil {
		panic(fmt.Sprintf("this isn't what Browser.Send asks for: %+v", e))
	}
	return r
}

// Replay runs the steps that a browser recorded as ordinary Go. Every step has
// to ask for the same things and leave the same state, and every job has to say the
// same. Each step is an array: [name, input, effects, state].
func Replay[S any](p web.Page[S], steps []json.RawMessage) error {
	s := &Session[S]{State: new(S), page: p}
	var fired []string
	var works []*work
	for i, raw := range steps {
		var parts []json.RawMessage
		var name string
		if err := json.Unmarshal(raw, &parts); err != nil {
			return err
		}
		if len(parts) != 4 {
			return fmt.Errorf("step %d has %d parts instead of 4", i, len(parts))
		}
		if err := json.Unmarshal(parts[0], &name); err != nil {
			return err
		}
		var list []web.Effect
		switch name {
		case "open":
			var x web.Start
			if err := json.Unmarshal(parts[1], &x); err != nil {
				return err
			}
			list = s.run(name, x)
		case "loading":
			var x web.Load
			if err := json.Unmarshal(parts[1], &x); err != nil {
				return err
			}
			list = s.run(name, x)
		default:
			var x web.Event
			if err := json.Unmarshal(parts[1], &x); err != nil {
				return err
			}
			var err error
			if works, err = heard(works, x); err != nil {
				return fmt.Errorf("step %d (%s): %w", i, name, err)
			}
			list = s.run(name, x)
			for i, n := range fired {
				if n == name {
					fired = append(fired[:i], fired[i+1:]...)
					break
				}
			}
		}
		if at := differ(parts[2], Dump(append([]web.Effect{}, list...))); at != "" {
			return fmt.Errorf("step %d (%s): the requests differ: %s", i, name, at)
		}
		if at := differ(parts[3], s.Steps[len(s.Steps)-1].State); at != "" {
			return fmt.Errorf("step %d (%s): the state differs: %s", i, name, at)
		}
		fired = after(fired, list)
		for _, e := range list {
			switch e.Op {
			case "work":
				next, _ := iter.Pull(s.says(e))
				works = append(works, &work{action: e.ID, job: e.Name, next: next})
			case "cancel":
				works = slices.DeleteFunc(works, func(w *work) bool { return w.action == e.ID })
			}
		}
	}
	if len(steps) == 0 {
		return fmt.Errorf("no steps were recorded")
	}
	if len(fired) > 0 {
		return fmt.Errorf("Browser.Fire asked for %q, which never ran", fired)
	}
	return nil
}

// work is a job that runs in the browser. Go does it only as far as the browser has come,
// because one that the page has ended may go on for years.
type work struct {
	action, job string
	next        func() (web.Event, bool)
	event       *web.Event // what it says next, as soon as that is known
	begun       bool
}

func (w *work) says() web.Event {
	if w.event == nil {
		x, _ := w.next()
		w.event, w.begun = &x, true
	}
	return *w.event
}

// heard finds the job that a browser's event is from, and takes the event from what that
// one has still to say in Go.
func heard(works []*work, x web.Event) ([]*work, error) {
	var from *work
	// Those that haven't said anything yet come first. Another one may have nothing more to say.
	for _, begun := range []bool{false, true} {
		for i, w := range works {
			if w.action != x.Name || w.job != x.ID || w.begun != begun && w.event == nil {
				continue
			}
			from = w
			if x.Status == 200 {
				if e := w.says(); e.OK != x.OK || e.Body != x.Body || e.Part != x.Part {
					continue
				}
			}
			if w.event = nil; !x.Part {
				return slices.Delete(works, i, i+1), nil
			}
			return works, nil
		}
	}
	if from == nil {
		return works, nil // the event has nothing to do with a job
	}
	return nil, fmt.Errorf("the job %s says %.200s in the browser and %.200s in Go", x.ID, show(x.Body), show(from.says().Body))
}

// differ compares two JSON texts and describes the first difference.
func differ(browser json.RawMessage, native string) string {
	a, err := parse(string(browser))
	if err != nil {
		return "the browser's side is not JSON: " + err.Error()
	}
	b, err := parse(native)
	if err != nil {
		return "Go's side is not JSON: " + err.Error()
	}
	return compare("", a, b)
}

// parse reads JSON and keeps every digit of its numbers.
func parse(text string) (any, error) {
	var v any
	d := json.NewDecoder(strings.NewReader(text))
	d.UseNumber()
	err := d.Decode(&v)
	return v, err
}

func compare(at string, a, b any) string {
	switch x := a.(type) {
	case []any:
		y, ok := b.([]any)
		if !ok {
			break
		}
		for i := range min(len(x), len(y)) {
			if d := compare(fmt.Sprintf("%s[%d]", at, i), x[i], y[i]); d != "" {
				return d
			}
		}
		if len(x) != len(y) {
			return fmt.Sprintf("%s has %d elements in the browser and %d in Go", at, len(x), len(y))
		}
		return ""
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok {
			break
		}
		if t, ok := x["$type"]; ok && t == nil { // the page was built without the names of types
			if _, ok := y["$"]; !ok {
				return ""
			}
			return compare(at, x["$"], y["$"])
		}
		if list, ok := x["$keys"].([]any); ok { // a map with keys that have no name, in any order
			rest, _ := y["$keys"].([]any)
			rest = slices.Clone(rest)
			for _, v := range list {
				i := slices.IndexFunc(rest, func(w any) bool { return compare("", v, w) == "" })
				if i < 0 {
					return fmt.Sprintf("%s has %.200s only in the browser", at, show(v))
				}
				rest = slices.Delete(rest, i, i+1)
			}
			if len(rest) > 0 {
				return fmt.Sprintf("%s has %.200s only in Go", at, show(rest[0]))
			}
			return ""
		}
		for k, v := range x {
			w, ok := y[k]
			if !ok {
				return fmt.Sprintf("%s.%s only exists in the browser", at, k)
			}
			if d := compare(at+"."+k, v, w); d != "" {
				return d
			}
		}
		for k := range y {
			if _, ok := x[k]; !ok {
				return fmt.Sprintf("%s.%s only exists in Go", at, k)
			}
		}
		return ""
	case string:
		// The recorder writes a BigInt like this.
		if n, ok := b.(json.Number); ok && x == n.String()+"n" {
			return ""
		}
	case json.Number:
		if y, ok := b.(json.Number); ok && strings.ContainsAny(x.String()+y.String(), ".eE") {
			f, _ := x.Float64()
			g, _ := y.Float64()
			if f == g {
				return ""
			}
		}
	}
	if reflect.DeepEqual(a, b) {
		return ""
	}
	return fmt.Sprintf("%s is %.200s in the browser and %.200s in Go", at, show(a), show(b))
}

func show(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// Dump writes a value as JSON with the names that it has in Go: tags don't
// count, and private fields are part of it. Numbers that JSON doesn't know are
// written as text.
func Dump(v any) string {
	var b strings.Builder
	dump(&b, reflect.ValueOf(v))
	return b.String()
}

func number(x float64) string {
	switch {
	case math.IsNaN(x):
		return `"NaN"`
	case math.IsInf(x, 1):
		return `"Infinity"`
	case math.IsInf(x, -1):
		return `"-Infinity"`
	case x == 0 && math.Signbit(x):
		return `"-0"`
	}
	return show(x)
}

func dump(b *strings.Builder, v reflect.Value) {
	switch v.Kind() {
	case reflect.Bool:
		fmt.Fprint(b, v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		fmt.Fprint(b, v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		fmt.Fprint(b, v.Uint())
	case reflect.Float32, reflect.Float64:
		b.WriteString(number(v.Float()))
	case reflect.Complex64, reflect.Complex128:
		z := v.Complex()
		b.WriteString(`{"r":` + number(real(z)) + `,"i":` + number(imag(z)) + "}")
	case reflect.String:
		b.WriteString(show(v.String()))
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			b.WriteString("null")
			return
		}
		b.WriteByte('[')
		for i := range v.Len() {
			if i > 0 {
				b.WriteByte(',')
			}
			dump(b, v.Index(i))
		}
		b.WriteByte(']')
	case reflect.Map:
		if v.IsNil() {
			b.WriteString("null")
			return
		}
		switch v.Type().Key().Kind() {
		case reflect.Pointer, reflect.Struct, reflect.Array, reflect.Interface, reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
			// Several pointers can lead to the same value, and the others have no name.
			separator := `{"$keys":[`
			for iter := v.MapRange(); iter.Next(); separator = "," {
				b.WriteString(separator + "[")
				dump(b, iter.Key())
				b.WriteByte(',')
				dump(b, iter.Value())
				b.WriteByte(']')
			}
			if v.Len() > 0 {
				b.WriteString("]}")
				return
			}
		}
		b.WriteByte('{')
		for i, k := range v.MapKeys() {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(show(fmt.Sprint(k)) + ":")
			dump(b, v.MapIndex(k))
		}
		b.WriteByte('}')
	case reflect.Struct:
		b.WriteByte('{')
		first := true
		for i := range v.NumField() {
			if v.Type().Field(i).Name == "_" {
				continue
			}
			if !first {
				b.WriteByte(',')
			}
			first = false
			b.WriteString(show(v.Type().Field(i).Name) + ":")
			dump(b, v.Field(i))
		}
		b.WriteByte('}')
	case reflect.Pointer:
		if v.IsNil() {
			b.WriteString("null")
			return
		}
		dump(b, v.Elem())
	case reflect.Interface:
		if v.IsNil() {
			b.WriteString("null")
			return
		}
		// The text of an error about JSON may differ, so only its type counts.
		name := v.Elem().Type().String()
		b.WriteString(`{"$type":` + show(name))
		if !strings.HasPrefix(name, "*json.") {
			b.WriteString(`,"$":`)
			dump(b, v.Elem())
		}
		b.WriteByte('}')
	case reflect.Func:
		if v.IsNil() {
			b.WriteString("null")
			return
		}
		b.WriteString(`"func"`)
	default:
		b.WriteString(show(v.Kind().String()))
	}
}
