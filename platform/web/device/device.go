// Package device has what a website can do with the computer or phone of a visitor: know
// where it is, show a notification, share something with its apps, print, fill the screen,
// stay awake, save a file, and tell the other tabs of the website something.
//
// Most of it is up to the visitor and the browser. Some browsers don't have everything, and
// others ask the visitor first, who can say no. Then the OK of the event is false, and its
// Body says why: [Unavailable] or [Refused]. So a page always needs another way, such as a
// field for a town next to a button "Near me".
//
// Ask when somebody has pressed a button for it. Browsers refuse most of this otherwise,
// and nobody likes a question before the page has shown anything. All of it needs HTTPS,
// except on your own computer.
package device

import (
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/web"
)

//goweb:adapter device.js

// What Body says in an event whose OK is false.
const (
	Unavailable = "unavailable" // this browser or computer can't do it, or not now
	Refused     = "refused"     // the visitor or the browser doesn't want it, or the visitor has closed the question
)

// Locate asks once where the visitor is. See [Place] for the answer. timeout is the number
// of milliseconds after which nobody waits any more; satellites can take half a minute.
func Locate(b *web.Browser, action string, timeout int) {
	b.Do(web.Effect{Op: "device.locate", ID: action, Num: timeout})
}

// Follow tells the action where the visitor is, and then each time that this changes, until
// [web.Browser.Cancel]. That takes much of a phone's battery.
func Follow(b *web.Browser, action string) { b.Do(web.Effect{Op: "device.follow", ID: action}) }

// Place reads the event of [Locate] or [Follow]: how many degrees north and east of the
// equator and of Greenwich the visitor is, and within how many meters that is right.
// Indoors, it can be many. ok is false if there is no place, and then Body says why.
func Place(e web.Event) (north, east float64, meters int, ok bool) {
	a, rest, _ := strings.Cut(e.Value, " ")
	c, d, found := strings.Cut(rest, " ")
	if !e.OK || !found {
		return 0, 0, 0, false
	}
	north, err1 := strconv.ParseFloat(a, 64)
	east, err2 := strconv.ParseFloat(c, 64)
	meters, err3 := strconv.Atoi(d)
	return north, east, meters, err1 == nil && err2 == nil && err3 == nil
}

// AskToNotify asks the visitor whether this website may show notifications. OK says whether
// it may. Whoever has answered before isn't asked again.
func AskToNotify(b *web.Browser, action string) { b.Do(web.Effect{Op: "device.allowed", ID: action}) }

// Notify shows a notification, as long as the page is open in some tab. The action hears
// when somebody clicks it, and the browser shows this tab then. OK is false if there can't
// be one. Another one for the same action takes the place of the last.
//
// Chrome on Android shows none this way, and an iPhone only for a website that stands on
// its home screen.
func Notify(b *web.Browser, action, title, text string) {
	b.Do(web.Effect{Op: "device.notify", ID: action, Name: title, Text: text})
}

// Share opens the list in which people pick an app or a person to send something to. The
// address can be one of your website, such as "/notes/7". "" stands for this page. Many
// computers have no such list, so offer [web.Browser.Copy] then.
func Share(b *web.Browser, action, title, text, address string) {
	b.Do(web.Effect{Op: "device.share", ID: action, Name: title, Text: address + "\x00" + text})
}

// Paste reads the text on the clipboard, for a button that says "Paste". It comes in Value.
// Some browsers ask first. Ctrl+V needs nothing of this: see the event "paste" of package
// web.
func Paste(b *web.Browser, action string) { b.Do(web.Effect{Op: "device.pasted", ID: action}) }

// Print opens the window in which people print the page or make a PDF of it. Styles in
// "@media print" say how it looks there.
func Print(b *web.Browser) { b.Do(web.Effect{Op: "device.print"}) }

// FillScreen shows one element on the whole screen, or ends that. Escape ends it, too. An
// action with On "fullscreenchange" hears of both. An iPhone only does it with films.
func FillScreen(b *web.Browser, id string, on bool) {
	b.Do(web.Effect{Op: "device.full", ID: id, On: on})
}

// StayAwake keeps the screen on while people only look at it, as with a recipe or a map. It
// ends with the page, and waits while nobody sees it. A browser that doesn't know it does
// nothing, and so does one that saves its battery.
func StayAwake(b *web.Browser, on bool) { b.Do(web.Effect{Op: "device.awake", On: on}) }

// SaveFile gives the visitor a file with this text, as if they had downloaded it, such as
// "notes.csv". Spreadsheets only read letters such as é right in a file that begins with
// "\ufeff".
func SaveFile(b *web.Browser, name, text string) {
	b.Do(web.Effect{Op: "device.save", Name: name, Text: text})
}

// Tell tells something to the other open pages of your website in this browser, such as
// that somebody has signed out. They hear it with [Hear] and the same topic, and this page
// doesn't.
func Tell(b *web.Browser, topic, text string) {
	b.Do(web.Effect{Op: "device.tell", Name: topic, Text: text})
}

// Hear runs the action with each text that another page tells about a topic, in Value,
// until [web.Browser.Cancel].
func Hear(b *web.Browser, action, topic string) {
	b.Do(web.Effect{Op: "device.hear", ID: action, Name: topic})
}
