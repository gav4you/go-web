package socket_test

import (
	"fmt"

	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/socket"
	"github.com/gav4you/go-web/platform/web/webtest"
)

type State struct{}

// A page that says each move to the server, and shows the moves of others.
var Game = web.Page[State]{
	Open: func(s *State, b *web.Browser, start web.Start) { socket.Open(b, "game", "/game") },
	Actions: []web.Action[State]{
		{Name: "move", On: "click", ID: "board", Do: func(s *State, b *web.Browser, e web.Event) { socket.Send(b, "game", e.Value) }},
		{Name: "game", Do: func(s *State, b *web.Browser, e web.Event) {
			if e.Part {
				b.SetText("last", e.Body)
				return
			}
			b.Show("lost", e.Value == socket.Closed)
		}},
	},
}

func ExampleOpen() {
	s := webtest.Open(Game, web.Start{})
	show := func(all []web.Effect) {
		for _, x := range all {
			fmt.Println(x.Op, x.ID, x.Name, x.Text, x.On)
		}
	}
	show(s.Fire("game", web.Event{OK: true, Value: socket.Opened}))
	show(s.Fire("move", web.Event{Value: "e4"}))
	show(s.Fire("game", web.Event{OK: true, Part: true, Body: "e5"}))
	// Output:
	// show lost   false
	// socket.send game  e4 false
	// text last  e5 false
}
