// Package echo is a small adapter of its own, as other projects can write one.
// The opening code uses it, and so does code that is downloaded later.
package echo

import (
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

//goweb:adapter echo.js

// Say sends text to the browser, which sends it back twice to an action, in
// the Value of the event.
func Say(b *web.Browser, action, text string) {
	b.Do(web.Effect{Op: "echo.say", ID: action, Text: text})
}

// Shout does the same in capitals. Only code that is downloaded later uses it.
func Shout(b *web.Browser, action, text string) {
	b.Do(web.Effect{Op: "echo.say", ID: action, Text: strings.ToUpper(text)})
}
