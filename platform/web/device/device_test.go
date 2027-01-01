package device_test

import (
	"fmt"
	"testing"

	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/device"
	"github.com/gav4you/go-web/platform/web/webtest"
)

type State struct{}

// A button finds shops near the visitor. Whoever says no can write the name of a town.
var Page = web.Page[State]{
	Open: func(s *State, b *web.Browser, start web.Start) {},
	Actions: []web.Action[State]{
		{Name: "near", On: "click", ID: "near", Do: func(s *State, b *web.Browser, e web.Event) { device.Locate(b, "here", 10000) }},
		{Name: "here", Do: func(s *State, b *web.Browser, e web.Event) {
			north, east, _, ok := device.Place(e)
			if !ok {
				b.Show("town", true)
				return
			}
			b.Fetch("shops", fmt.Sprintf("/shops?north=%.4f&east=%.4f", north, east), 5000)
		}},
		{Name: "shops", Do: func(s *State, b *web.Browser, e web.Event) { b.SetText("list", e.Body) }},
	},
}

func ExampleLocate() {
	s := webtest.Open(Page, web.Start{})
	for _, e := range []web.Event{{OK: true, Value: "32.0853 34.78181 12"}, {Body: device.Refused}} {
		for _, x := range s.Fire("here", e) {
			fmt.Println(x.Op, x.ID, x.Name)
		}
	}
	// Output:
	// fetch shops /shops?north=32.0853&east=34.7818
	// show town
}

func TestPlace(t *testing.T) {
	for _, x := range []web.Event{{Value: "1 2 3"}, {OK: true}, {OK: true, Value: "1 2"}, {OK: true, Value: "a b c"}, {OK: true, Value: "1 2 3 4"}} {
		if _, _, _, ok := device.Place(x); ok {
			t.Errorf("%v is no place", x)
		}
	}
	if north, east, meters, ok := device.Place(web.Event{OK: true, Value: "-0.5 179.25 30000"}); !ok || north != -0.5 || east != 179.25 || meters != 30000 {
		t.Error(north, east, meters, ok)
	}
}
