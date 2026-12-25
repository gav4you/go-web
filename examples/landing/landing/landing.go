// Package landing is the code of the page. It turns into JavaScript with
//
//	go generate
//
// This package opens the page and switches between the three examples. The code
// for the form is in a package of its own, so a browser only gets it when someone
// starts to fill the form in.
package landing

import (
	"example.org/landing/landing/form"
	"github.com/gav4you/go-web/platform/web"
)

// Page connects the elements of the page to functions.
var Page = web.Page[form.State]{
	Open:    Open,
	Loading: Loading,
	Actions: []web.Action[form.State]{
		{Name: "example", On: "submit", Form: "examples", Native: true, Do: Example},
		{Name: "typed", On: "input", Form: "order", Do: form.Typed},
		{Name: "send", On: "submit", Form: "order", Native: true, Do: form.Send},
		{Name: "answer", Do: form.Answer},
		{Name: "slow", Do: form.Slow},
	},
}

// Open runs when the page opens. From now on the page shows its own messages in
// place of the browser's.
func Open(s *form.State, b *web.Browser, start web.Start) {
	b.SetAttr("order", "novalidate", "")
}

// Example shows one of the examples. Without this code, the same buttons get the
// page with that example from the server.
func Example(s *form.State, b *web.Browser, e web.Event) {
	picked := e.Form().Get("example")
	for _, name := range []string{"recipes", "guide", "story"} {
		b.Show("example-"+name, name == picked)
		if name == picked {
			b.SetAttr("show-"+name, "aria-current", "true")
		} else {
			b.RemoveAttr("show-"+name, "aria-current")
		}
	}
}

// Loading runs when the code for the form is on its way. If the server has no
// code for this page any more, the form still works, because the browser sends it
// itself.
func Loading(s *form.State, b *web.Browser, load web.Load) {
	switch {
	case load.Gone:
		b.SetText("status", "There is a newer version of this page, but you can still send your answers.")
	case load.Failed:
		b.SetText("status", "Something did not load: "+load.Reason+". Your answers are still here, and nothing was sent. Please press Send to try again.")
	case load.Slow:
		b.SetText("status", "This page takes longer than usual to load. Your answers are still here.")
	}
}
