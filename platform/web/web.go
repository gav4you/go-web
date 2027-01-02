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
// A function can wait for a channel, a lock or the clock, and it can start goroutines.
// Meanwhile the functions for other events run. The browser does what a function has asked
// for as soon as all goroutines of the page wait or have ended, and now and then while they
// work.
//
// The same function runs in two places. In the browser it runs as JavaScript
// that goweb made from this Go code. In a test it runs as ordinary Go, and
// Browser.Take shows what it asked for. That is what makes it possible to check
// that both do the same.
package web

import (
	"encoding/json"
	"slices"
	"strings"
)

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
	// Jobs lists what takes so long that a browser does it beside the page, see
	// Browser.Work.
	Jobs []Job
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
	// Links is for a "click" on links that Do answers itself, such as those of a menu.
	// Event.Address says where the link leads. With an ID, that is every link in this
	// element, and without one every link of the page.
	//
	// The browser follows the others as always: those to another website or to a place
	// in this page, files to download, and whatever somebody opens in a new tab. It
	// also does so before the page's code is there, when the code of the action can't
	// be downloaded, and after the page has stopped. So your server should know these
	// addresses, too.
	Links bool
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

// A Job is work that takes long, such as a large calculation. While an action runs, nobody
// can click, type or scroll. Browser.Work has a job done beside the page, so that people go
// on meanwhile.
//
// The function of a job is ordinary Go that a server or a test can call, too. It gets a text
// and returns one, for example with JSON in it, and it can't touch the page.
//
// goweb makes a program of its own from each job, with package variables of its own, and
// each Work starts it anew, with its init functions. So goweb build refuses a job that uses
// a package variable that changes while the page runs, because the job wouldn't notice.
//
// A job can have goroutines. They run one at a time, so they don't make it faster: for that,
// ask for several jobs. The job ends when its function returns, also for those that still run.
type Job struct {
	// Name is for Browser.Work. It can have letters, digits, "-" and "_".
	Name string
	// Do is the function. What it hands to tell reaches the page at once, for example to show
	// how far it is. When it returns an error, the page gets the text of that.
	Do func(input string, tell func(text string)) (string, error)
}

// worked is what the program of a job calls. "end" hears what the page gets, and whether that is a
// result and not the text of an error.
func worked(do func(input string, tell func(text string)) (string, error), input string, tell func(text string), end func(text string, ok bool)) {
	result, err := do(input, tell)
	if err != nil {
		end(err.Error(), false)
		return
	}
	end(result, true)
}

