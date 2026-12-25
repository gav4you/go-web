// Package web is the contract between page code written in Go and the browser.
//
// Page code never touches the browser directly. A function gets the state of
// the page, a Browser to ask for changes, and the Event that happened:
//
//	func Play(s *State, b *web.Browser, e web.Event) {
//		s.Playing = true
//		b.SetText("status", "Playing")
//	}
//
// The same function runs in two places. In the browser it runs as JavaScript
// that goweb made from this Go code. In a test it runs as ordinary Go, and
// Browser.Take shows what it asked for. That is what makes it possible to check
// that both do the same.
package web

import "encoding/json"

//goweb:adapter web.js

// A Page says what runs when a page opens and what runs for each event.
//
// goweb reads the Page from the source code, so it has to be written as one
// package-level variable whose functions are named directly.
//
// Functions in the same package as the Page are part of the opening download.
// Functions in other packages are downloaded the first time one of their events
// happens, when that is safe and makes the opening smaller.
type Page[S any] struct {
	// Open runs once, when the page opens.
	Open func(s *S, b *Browser, start Start)
	// Loading runs when code for an event has to be downloaded first, again if
	// that takes more than four seconds, and when it fails. It is optional.
	Loading func(s *S, b *Browser, load Load)
	// Actions lists the events the page reacts to.
	Actions []Action[S]
}

// An Action connects an event to a function.
type Action[S any] struct {
	// Name identifies the action in reports, and in replies to requests.
	Name string
	// On is the browser event, such as "click" or "input". It is empty for an
	// action that only starts through a reply or a timer. A click that comes before
	// the page's code is there runs its actions as soon as the page has opened.
	On string
	// ID is the id of the element to listen on. Without ID and Form, the action
	// listens on the window.
	ID string
	// Form is the id of a form to listen on, in place of ID. Its events, such as
	// "submit", "input" and "change", bring all fields along, see Event.Form. The
	// browser doesn't send the form itself, because the function decides that.
	Form string
	// Keys limits a "keydown" action to these keys, separated by spaces. The
	// browser's own reaction to them is switched off. "Space" is the space bar.
	//
	// The action doesn't run when a field, button or link inside of the element, or
	// anywhere on the page for an action without an ID, has the focus and needs the
	// key itself. A field needs all letters, for example. Keys pressed together with
	// Ctrl, Alt or the Windows or Command key don't count, nor those with a name,
	// such as Enter, together with Shift.
	Keys string
	// Native is for a "submit" of a form that the server also understands without
	// page code. The browser then sends the form itself before the page's code is
	// there, when the code of the action can't be downloaded, and after the page has
	// stopped.
	Native bool
	// Custom is for an event that no browser sends by itself, such as one of another
	// script. Without it, goweb build refuses a name for On that it doesn't know,
	// because most of the time that is a mistake.
	Custom bool
	// Optional is for an element that only some visitors get, or that comes later.
	// Without it, a page stops when it has no element with this id, because most of
	// the time that is a mistake.
	Optional bool
	// Do is the function to run.
	Do func(s *S, b *Browser, e Event)
}

// Start is what a page knows when it opens.
type Start struct {
	Data    string // the page's own data, as JSON
	Saved   string // what Save stored on an earlier visit, or ""
	Blocked bool   // the browser refuses to store anything
	Visit   string // a random name for this visit
	Time    int    // when the page opened, in milliseconds since the start of 1970, in UTC
}

// Load reports on code that is being downloaded.
type Load struct {
	Feature string // the name of the Go package being downloaded, or its import path if the page has two of that name
	Slow    bool   // the download goes on, but it has taken four seconds
	Failed  bool   // it failed. The next event that needs the code tries again
	Gone    bool   // it failed because the server has no such file any more, so there is a newer version of the page
	Reason  string // why it failed
}

// Event is something that happened in the browser.
//
// When a field changes, OK is false for a box that is not ticked, and for a
// number or date that can't be read. Value is "" then for a number or date.
//
// When a page opens, its actions for "input" and "change" also get events for
// the fields that someone filled in before the code was there. The same goes for
// those that the browser fills in again after Back, or when the page is loaded
// again. Then Restored is true: the page should show what fits, but not send
// anything a second time.
type Event struct {
	Name     string // the name of the action
	ID       string // the id of the element, or of the field of a form that changed. For a reply, the address
	Value    string // the value of a field or button, or the key. For a form, use Form
	Num      int    // for media, the position in milliseconds
	OK       bool   // false when something the page asked for failed. For a field, see above
	Restored bool   // nobody changed the field now, but the browser filled it in as on an earlier visit
	Status   int    // the HTTP status of a reply, or 0 if there was none
	Body     string // the body of a reply, or why it failed
	Time     int    // when it happened, in milliseconds since the start of 1970, in UTC
}

// Form returns the fields of a form. The event has to come from an action with
// a Form.
func (e Event) Form() Form {
	var all struct{ Fields Form }
	if err := json.Unmarshal([]byte(e.Value), &all); err != nil {
		return nil
	}
	return all.Fields
}

// Form holds the fields of a form by name. A name can have several values, such
// as boxes that are ticked. Boxes that are not ticked are missing, and so are
// files. The lines of a long text end with "\r\n".
//
// All this is as in url.Values, and as the browser sends a form without page
// code. So one function can check a form in both places. On the server it gets
// web.Form(r.PostForm).
type Form map[string][]string

// Get returns the first value with this name, or "".
func (f Form) Get(name string) string {
	if list := f[name]; len(list) > 0 {
		return list[0]
	}
	return ""
}

