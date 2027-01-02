// Package canvas draws pictures into an element <canvas>, such as charts.
//
// Page code writes down what to draw, and Draw shows it:
//
//	var d canvas.Drawing
//	d.FillStyle("#c00")
//	d.FillRect(10, 10, 50, 80)
//	canvas.Draw(b, "chart", d)
//
// A [Drawing] has the methods and properties of the browser's own
// CanvasRenderingContext2D, under the same names with a capital letter, so every guide to
// that is one for this package, too. A property is a method here: ctx.lineWidth = 2 is
// d.LineWidth(2). A page only has the code for those that it uses.
//
// All numbers are pixels as in CSS, on each screen, and the lines are as sharp as the
// screen can show them. When somebody makes the page larger, the picture is drawn once
// more by itself. A canvas takes its size from the page's styles. An action with On
// "resize" and the ID of the canvas hears of it, also of the one that it has at the
// start, so it can draw a chart that fits.
//
// What stands between <canvas> and </canvas> is for people who can't see the picture, such
// as a table with the same numbers.
package canvas

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gav4you/go-web/platform/web"
)

//goweb:adapter canvas.js

// Draw shows a drawing in the canvas with this id, in place of what it showed before.
//
// A picture in it shows as soon as the browser has it, and a text in the font that it
// names as soon as that has come.
func Draw(b *web.Browser, id string, d Drawing) {
	b.Do(web.Effect{Op: "canvas.draw", ID: id, Name: strings.Join(d.names, " "), Text: strings.Join(d.texts, "\x00"), Num: d.saved, List: d.steps})
}

// Add draws on top of what the canvas shows, for example one more line that somebody
// draws by hand. The styles of the drawings before don't count for this one.
func Add(b *web.Browser, id string, d Drawing) {
	b.Do(web.Effect{Op: "canvas.add", ID: id, Name: strings.Join(d.names, " "), Text: strings.Join(d.texts, "\x00"), Num: d.saved, List: d.steps})
}

// File makes a file of what the canvas shows. The action gets an event with it in Files, for
// a [web.Request] or for the address of a link with the attribute download. If OK is false,
// Body says why there is none, for example because the drawing has a picture of another
// website.
//
// The name ends in ".png", ".jpg" or ".webp", which says what it becomes. In a JPEG, places
// without a drawing are white. A browser that can't write WebP makes a PNG, and the name in
// Files says so. width is that of the picture in the file, in pixels: the drawing is made
// anew for it, so a small canvas can become a large picture. With 0, it has the pixels that
// the canvas has on this screen.
func File(b *web.Browser, action, id, name string, width int) {
	b.Do(web.Effect{Op: "canvas.file", ID: action, Name: id, Text: name, Num: width})
}

// MeasureText asks how wide a text in this font would be in the canvas, for example to
// draw a box around it. The action gets an event with it in Width, as soon as the font has
// come.
func MeasureText(b *web.Browser, action, id, font, text string) {
	b.Do(web.Effect{Op: "canvas.measure", ID: action, Name: id, Text: font + "\x00" + text})
}

// A Drawing is a list of steps. The zero value is an empty one, and Draw clears the
// canvas with it. Whoever copies one can go on with both.
//
// A step with a number that is none or infinite does nothing, and one that a browser
// refuses, such as a circle with a negative radius, is left out. The same goes for a color
// or another word that a browser doesn't know: then the one before stays. On your own
// computer, the browser's console says so.
type Drawing struct {
	names []string  // of the methods and properties that the drawing uses
	texts []string  // colors and other words, in the order of the steps
	steps []float64 // for each step, which name, how many numbers, and the numbers. ^n numbers if a text comes first
	saved int       // how many Save are open
	self  *Drawing  // whose lists these are
}

func (d *Drawing) step(name string, count int, numbers []float64) {
	if d.self != d {
		// This is a copy, and must not write over what the other one adds.
		d.names, d.texts, d.steps = slices.Clone(d.names), slices.Clone(d.texts), slices.Clone(d.steps)
		d.self = d
	}
	at := len(d.names)
	for i, n := range d.names {
		if n == name {
			at = i
		}
	}
	if at == len(d.names) {
		d.names = append(d.names, name)
	}
	d.steps = append(append(d.steps, float64(at), float64(count)), numbers...)
}

func (d *Drawing) do(name string, numbers ...float64) { d.step(name, len(numbers), numbers) }

func (d *Drawing) say(name, text string, numbers ...float64) {
	d.step(name, ^len(numbers), numbers)
	d.texts = append(d.texts, strings.ReplaceAll(text, "\x00", ""))
}

// String returns the steps as a script would write them, one in each line. That is handy
// in a test.
func (d Drawing) String() string {
	var b strings.Builder
	texts := d.texts
	for i := 0; i < len(d.steps); {
		name, count := d.names[int(d.steps[i])], int(d.steps[i+1])
		var args []string
		if count < 0 {
			count = ^count
			args, texts = append(args, fmt.Sprintf("%q", texts[0])), texts[1:]
		}
		for _, x := range d.steps[i+2 : i+2+count] {
			args = append(args, fmt.Sprint(x))
		}
		i += 2 + count
		fmt.Fprintf(&b, "%s(%s)\n", name, strings.Join(args, ", "))
	}
	return b.String()
}
