// Package page opens the home page.
package page

import (
	"encoding/json"

	"github.com/gav4you/go-web/platform/internal/home"
	"github.com/gav4you/go-web/platform/internal/home/search"
	"github.com/gav4you/go-web/platform/web"
)

// Page connects the elements of the page to the functions that handle them.
var Page = web.Page[home.State]{
	Open:    Open,
	Loading: Loading,
	Actions: []web.Action[home.State]{
		{Name: "query", On: "input", ID: "query", Do: search.Type},
		{Name: "lang", On: "change", ID: "lang", Do: search.Choose},
		{Name: "catalog", Do: search.Arrived},
		{Name: "slow", Do: search.Slow},
	},
}

// Open makes the search field usable.
func Open(s *home.State, b *web.Browser, start web.Start) {
	if err := json.Unmarshal([]byte(start.Data), &s.Setup); err != nil {
		panic("the page's own data can't be read: " + err.Error())
	}
	b.Enable("query", true)
	b.Enable("lang", true)
}

// Loading runs while the search is on its way, and when it failed.
func Loading(s *home.State, b *web.Browser, load web.Load) {
	switch {
	case load.Gone:
		b.SetText("count", "There is a newer version of this page. Load it again to search.")
	case load.Failed:
		b.SetText("count", "The search did not load: "+load.Reason+". Type again to try once more.")
	case load.Slow:
		b.SetText("count", "Loading the search takes longer than usual")
	default:
		b.SetText("count", "Loading the search")
	}
}
