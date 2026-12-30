// Package later is a page with code of three other packages, each downloaded when
// it is first used. Two of them have the same name, and every JavaScript object
// has something that is called like the third.
package later

import (
	"github.com/gav4you/go-web/platform/internal/conform/later/constructor"
	"github.com/gav4you/go-web/platform/internal/conform/later/note"
	one "github.com/gav4you/go-web/platform/internal/conform/later/one/twin"
	two "github.com/gav4you/go-web/platform/internal/conform/later/two/twin"
	"github.com/gav4you/go-web/platform/web"
)

// Page notes what is downloaded, and which package does what.
var Page = web.Page[note.State]{Open: open, Loading: loading, Actions: []web.Action[note.State]{
	{Name: "one", On: "click", ID: "button", Do: one.Say},
	{Name: "two", On: "click", ID: "press", Do: two.Say},
	{Name: "three", On: "click", ID: "none", Do: constructor.Say},
	{Name: "four", On: "click", ID: "there", Prevent: true, Do: constructor.Say},
}}

func open(s *note.State, b *web.Browser, start web.Start) {}

func loading(s *note.State, b *web.Browser, load web.Load) {
	if !load.Slow {
		s.Add(b, "loading "+load.Feature)
	}
}
