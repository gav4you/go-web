package canvas_test

import (
	"fmt"
	"slices"

	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/canvas"
)

type State struct{ Sales []float64 }

var Page = web.Page[State]{
	Open: func(s *State, b *web.Browser, start web.Start) { s.Sales = []float64{40, 80} },
	Actions: []web.Action[State]{
		{Name: "sized", On: "resize", ID: "sales", Do: Sized}, // once at the start, too
	},
}

func Sized(s *State, b *web.Browser, e web.Event) {
	canvas.Draw(b, "sales", bars(s.Sales, float64(e.Width), float64(e.Height)))
}

// bars draws a bar for each value. The largest one is as high as the canvas.
func bars(values []float64, width, height float64) canvas.Drawing {
	var d canvas.Drawing
	d.FillStyle("var(--accent)")
	room := width / float64(len(values))
	for i, v := range values {
		h := height * v / slices.Max(values)
		d.FillRect(float64(i)*room, height-h, room-4, h)
	}
	return d
}

// A test can say what a chart looks like, without a browser.
func ExampleDrawing_String() {
	fmt.Print(bars([]float64{40, 80}, 200, 100))
	// Output:
	// fillStyle("var(--accent)")
	// fillRect(0, 50, 96, 50)
	// fillRect(100, 0, 96, 100)
}
