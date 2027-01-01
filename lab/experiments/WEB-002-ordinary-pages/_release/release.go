// Package release is a page of a website that gets a new release while somebody has the page open.
package release

import (
	"PLATFORM/web"
	"example.test/build/release/send"
)

func open(s *send.State, b *web.Browser, start web.Start) { b.SetText("out", "RELEASE") }

func loading(s *send.State, b *web.Browser, load web.Load) {
	if load.Failed {
		b.SetText("out", "This doesn't work now.")
	}
}

// Page sends a form. The code for that comes when it is needed.
var Page = web.Page[send.State]{Open: open, Loading: loading, Actions: []web.Action[send.State]{
	{Name: "send", On: "submit", Form: "form", Do: send.Form},
}}
