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
	// Loading runs when code for an event has to be downloaded first, and again
	// if that fails. It is optional.
	Loading func(s *S, b *Browser, load Load)
	// Actions lists the events the page reacts to.
	Actions []Action[S]
}

// An Action connects an event to a function.
type Action[S any] struct {
	// Name identifies the action in reports, and in replies to Fetch and Send.
	Name string
	// On is the browser event, such as "click" or "input". It is empty for an
	// action that only starts through a reply or a timer.
	On string
	// ID is the id of the element to listen on. An empty ID listens on the
	// window.
	ID string
	// Keys limits a "keydown" action to these keys, separated by spaces. The
	// browser's own reaction to them is switched off. "Space" is the space bar.
	Keys string
	// Do is the function to run.
	Do func(s *S, b *Browser, e Event)
}

// Start is what a page knows when it opens.
type Start struct {
	Data    string // the page's own data, as JSON
	Saved   string // what Save stored on an earlier visit, or ""
	Blocked bool   // the browser refuses to store anything
	Visit   string // a random name for this visit
}

// Load reports on code that is being downloaded.
type Load struct {
	Feature string // the name of the Go package being downloaded
	Failed  bool   // false when the download starts, true when it failed
	Reason  string // why it failed
}

// Event is something that happened in the browser.
type Event struct {
	Name   string // the name of the action
	ID     string // the id of the element
	Value  string // the value of a field or button, or the key
	Num    int    // for media, the position in milliseconds
	OK     bool   // false when something the page asked for failed
	Status int    // the HTTP status of a reply, or 0 if there was none
	Body   string // the body of a reply, or why it failed
}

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

// SetValue replaces the value of a field.
func (b *Browser) SetValue(id, value string) { b.Do(Effect{Op: "value", ID: id, Text: value}) }

// SetAttr sets an attribute of an element.
func (b *Browser) SetAttr(id, name, value string) {
	b.Do(Effect{Op: "attr", ID: id, Name: name, Text: value, On: true})
}

// RemoveAttr removes an attribute from an element.
func (b *Browser) RemoveAttr(id, name string) { b.Do(Effect{Op: "attr", ID: id, Name: name}) }

// Show shows or hides an element.
func (b *Browser) Show(id string, on bool) { b.Do(Effect{Op: "show", ID: id, On: on}) }

// Enable makes a button or field usable, or not.
func (b *Browser) Enable(id string, on bool) { b.Do(Effect{Op: "enable", ID: id, On: on}) }

// Focus moves the keyboard focus to an element.
func (b *Browser) Focus(id string) { b.Do(Effect{Op: "focus", ID: id}) }

// Add puts a new, empty element at the end of another one.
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

// Fetch asks for a file. The reply goes to the named action. After timeout
// milliseconds without a complete reply the request is dropped and the action
// gets an event with OK false.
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
func (b *Browser) Put(action, url, body string, timeout int) {
	b.Do(Effect{Op: "put", ID: action, Name: url, Text: body, Num: timeout})
}

// Cancel drops requests, timers and events that wait for the named action. What
// has not run yet will not run.
func (b *Browser) Cancel(action string) { b.Do(Effect{Op: "cancel", ID: action}) }

// Fire runs the named action right after the current one.
func (b *Browser) Fire(action string) { b.Do(Effect{Op: "fire", ID: action}) }

// After runs the named action once, after some milliseconds.
func (b *Browser) After(action string, ms int) { b.Do(Effect{Op: "after", ID: action, Num: ms}) }
