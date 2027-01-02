// Package rich lets people write a text with bold words, links, headings and lists.
//
// Any element can become such an editor:
//
//	<div id="note"></div>
//
//	func Open(s *State, b *web.Browser, start web.Start) {
//		rich.Set(b, "note", s.Note)
//		rich.Edit(b, "changed", "note")
//	}
//
// The text goes around as a short piece of HTML, such as
//
//	<p>Bring <strong>two</strong> lamps</p><ul><li>one red</li></ul>
//
// It only ever has these tags: p, h2, h3, ul, ol and li, strong, em, u and s, br, and a
// with an address. What else browsers and other programs put into such a text, like
// colors, pictures and code, stays out of it. Lists inside of lists become one list, and a heading has no bold words of its own.
//
// # Showing what others wrote
//
// A visitor can send anything to a server, also without the page. So the server has to
// pass what it gets through [Clean] before it stores or shows it:
//
//	note := rich.Clean(r.PostFormValue("note"))
//	page.Execute(w, template.HTML(note))
//
// Whatever goes in, only the tags above come out, and everything else shows as a text.
// Links lead to websites, mail addresses, phone numbers and places of your own website,
// and never run code. On a page, [Set] does the same by itself.
package rich

import (
	"strings"

	"github.com/gav4you/go-web/platform/web"
)

//goweb:adapter rich.js

// What Format can do with the words that are selected. The first four go away again when
// the words have them already, and so do headings and lists.
const (
	Bold      = "strong" // does nothing in a heading, which is bold anyway
	Italic    = "em"
	Underline = "u"
	Strike    = "s"
	Heading   = "h2"
	Smaller   = "h3" // a smaller heading
	Bullets   = "ul"
	Numbers   = "ol"
	Plainly   = "plain" // without any of these
	Undo      = "undo"
	Redo      = "redo"
)

// Edit lets people write into an element. The action gets an event with the whole text in
// Value each time that it changes. It is "" if there is nothing in it.
//
// The action also hears when the cursor comes to words with another look. Body has the
// names of all that the words there have, as in the constants and "a" for a link, with a
// space between two, so the page can show which buttons are on. OK is false if only
// that is new, and not the text. See [Has].
//
// Ctrl+B, Ctrl+I, Ctrl+U and Ctrl+Z work by themselves. What people paste or drop keeps
// only what such a text can have.
//
// Give the element a name for people who can't see it, with aria-label or
// aria-labelledby.
func Edit(b *web.Browser, action, id string) {
	b.Do(web.Effect{Op: "rich.edit", ID: action, Name: id})
}

// Set shows a text in an element, with its look. It can be an editor or not. If it shows
// this text already, the cursor stays where it is, and otherwise it goes away.
func Set(b *web.Browser, id, text string) {
	b.Do(web.Effect{Op: "rich.set", ID: id, Text: text})
}

// Format changes the look of the words that are selected in an editor, or of those that
// come next at the cursor. how is one of the constants, such as [Bold].
func Format(b *web.Browser, id, how string) {
	b.Do(web.Effect{Op: "rich.format", ID: id, Name: how})
}

// Link makes a link of the words that are selected in an editor, or changes the one in
// which the cursor is. Without selected words, the address itself becomes the text. With
// "" as the address, the link goes away and its words stay.
//
// People leave out the beginning of an address. So "example.org" becomes
// "https://example.org", and "ann@example.org" a link for a mail. Link returns false, and
// changes nothing, if this can't be an address.
func Link(b *web.Browser, id, address string) bool {
	address = strings.TrimSpace(address)
	if address != "" && !leads(address) {
		name, rest, _ := strings.Cut(address, "/")
		switch {
		case strings.ContainsAny(address, " :\\\"<>") || !strings.Contains(name, "."):
			return false
		case strings.Contains(name, "@"):
			if rest != "" {
				return false
			}
			address = "mailto:" + address
		default:
			address = "https://" + address
		}
	}
	b.Do(web.Effect{Op: "rich.link", ID: id, Text: address})
	return true
}

// Has reports whether the words at the cursor have a look, such as [Bold]. e is the event
// of an editor.
func Has(e web.Event, how string) bool {
	for look := range strings.SplitSeq(e.Body, " ") {
		if look == how {
			return true
		}
	}
	return false
}
