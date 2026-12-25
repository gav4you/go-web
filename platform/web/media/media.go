// Package media plays video and sound with the browser's own player.
//
// Decoding, captions and the picture stay in the browser. Page code only says
// what to do, and hears what happens. From the first time that it uses an
// element with one of the functions here, these actions of the page get events,
// each with the id of the element and, except for "captioned", the position in
// Num:
//
//	playing    the picture moves, or the sound can be heard
//	waiting    nothing has moved for four seconds. "playing" follows when it goes on
//	paused     it stands still
//	time       it got further, about four times a second
//	seeked     it is at another place, because someone or the page moved it
//	ended      it is over
//	broken     it can't be played, or can't go on. Body says why
//	refused    the browser wants another press on Play first
//	captioned  other captions show now, see Captions
//
// A browser can take the damaged rest of a file for its end. That is not
// reported as "ended", but as "broken" with the position where the file broke,
// or the one that was asked for.
package media

import "github.com/gav4you/go-web/platform/web"

//goweb:adapter media.js

// Load starts over with the files that the element has now, or stops it for good
// if there are none. Nothing is downloaded before Play if the page says
// preload="none".
func Load(b *web.Browser, id string) { b.Do(web.Effect{Op: "media.load", ID: id}) }

// Play starts the video or sound with this id. If it has to wait for its data, the
// page hears "waiting", and when nothing new arrives for 15 seconds, it counts as
// broken.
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
// may do it because of its settings. Then the action "captioned" gets the
// language that shows now, or "" if there is none, in Value.
func Captions(b *web.Browser, id, lang string) {
	b.Do(web.Effect{Op: "media.captions", ID: id, Text: lang})
}
