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
	// Keys that are pressed together stand there as "Ctrl+s", "Ctrl+Shift+z",
	// "Alt+ArrowUp" or "Shift+Enter". Ctrl is also the Command key of a Mac. The
	// action only runs for exactly these: "s" doesn't count with Ctrl, nor "Enter"
	// with Shift.
	//
	// The action doesn't run when a field, button or link inside of the element, or
	// anywhere on the page for an action without an ID, has the focus and needs the
	// key itself. A field needs all letters, for example, and Ctrl+z.
	Keys string
	// Prevent switches off what the browser does by itself at this event, such as
	// following a link, opening the menu of the right mouse button, or scrolling. A
	// browser has to know that at once, so Do can't decide it.
	//
	// A link stays with the browser when somebody opens it in a new tab, such as with
	// Ctrl. The browser also follows it before the page's code is there, when the code
	// of the action can't be downloaded, and after the page has stopped. So it should
	// lead to something that your server understands.
	Prevent bool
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
//
// Target tells in which row of a list something happened, or which field has the
// focus, when the action listens on the whole list, or on the window. What stands in
// a button or a link belongs to that, so a picture there makes no difference.
//
// X and Y say how far a mouse, finger or pen is from the upper left corner of the
// element that the action listens on, or of the window, and Width and Height how
// large that is. For "scroll", X and Y are how far it is scrolled, and Width and
// Height how far that can go. For "resize", Width and Height are the new size: an
// element also tells the one that it has at the start. All four are pixels as in
// CSS.
//
// An element with actions for "pointerdown" and "pointermove" hears of each move
// until the finger or button is up, also outside of it. On phones, a finger scrolls
// the page, unless the element has the style touch-action: none.
//
// Something can only be dropped where an action waits for "drop". Then Value is the
// id of the element that was dragged, which needs draggable="true", and Target says
// where it was dropped. A text from elsewhere is in Value, and files are in Files.
type Event struct {
	Name     string // the name of the action
	ID       string // the id of the element, or of the field of a form that changed. For a reply, the address
	Target   string // the id of the innermost element with an id where it happened, see above
	Value    string // the value of a field or button, the key, or the text that was pasted or dropped. For a form, use Form
	Num      int    // for media, the position in milliseconds. For "wheel", how many pixels it turned down
	OK       bool   // false when something the page asked for failed. For "toggle", whether it is open now. For a field, see above
	Restored bool   // nobody changed the field now, but the browser filled it in as on an earlier visit
	X, Y     int    // where it happened, see above
	Width    int    // how wide that place is, see above
	Height   int    // how high it is
	Buttons  int    // the buttons of the mouse that are down: 1 is the left one, a finger or a pen, 2 the right one, 4 the middle one, 8 and 16 those for Back and forward. When one is let go, only that one
	Ctrl     bool   // the key Ctrl was down, or Command on a Mac
	Shift    bool   // the key Shift was down
	Alt      bool   // the key Alt was down, or Option on a Mac
	Files    []File // the files in a field or a form, or that were pasted or dropped. It is only nil if there is no place for files
	Status   int    // the HTTP status of a reply, or 0 if there was none
	Header   Header // the headers of a reply
	Address  string // where a reply came from. It differs from ID when the server sent the browser on to another address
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

// A File is one that a visitor has chosen. What is in it stays in the browser:
// ReadText asks for its text, and a Request takes it to a server.
type File struct {
	Field   string // the name of its field, or "file" if that has none. The server finds the file under this name
	Name    string // such as "cat.png". If someone chose a whole folder, "cats/cat.png"
	Type    string // such as "image/png", or "". It goes by the name, so the file can hold something else
	Size    int    // in bytes
	Time    int    // when it was changed last, in milliseconds since the start of 1970, in UTC
	Address string // an address that only this page knows, for example to show a photo with SetAttr(id, "src", ...)
}

// Header holds the headers of a request or a reply by name.
type Header map[string]string

// Get returns the header with this name, or "". Capital letters make no
// difference. In a reply, browsers write all names in small letters.
func (h Header) Get(name string) string {
	for k, v := range h {
		if small(k) == small(name) {
			return v
		}
	}
	return ""
}

func small(name string) string {
	b := []byte(name)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// A Request is what Browser.Send sends to a server. Most requests need only some
// of its fields, and Fetch, Put, Post and PostForm are shorter for the usual ones.
type Request struct {
	// Action gets the reply, as with Browser.Fetch.
	Action string
	// Method is "GET", "POST", "PUT", "PATCH", "DELETE" or another one. Without it,
	// a request with something to send is a POST, and one without is a GET.
	Method string
	// Address is where it goes. As with Fetch, it is meant for the folder of the page.
	Address string
	// Header adds headers, such as {"Authorization": "Bearer " + token}. Browsers
	// send some by themselves and don't let a page change them, such as Cookie,
	// Host and Origin.
	Header Header
	// Body is the text to send. It counts as JSON unless Header has a Content-Type.
	Body string
	// Form has fields to send in place of a Body, as with PostForm. With the method
	// GET they become a part of the address, as in "/search?q=tea".
	Form Form
	// Files go to the server together with the Form. If there is a list, even an
	// empty one, the server gets a form for files (multipart/form-data), and reads
	// it with FormFile of its http.Request. Event.Files is such a list.
	Files []File
	// BodyFile is one file to send as it is, in place of a Body. Storage services
	// take files this way.
	BodyFile File
	// Cookies sends the visitor's cookies to another website, too, if that allows
	// it. Your own website always gets them.
	Cookies bool
	// Timeout is the number of milliseconds after which the request is dropped, as
	// with Fetch. Without it, that is 30 seconds. Large files need more.
	Timeout int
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

// Send sends a request with everything that Fetch, Put, Post and PostForm have
// no room for: headers, other methods, and files. The reply goes to the action in
// r. Browser.Post says what to think of when no reply comes.
//
// If the browser refuses the request, for example because a text of a visitor
// can't stand in a header, the action gets an event with OK false.
func (b *Browser) Send(r Request) {
	if r.Timeout == 0 {
		r.Timeout = 30000
	}
	text, err := json.Marshal(r)
	if err != nil {
		panic(err)
	}
	b.Do(Effect{Op: "send", ID: r.Action, Name: r.Address, Text: string(text), Num: r.Timeout})
}

// ReadText reads a file as text (UTF-8). The text goes to the named action, as
// Event.Body, with the file's Address in Event.ID.
func (b *Browser) ReadText(action string, f File) {
	b.Do(Effect{Op: "read", ID: action, Name: f.Address})
}

// OpenPage opens another page of this website in place of this one, as a link
// does. An address of another website opens nothing, because an address can come
// from a visitor, or from whoever made a link to this page.
func (b *Browser) OpenPage(address string) { b.Do(Effect{Op: "open", Name: address}) }

// OpenWebsite opens a page of another website in place of this one, such as that
// of a payment service. The address has to come from your server or your code.
func (b *Browser) OpenWebsite(address string) {
	b.Do(Effect{Op: "open", Name: address, On: true})
}

// SetCookie gives this website a cookie for a number of days, which your server
// gets with each request from now on. With 0 days the browser forgets it when it
// is closed, and with fewer it removes the cookie. Safari keeps such cookies for
// seven days at most. If the browser refuses it, the action called "saved" gets
// an event with OK false, as with Save.
//
// A cookie can't hold every character. Those that it can't, and %, become
// something like %20, and url.PathUnescape turns them back on the server.
//
// Every script on the page can read such a cookie. So one that says who somebody
// is should come from your server, with HttpOnly.
func (b *Browser) SetCookie(name, value string, days int) {
	b.Do(Effect{Op: "cookie", Name: name, Text: value, Num: days})
}

// AskBeforeLeaving says whether the browser asks before somebody leaves the page,
// because something there isn't saved. It has its own words for that, and only
// asks those who have clicked or typed something. Chrome also asks before a link
// opens a mail program or a download, although the page stays then. An iPhone
// never asks, so keep a long text with Save, too.
func (b *Browser) AskBeforeLeaving(on bool) { b.Do(Effect{Op: "ask", On: on}) }

// Match asks whether a condition of a style sheet is true for this visitor, such as
// "(max-width: 600px)", "(prefers-color-scheme: dark)" or
// "(prefers-reduced-motion: reduce)". The named action hears of it at once, and
// each time that it changes, with the condition in Event.ID and the answer in OK.
// That ends with Cancel. For a browser that doesn't know the condition, it is false:
// "(width >= 600px)" needs one of 2023, and "(min-width: 600px)" doesn't.
func (b *Browser) Match(action, condition string) {
	b.Do(Effect{Op: "match", ID: action, Name: condition})
}

// Measure asks how large an element is and where it stands. The named action gets
// that in X, Y, Width and Height, counted from the upper left corner of the window,
// with the element in Event.ID. OK is false if the page doesn't show it.
func (b *Browser) Measure(action, id string) { b.Do(Effect{Op: "measure", ID: action, Name: id}) }

// Cancel drops requests, timers and events that wait for the named action. What
// has not run yet will not run.
func (b *Browser) Cancel(action string) { b.Do(Effect{Op: "cancel", ID: action}) }

// Fire runs the named action after the current one, and after those that wait
// already.
func (b *Browser) Fire(action string) { b.Do(Effect{Op: "fire", ID: action}) }

// After runs the named action once, after some milliseconds.
func (b *Browser) After(action string, ms int) { b.Do(Effect{Op: "after", ID: action, Num: ms}) }
