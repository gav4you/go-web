// Package media plays video and sound with the browser's own player.
//
// Decoding, captions and the picture stay in the browser. Page code only says
// what to do and gets events back: "playing", "pause", "timeupdate", "seeked",
// "ended" and "error" on the media element, each with the position in Num.
//
// A browser can take the damaged rest of a file for its end. That is not
// reported as "ended". Instead, the action called "broken" gets the position
// where the file broke, or the one that was asked for.
package media

import "github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"

//goweb:adapter media.js

// Load starts over with the files that the element has now, or stops it for good
// if there are none. Nothing is downloaded before Play if the page says
// preload="none".
func Load(b *web.Browser, id string) { b.Do(web.Effect{Op: "media.load", ID: id}) }

// Play starts the video or sound with this id. If the browser wants a new press
// first, the action called "refused" gets an event. If it can't play any of the
// files, or can't go on, "broken" does. Num is where it stopped, in milliseconds,
// and Body says why. A video that waits also counts as broken once nothing new
// has arrived for 15 seconds.
func Play(b *web.Browser, id string) { b.Do(web.Effect{Op: "media.play", ID: id}) }

// Pause pauses it.
func Pause(b *web.Browser, id string) { b.Do(web.Effect{Op: "media.pause", ID: id}) }

// Seek moves to a position in milliseconds.
func Seek(b *web.Browser, id string, ms int) {
	b.Do(web.Effect{Op: "media.seek", ID: id, Num: ms})
}

// Captions shows the captions in one language and hides the others. An empty
// language hides them all.
//
// People can also switch captions with the browser's own controls, and a phone
// may do it because of its settings. Then the action called "captioned" gets
// the language that shows now, or "" if there is none, in Value.
func Captions(b *web.Browser, id, lang string) {
	b.Do(web.Effect{Op: "media.captions", ID: id, Text: lang})
}