// Has reports whether there is a value with this name.
func (f Form) Has(name string) bool { return len(f[name]) > 0 }

// Effect is one thing page code asks the browser to do.
type Effect struct {
	Op   string    // what to do
	ID   string    // the element to do it to, or the action that gets the reply
	Name string    // the name of an attribute, or an address
	Text string    // text, or the body of a request
	Num  int       // a number, such as a time in milliseconds
	On   bool      // on or off
	List []float64 // numbers for graphics
}

// Browser collects what page code asks for. Requests are carried out in order,
// after the function returns.
type Browser struct {
	effects []Effect
}

// Do adds a request. Adapter packages use it to offer new operations.
func (b *Browser) Do(e Effect) { b.effects = append(b.effects, e) }

// Take returns the collected requests and forgets them.
func (b *Browser) Take() []Effect {
	list := b.effects
	b.effects = nil
	return list
}

// SetText replaces the text of an element.
func (b *Browser) SetText(id, text string) { b.Do(Effect{Op: "text", ID: id, Text: text}) }

// SetValue replaces the value of a field. Whoever is writing in it stays at the
// same place in the text.
func (b *Browser) SetValue(id, value string) { b.Do(Effect{Op: "value", ID: id, Text: value}) }

// SetAttr sets an attribute of an element. "checked", "selected", "muted" and the
// "value" of an input also change what the element shows now.
//
// Attributes must not hold code, so onclick, srcdoc and the like stop the page.
// An address with "javascript:" becomes "about:invalid", as it may come from a
// visitor.
func (b *Browser) SetAttr(id, name, value string) {
	b.Do(Effect{Op: "attr", ID: id, Name: name, Text: value, On: true})
}

// RemoveAttr removes an attribute from an element.
func (b *Browser) RemoveAttr(id, name string) { b.Do(Effect{Op: "attr", ID: id, Name: name}) }

// Show shows or hides an element, with the attribute hidden. A style sheet that
// gives the element a display can overrule that, unless it also says
// [hidden] { display: none !important }.
func (b *Browser) Show(id string, on bool) { b.Do(Effect{Op: "show", ID: id, On: on}) }

// Enable makes a button or field usable, or not.
func (b *Browser) Enable(id string, on bool) { b.Do(Effect{Op: "enable", ID: id, On: on}) }

// Focus moves the keyboard focus to an element. Text such as a heading can get it,
// too.
func (b *Browser) Focus(id string) { b.Do(Effect{Op: "focus", ID: id}) }

// Add puts a new, empty element at the end of another one. Its id must be new, or
// "". Inside of an svg element, it is a part of the picture.
func (b *Browser) Add(parent, tag, id string) {
	b.Do(Effect{Op: "add", ID: parent, Name: tag, Text: id})
}

// Empty removes everything inside an element.
func (b *Browser) Empty(id string) { b.Do(Effect{Op: "empty", ID: id}) }

// Save stores text for this page in the browser. If the browser refuses, the
// action called "saved" gets an event with OK false.
func (b *Browser) Save(text string) { b.Do(Effect{Op: "save", Text: text}) }

// Forget removes what Save stored.
func (b *Browser) Forget() { b.Do(Effect{Op: "forget"}) }

// Fetch asks for a file. The reply goes to the named action, with the address in
// Event.ID. After timeout milliseconds without a complete reply the request is
// dropped and the action gets an event with OK false.
//
// The replies to several requests can come in any order. When only the last one
// counts, as in a search, call Cancel first.
func (b *Browser) Fetch(action, url string, timeout int) {
	b.Do(Effect{Op: "fetch", ID: action, Name: url, Num: timeout})
}

// Refetch is Fetch without the copy that the browser may have kept. It is for
// another attempt after an answer that was wrong.
func (b *Browser) Refetch(action, url string, timeout int) {
	b.Do(Effect{Op: "fetch", ID: action, Name: url, Num: timeout, On: true})
}

// Put sends JSON to the server with the PUT method. The reply goes to the named
// action, as with Fetch. It is sent once: page code decides whether to repeat it.
//
// The request goes on when the page is closed, as long as all that are on their
// way have less than 64 KB together. For more, the page has to stay open.
func (b *Browser) Put(action, url, body string, timeout int) {
	b.Do(Effect{Op: "put", ID: action, Name: url, Text: body, Num: timeout})
}

// Post is Put with the POST method. When no reply came, the server may have got
// the request all the same. So give it something that lets the server notice a
// second one, such as a key made from Start.Visit.
func (b *Browser) Post(action, url, body string, timeout int) {
	b.Do(Effect{Op: "post", ID: action, Name: url, Text: body, Num: timeout})
}

// PostForm is Post with fields in place of JSON. The server gets them as if the
// browser had sent the form itself. Only the header Accept is different: then it
// would ask for text/html.
func (b *Browser) PostForm(action, url string, form Form, timeout int) {
	text, err := json.Marshal(form)
	if err != nil {
		panic(err)
	}
	b.Do(Effect{Op: "postform", ID: action, Name: url, Text: string(text), Num: timeout})
}

// Cancel drops requests, timers and events that wait for the named action. What
// has not run yet will not run.
func (b *Browser) Cancel(action string) { b.Do(Effect{Op: "cancel", ID: action}) }

// Fire runs the named action after the current one, and after those that wait
// already.
func (b *Browser) Fire(action string) { b.Do(Effect{Op: "fire", ID: action}) }

// After runs the named action once, after some milliseconds.
func (b *Browser) After(action string, ms int) { b.Do(Effect{Op: "after", ID: action, Num: ms}) }