// Start is what a page knows when it opens.
type Start struct {
	Data    string // the page's own data, as JSON
	Saved   string // what Save stored on an earlier visit, or ""
	Blocked bool   // the browser refuses to store anything
	Visit   string // a random name for this visit
	Time    int    // when the page opened, in milliseconds since the start of 1970, in UTC
	Address string // the page's address without the name of the website, such as "/shop?size=L#top". See Path, Query and Fragment
	Site    string // the name of the website, such as "https://example.org"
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
// element also tells the one that it has at the start, and none twice in a row. All four are pixels as in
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
	ID       string // the id of the element, or of the field of a form that changed. For a reply, the address, and for a job, its name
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
	Status   int    // the HTTP status of a reply, or 0 if there was none. For a job, see Browser.Work
	Header   Header // the headers of a reply
	Address  string // where a reply came from. It differs from ID when the server sent the browser on to another address. For "popstate" and "hashchange", the page's address now, and with Links, where the link leads
	Body     string // the body of a reply, or why it failed
	HTML     bool   // Body is HTML from your own server, so SetHTML can show it. Only the browser can say that
	Part     bool   // more will follow. For a reply, Body has what has come so far, see Browser.Stream. For a job, see Browser.Work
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

// Set gives a name this value and no other one.
func (f Form) Set(name, value string) { f[name] = []string{value} }

// Add gives a name one more value.
func (f Form) Add(name, value string) { f[name] = append(f[name], value) }

// Del removes a name with its values.
func (f Form) Del(name string) { delete(f, name) }

// Encode returns the fields as they stand in an address behind the question mark,
// sorted by name, such as "color=red&size=L".
func (f Form) Encode() string {
	var names []string
	for name := range f {
		names = append(names, name)
	}
	slices.Sort(names)
	text := ""
	for _, name := range names {
		for _, value := range f[name] {
			if text != "" {
				text += "&"
			}
			text += encoded(name) + "=" + encoded(value)
		}
	}
	return text
}

// Path returns the path of an address, such as "/shop" for "/shop?size=L#top".
//
// Path, Query and Fragment give what package net/url gives: codes such as %20 become
// the characters that they stand for. But an address can come from anybody, so none of
// the three ever fails. If a % is no code, Path and Fragment leave everything as it is,
// and Query leaves this field out. What isn't UTF-8 becomes U+FFFD.
func Path(address string) string {
	address, _, _ = strings.Cut(address, "#")
	address, _, _ = strings.Cut(address, "?")
	// The name of a website can stand in front.
	if scheme, rest, ok := strings.Cut(address, "//"); ok && (scheme == "" || scheme == "http:" || scheme == "https:") {
		_, address, ok = strings.Cut(rest, "/")
		if ok {
			address = "/" + address
		}
	}
	return meant(address)
}

// Query returns the fields that stand in an address behind the question mark.
func Query(address string) Form {
	f := Form{}
	address, _, _ = strings.Cut(address, "#")
	_, address, _ = strings.Cut(address, "?")
	for more := true; more; {
		var field string
		field, address, more = strings.Cut(address, "&")
		name, value, _ := strings.Cut(strings.ReplaceAll(field, "+", " "), "=")
		name, ok := decoded(name)
		value, fine := decoded(value)
		if ok && fine && field != "" && !strings.Contains(field, ";") {
			f[name] = append(f[name], value)
		}
	}
	return f
}

// Fragment returns what stands in an address behind the #, or "".
func Fragment(address string) string {
	_, address, _ = strings.Cut(address, "#")
	return meant(address)
}

func meant(s string) string {
	if d, ok := decoded(s); ok {
		return d
	}
	return s
}

// decoded returns s with the characters that its codes stand for, or false if a % is
// no code. This and encoded work without bytes, because lists of them make a page
// larger.
func decoded(s string) (string, bool) {
	text := ""
	// How many digits of a code are still to come, and what it has given until now. The
	// same for a character that takes several codes, and the smallest one that needs so
	// many.
	var digits, code, left, char, least rune
	for _, r := range s {
		if digits == 0 {
			if r == '%' {
				digits, code = 2, 0
				continue
			}
			if left > 0 {
				text += "\uFFFD"
				left = 0
			}
			text += string(r)
			continue
		}
		switch {
		case '0' <= r && r <= '9':
			r -= '0'
		case 'A' <= r && r <= 'F':
			r -= 'A' - 10
		case 'a' <= r && r <= 'f':
			r -= 'a' - 10
		default:
			return "", false
		}
		code = code<<4 | r
		digits--
		if digits > 0 {
			continue
		}
		if left > 0 && code>>6 != 2 {
			text += "\uFFFD"
			left = 0
		}
		switch {
		case left > 0:
			char = char<<6 | code&63
			left--
		case code < 0x80:
			char, least = code, 0
		case code>>5 == 6:
			char, left, least = code&31, 1, 0x80
		case code>>4 == 14:
			char, left, least = code&15, 2, 0x800
		case code>>3 == 30:
			char, left, least = code&7, 3, 0x10000
		default:
			char, least = 0, 1
		}
		if left == 0 {
			if char < least {
				char = '\uFFFD'
			}
			text += string(char)
		}
	}
	if left > 0 {
		text += "\uFFFD"
	}
	return text, digits == 0
}

// encoded returns s as it can stand in a field of an address, as url.QueryEscape does.
func encoded(s string) string {
	text := ""
	for _, r := range s {
		switch {
		case 'a' <= r && r <= 'z', 'A' <= r && r <= 'Z', '0' <= r && r <= '9', r == '-', r == '_', r == '.', r == '~':
			text += string(r)
		case r == ' ':
			text += "+"
		case r < 0x80:
			text += code(r)
		case r < 0x800:
			text += code(0xC0|r>>6) + code(0x80|r&63)
		case r < 0x10000:
			text += code(0xE0|r>>12) + code(0x80|r>>6&63) + code(0x80|r&63)
		default:
			text += code(0xF0|r>>18) + code(0x80|r>>12&63) + code(0x80|r>>6&63) + code(0x80|r&63)
		}
	}
	return text
}

func code(b rune) string { return "%" + digit(b>>4) + digit(b&15) }

func digit(d rune) string {
	if d < 10 {
		return string('0' + d)
	}
	return string('A' - 10 + d)
}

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

// ShowDialog opens an element <dialog> in front of the page. Until it's closed again, nobody
// can use the rest of the page, and the keyboard focus stays in the dialog. Escape closes it,
// and so does a button in a <form method="dialog"> inside of it. An action with On "close"
// hears of that, with the value of this button in Value. The focus goes back by itself.
func (b *Browser) ShowDialog(id string) { b.Do(Effect{Op: "dialog", ID: id, On: true}) }

// CloseDialog closes an element <dialog>.
func (b *Browser) CloseDialog(id string) { b.Do(Effect{Op: "dialog", ID: id}) }

// Select moves the focus to a field and selects all of its text, so that the next letter
// takes its place. With another element, it selects the words in it.
func (b *Browser) Select(id string) { b.Do(Effect{Op: "select", ID: id}) }

// Insert puts a text into a field where its cursor is, in place of what is selected there,
// such as an emoji or a name after @. The cursor stands behind it then. No action hears of
// that as of an input.
func (b *Browser) Insert(id, text string) { b.Do(Effect{Op: "insert", ID: id, Text: text}) }

// SetProblem says what is wrong in a field, as the browser does with one that is required:
// it shows the text at the field, and the form can't be sent any more. With "", all is
// well again, so call it with that when the field changes.
func (b *Browser) SetProblem(id, text string) { b.Do(Effect{Op: "problem", ID: id, Text: text}) }

// Add puts a new, empty element at the end of another one. Its id must be new, or
// "". Inside of an svg element, it is a part of the picture.
func (b *Browser) Add(parent, tag, id string) {
	b.Do(Effect{Op: "add", ID: parent, Name: tag, Text: id})
}

// Empty removes everything inside an element.
func (b *Browser) Empty(id string) { b.Do(Effect{Op: "empty", ID: id}) }

// Remove takes an element out of the page, such as one row of a list.
func (b *Browser) Remove(id string) { b.Do(Effect{Op: "remove", ID: id}) }

// MoveBefore puts an element in front of another one, in the same list or elsewhere
// in the page. With "", it goes to the end of the element in which it stands. The
// focus stays where it is.
func (b *Browser) MoveBefore(id, other string) { b.Do(Effect{Op: "move", ID: id, Name: other}) }

// Arrange changes the rows of a list as little as possible. before has the ids of the rows
// that stand in the element now, and after those that should stand there, in their order.
// It removes the ones that are gone, calls add for each new one, and moves the others. So
// a row that stays keeps the focus, the cursor and what somebody has written in it. An id
// can't come twice.
//
// add has to put the row with this id at the end of the element, for example with Add. The
// element holds nothing else than these rows. What is new in a row that stays is for the
// page to change, for example with SetText.
func (b *Browser) Arrange(parent string, before, after []string, add func(id string)) {
	place := map[string]int{}
	for i, id := range after {
		place[id] = i
	}
	// now has the places that the rows should get, in the order in which they stand.
	var now []int
	for _, id := range before {
		if i, ok := place[id]; ok {
			now = append(now, i)
			delete(place, id)
		} else {
			b.Remove(id)
		}
	}
	for i, id := range after {
		if _, ok := place[id]; ok {
			now = append(now, i)
			add(id)
		}
	}
	// The longest part of now that is in order already can stay. ends has the last row of
	// the best one of each length, and links the row in front of each.
	var ends []int
	links := make([]int, len(after))
	for _, n := range now {
		at, end := 0, len(ends)
		for at < end {
			if half := (at + end) / 2; ends[half] < n {
				at = half + 1
			} else {
				end = half
			}
		}
		links[n] = -1
		if at > 0 {
			links[n] = ends[at-1]
		}
		if at == len(ends) {
			ends = append(ends, n)
		} else {
			ends[at] = n
		}
	}
	stays := make([]bool, len(after))
	if len(ends) > 0 {
		for n := ends[len(ends)-1]; n >= 0; n = links[n] {
			stays[n] = true
		}
	}
	next := ""
	for i := len(after) - 1; i >= 0; i-- {
		if !stays[i] {
			b.MoveBefore(after[i], next)
		}
		next = after[i]
	}
}

// SetHTML shows HTML from your server in an element, in place of what stands there.
// It takes the event with the reply to a request. If the server says "text/html" in
// the header Content-Type, that is HTML. Any other reply shows as a text, with all of
// its signs, and so does one from another website. So nothing that a visitor wrote
// can run code here, as long as your server uses html/template or something like it.
//
// Browsers run no <script> in there. An action with the ID of an element that only
// comes this way has to be Optional. One for the whole list finds the row in
// Event.Target. The focus stays in a field if the new HTML has one with the same id.
func (b *Browser) SetHTML(id string, reply Event) {
	b.Do(Effect{Op: "html", ID: id, Text: reply.Body, On: reply.HTML})
}

// AddHTML is SetHTML for the end of an element, such as the next rows of a list. What
// stands there already stays.
func (b *Browser) AddHTML(id string, reply Event) {
	b.Do(Effect{Op: "html", ID: id, Text: reply.Body, On: reply.HTML, Num: 1})
}

// AddHTMLFirst is AddHTML for the beginning of an element, such as a new comment above
// the others.
func (b *Browser) AddHTMLFirst(id string, reply Event) {
	b.Do(Effect{Op: "html", ID: id, Text: reply.Body, On: reply.HTML, Num: 2})
}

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

// Stream is Send for a reply that comes in parts, such as an answer that a server
// writes while people read it. The action gets an event for each part, with Part true
// and all of the text so far in Body, and one at the end as with Send. So it can show
// Body each time that OK is true.
//
// On the server, http.NewResponseController(w).Flush() sends what has been written.
// Timeout counts anew with each part. When somebody leaves the page, or with Cancel,
// the server's r.Context() ends, or writing gives an error.
func (b *Browser) Stream(r Request) {
	if r.Timeout == 0 {
		r.Timeout = 30000
	}
	text, err := json.Marshal(r)
	if err != nil {
		panic(err)
	}
	b.Do(Effect{Op: "stream", ID: r.Action, Name: r.Address, Text: string(text), Num: r.Timeout})
}

// Upload is Send for large files. While they are on their way, the action gets an event
// with Part true for each new percent, and how many it is in Value, such as "45". So it can
// set the attribute value of a progress element to that. The last event has the reply, as
// with Send. After 100, the server may still be busy with what it has got.
//
// Timeout counts anew with each percent. When somebody leaves the page, the upload ends.
func (b *Browser) Upload(r Request) {
	if r.Timeout == 0 {
		r.Timeout = 30000
	}
	text, err := json.Marshal(r)
	if err != nil {
		panic(err)
	}
	b.Do(Effect{Op: "upload", ID: r.Action, Name: r.Address, Text: string(text), Num: r.Timeout})
}

// Listen hears what your server sends by itself, such as a new price or a message in a
// chat. The named action gets an event for each, with its data in Body and its name in
// Value. If a name ends with "html", as in "comment.html", the data is HTML for SetHTML.
// On the server, pages.Tell answers this, or anything else that writes server-sent
// events ("text/event-stream").
//
// When the connection breaks, Listen opens it again. As long as that doesn't work, it
// tries again after a while, and the action hears once that OK is false, with the
// answer of the server in Status and the reason in Body. The page never gets what the
// server sent in between. So let the server begin each connection with what the page
// should show now.
//
// While nobody sees the page, because another tab is in front of it, Listen closes the
// connection. Browsers only open six of them to one website at a time if that has no
// HTTP/2, so with one for each tab, no page would load any more.
//
// Cancel ends it, and so does a server that answers with the status 204. As long as
// neither happened, Listen changes nothing when it's called once more for the same
// action and address.
func (b *Browser) Listen(action, address string) {
	b.Do(Effect{Op: "listen", ID: action, Name: address})
}

// ListenAlways is Listen that goes on while nobody sees the page, for example to count
// new messages in its title.
func (b *Browser) ListenAlways(action, address string) {
	b.Do(Effect{Op: "listen", ID: action, Name: address, On: true})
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

// PushAddress gives this page another address of the website, without opening another
// page: "?size=L" for a filter, "#photo-3" for a picture in front of the others, or
// "/shoes/12". Back leads to the address before it. Then the page's action for
// "popstate" shows what belongs to the one in Event.Address, and a page without such an
// action can't use PushAddress.
//
// As in a link, "?" and "#" change the address that the page has now, and what begins
// with / counts from the start of the website. With nothing behind them, "?" and "#"
// take that part away. The address that the page has already changes nothing, and
// neither does one of another website, because an address can come from a visitor.
//
// When somebody loads the page again, or gets a link to it, your server gets this
// address, and has to answer it with this page. Open finds it in Start.Address.
//
// If the path is another one, the page scrolls to its beginning, as with a link.
func (b *Browser) PushAddress(address string) { b.Do(Effect{Op: "push", Name: address}) }

// ReplaceAddress is PushAddress without a step for Back, and without scrolling. It is
// for what changes often, such as the words of a search while somebody types.
func (b *Browser) ReplaceAddress(address string) { b.Do(Effect{Op: "replace", Name: address}) }

// GoBack does the same as the browser's button for Back, for example when somebody
// closes a picture that PushAddress has opened. Whoever began with this page leaves it
// that way, or nothing happens in a new tab.
func (b *Browser) GoBack() { b.Do(Effect{Op: "back"}) }

// ScrollTo scrolls until an element is at the upper edge, as a link to its id does.
// With "", that is the beginning of the page. The style scroll-margin-top leaves room
// for a bar that covers the edge.
func (b *Browser) ScrollTo(id string) { b.Do(Effect{Op: "scroll", ID: id, On: true}) }

// Reveal scrolls no further than it takes to see an element, such as the newest
// message of a chat. It also scrolls the list in which that stands, and the focus stays
// where it is.
func (b *Browser) Reveal(id string) { b.Do(Effect{Op: "scroll", ID: id}) }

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

// WhenVisible runs the named action once, as soon as a part of the element can be seen:
// at once, or when somebody has scrolled there. The element is in Event.ID. The action
// can ask again. So a list gets its next rows when its end comes into view, and more of
// them as long as there is room. Ask again when the rows are there, because the end can be
// seen until then. As long as an action waits for an element, asking once more changes
// nothing.
func (b *Browser) WhenVisible(action, id string) {
	b.Do(Effect{Op: "visible", ID: action, Name: id, On: true})
}

// WhenHidden runs the named action once, as soon as nothing of the element can be seen,
// for example to stop a film. It can be scrolled away, hidden, or gone from the page.
func (b *Browser) WhenHidden(action, id string) {
	b.Do(Effect{Op: "visible", ID: action, Name: id})
}

// Copy puts a text on the clipboard. The named action hears whether that worked.
// Browsers only allow it when somebody has just clicked or pressed a key. So have the
// text ready by then: after a request, it can be too late.
func (b *Browser) Copy(action, text string) {
	b.Do(Effect{Op: "copy", ID: action, Text: text})
}

// Work has one of the page's Jobs done beside the page, with this input. The named action
// gets an event with the result in Body and the name of the job in ID. If the job returns an
// error, OK is false, and Body has its text.
//
// Before that, the action gets an event for each text that the job tells, with Part true.
// The same text twice in a row counts once, so a job can tell its percentage in each round.
//
// The browser downloads the code of a job when it's needed for the first time. If that
// fails, OK is false, and Status has what the server answered, or 0. Status is 200 as soon
// as the job runs.
//
// Several jobs run at the same time, as many as the computer has processors without the one
// that the page needs, and the first one that is ready answers first. When only the last
// one counts, as in a search, call Cancel before Work. It ends those that run for this
// action, and so does leaving the page. If a job panics, the page stops, as with an action.
func (b *Browser) Work(action, job, input string) {
	b.Do(Effect{Op: "work", ID: action, Name: job, Text: input})
}

// Cancel drops requests, jobs, timers and events that wait for the named action. What
// has not run yet will not run.
func (b *Browser) Cancel(action string) { b.Do(Effect{Op: "cancel", ID: action}) }

// Fire runs the named action after the current one, and after those that wait
// already.
func (b *Browser) Fire(action string) { b.Do(Effect{Op: "fire", ID: action}) }

// After runs the named action once, after some milliseconds.
func (b *Browser) After(action string, ms int) { b.Do(Effect{Op: "after", ID: action, Num: ms}) }

// NextFrame runs the named action once, right before the browser shows the page's next
// picture. For something that moves, the action asks again each time, and Event.Time says
// how far it should be by then: most screens show 60 pictures in a second, and others 120.
// It's always later than the last time. While nobody can see the page, the action waits.
func (b *Browser) NextFrame(action string) { b.Do(Effect{Op: "frame", ID: action}) }
