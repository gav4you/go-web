// Package socket keeps a WebSocket open, on which page and server talk in both directions.
//
// Most pages don't need one. [web.Browser.Listen] brings what the server has to say, a
// request takes the answer back, and both work with any server and through any firewall. A
// socket is for much that goes both ways in a short time, such as a game, a cursor that
// others see, or a service that speaks nothing else.
//
// Go's own packages have no WebSocket for the server.
package socket

import "github.com/gav4you/go-web/platform/web"

//goweb:adapter socket.js

// What Value says in an event without a text.
const (
	Opened = "opened" // texts can go out from now on
	Closed = "closed" // it's over or didn't work, and the next try comes by itself
)

// Open connects to an address of your website, such as "/game", or to one that begins with
// "wss://". The action gets each text that comes in Body, with Part true. Without Part, the
// event tells how things stand, in Value: [Opened], or [Closed] with OK false.
//
// When the connection breaks, the socket opens it again after a second, and later after up
// to half a minute. What was said in between is lost. So have the server begin each
// connection with what the page should show now. [web.Browser.Cancel] ends it. So does
// another Open for the same action.
func Open(b *web.Browser, action, address string) {
	b.Do(web.Effect{Op: "socket.open", ID: action, Name: address})
}

// Send says something to the server on the socket of this action. As long as that isn't
// open, nothing goes out, and the page hears Closed once more.
func Send(b *web.Browser, action, text string) {
	b.Do(web.Effect{Op: "socket.send", ID: action, Text: text})
}
