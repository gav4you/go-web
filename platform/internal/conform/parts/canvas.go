package parts

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/canvas"
)

// The pages in this file draw into canvases. The check in the browser draws the same with
// the browser's own functions.

// Drawn uses every method of a canvas.Drawing.
var Drawn = page{Open: drawn}

func drawn(s *State, b *web.Browser, start web.Start) {
	for _, x := range []struct {
		id   string
		draw func(*canvas.Drawing)
	}{{"shapes", shapes}, {"styles", styles}, {"words", words}, {"places", turned}, {"pictures", pictures}} {
		var d canvas.Drawing
		x.draw(&d)
		canvas.Draw(b, x.id, d)
	}
	var d canvas.Drawing
	d.FillRect(0, 0, 8, 20)
	d.FillStyle("#f30")
	one, two := d, d
	one.FillRect(20, 0, 8, 20)
	d.FillRect(0, 12, 8, 8)
	two.FillRect(40, 0, 8, 20)
	canvas.Draw(b, "first", one)
	canvas.Draw(b, "second", two)
	canvas.Draw(b, "third", d)
	b.SetText("out", "drawn")
}

func shapes(d *canvas.Drawing) {
	d.FillRect(5, 5, 60, 40)
	d.ClearRect(15, 15, 30, 10)
	d.StrokeRect(75.5, 5.5, 40, 30)

	d.BeginPath()
	d.MoveTo(130, 5)
	d.LineTo(170, 45)
	d.LineTo(130, 45)
	d.ClosePath()
	d.Stroke()

	d.BeginPath()
	d.MoveTo(180, 5)
	d.QuadraticCurveTo(230, 5, 230, 45)
	d.BezierCurveTo(210, 25, 200, 65, 180, 45)
	d.Fill()

	d.BeginPath()
	d.Rect(5, 60, 40, 30)
	d.RoundRect(55, 60, 60, 30, 10)
	d.RoundRect(125, 90, 40, -30, 100)
	d.Stroke()

	d.BeginPath()
	d.Arc(200, 80, 20, 0, 1.5*math.Pi)
	d.LineTo(200, 80)
	d.Fill()
	d.BeginPath()
	d.ArcCounterclockwise(250, 80, 20, 0, 1.5*math.Pi)
	d.LineTo(250, 80)
	d.Fill()

	d.BeginPath()
	d.MoveTo(5, 110)
	d.ArcTo(65, 110, 65, 150, 20)
	d.LineTo(65, 150)
	d.Stroke()
	d.BeginPath()
	d.Ellipse(110, 130, 40, 15, math.Pi/8, 0, 1.5*math.Pi)
	d.Stroke()
	d.BeginPath()
	d.EllipseCounterclockwise(200, 130, 40, 15, -math.Pi/8, 0, 1.5*math.Pi)
	d.Stroke()

	d.BeginPath()
	d.Arc(30, 180, 18, 0, 2*math.Pi)
	d.Arc(50, 180, 18, 0, 2*math.Pi)
	d.FillEvenOdd()

	d.Save()
	d.BeginPath()
	d.Arc(110, 180, 18, 0, 2*math.Pi)
	d.Clip()
	d.FillRect(90, 160, 20, 40)
	d.Restore()
	d.Save()
	d.BeginPath()
	d.Rect(140, 160, 60, 40)
	d.Rect(150, 170, 40, 20)
	d.ClipEvenOdd()
	d.FillRect(130, 165, 60, 40)
	d.Restore()

	// What a browser refuses is left out, and the rest goes on.
	d.BeginPath()
	d.Arc(240, 180, -5, 0, 1)
	d.LineTo(math.NaN(), 5)
	d.MoveTo(220, 165)
	d.LineTo(280, 195)
	d.Stroke()
}

func styles(d *canvas.Drawing) {
	for i, color := range []string{"#09f", "rgb(102 204 0 / 50%)", "currentcolor", "var(--accent)", "no color"} {
		d.FillStyle(color)
		d.FillRect(5+float64(i)*25, 5, 20, 30)
	}
	d.StrokeStyle("var(--accent)")
	d.LineWidth(5)
	d.StrokeRect(135, 8, 30, 24)

	d.GlobalAlpha(0.5)
	d.FillRect(175, 5, 30, 20)
	d.GlobalAlpha(1)
	d.GlobalCompositeOperation("destination-out")
	d.FillRect(184, 12, 12, 28)
	d.GlobalCompositeOperation("source-over")

	d.StrokeStyle("black")
	d.LineWidth(9)
	for i, cap := range []string{"butt", "round", "square"} {
		d.LineCap(cap)
		d.BeginPath()
		d.MoveTo(15+float64(i)*20, 55)
		d.LineTo(15+float64(i)*20, 85)
		d.Stroke()
	}
	d.LineCap("butt")
	for i, join := range []string{"miter", "round", "bevel", "miter"} {
		if i == 3 {
			d.MiterLimit(1)
		}
		d.LineJoin(join)
		d.BeginPath()
		d.MoveTo(80+float64(i)*50, 80)
		d.LineTo(95+float64(i)*50, 60)
		d.LineTo(110+float64(i)*50, 80)
		d.Stroke()
	}

	d.LineWidth(3)
	d.SetLineDash(12, 4)
	d.LineDashOffset(6)
	d.StrokeRect(10, 105, 80, 30)
	d.SetLineDash()
	d.StrokeRect(20, 115, 60, 10)

	d.Save()
	d.ShadowColor("rgb(0 0 0 / 0.6)")
	d.ShadowBlur(4)
	d.ShadowOffsetX(6)
	d.ShadowOffsetY(3)
	d.FillStyle("#fd0")
	d.FillRect(110, 105, 40, 25)
	d.Restore()

	g := canvas.LinearGradient(170, 0, 230, 0)
	g.AddColorStop(0, "#09f")
	g.AddColorStop(0.5, "var( --missing , var(--accent))")
	g.AddColorStop(1, "transparent")
	d.FillGradient(g)
	d.FillRect(170, 105, 60, 30)
	r := canvas.RadialGradient(265, 120, 5, 265, 120, 25)
	r.AddColorStop(0, "red")
	r.AddColorStop(1, "blue")
	d.StrokeGradient(r)
	d.LineWidth(10)
	d.StrokeRect(250, 105, 30, 30)

	// No browser makes a gradient with a negative radius, so the one before stays as it was.
	same := canvas.LinearGradient(0, 0, 0, 20)
	same.AddColorStop(0, "#0a7")
	same.AddColorStop(1, "#0a7")
	none := canvas.RadialGradient(0, 0, -1, 0, 0, 1)
	none.AddColorStop(0.5, "red")
	d.FillGradient(same)
	d.FillGradient(none)
	d.FillRect(220, 5, 20, 20)
	d.FillRect(250, 5, 20, 20)
}

func words(d *canvas.Drawing) {
	d.FillText("small", 5, 15)
	d.Font("24px serif")
	d.FillText("Straße 日本", 5, 45)
	d.StrokeText("Outline", 150, 45)
	d.Font("bold 1.5rem sans-serif")
	d.FillText("rem", 5, 80)
	d.Font("var(--face)")
	d.FillText("var", 80, 80)
	d.Font("20 px serif")
	d.FillText("before", 150, 80)
	d.Font("12px sans-serif")
	for i, align := range []string{"start", "end", "left", "right", "center"} {
		d.TextAlign(align)
		d.FillText(align, 150, 100+float64(i)*14)
	}
	d.TextAlign("left")
	for i, line := range []string{"top", "hanging", "middle", "alphabetic", "ideographic", "bottom"} {
		d.TextBaseline(line)
		d.FillText(line, 5+float64(i)*48, 180)
	}
	d.FillTextWithin("much too long for this", 5, 120, 60)
	d.TextBaseline("alphabetic")
	d.Font("20px Block")
	d.FillText("xx", 240, 80)
}

func turned(d *canvas.Drawing) {
	d.Restore() // there is nothing to go back to
	d.FillStyle("#09f")
	d.Save()
	d.FillStyle("#f30")
	d.Translate(40, 30)
	d.Rotate(math.Pi / 6)
	d.Scale(2, 0.5)
	d.FillRect(-10, -10, 20, 20)
	d.Transform(1, 0.2, -0.2, 1, 40, 0)
	d.FillRect(0, 0, 20, 20)
	d.SetTransform(1, 0, 0.5, 1, 150, 10)
	d.FillRect(0, 0, 30, 30)
	d.SetTransform(1, 0, 0, 1, 0, 0)
	d.FillRect(220, 10, 30, 30)
	d.Restore()
	d.FillRect(260, 10, 30, 30)
	d.Save() // this one stays open
	d.Scale(3, 3)
}

func pictures(d *canvas.Drawing) {
	d.DrawImage("photo", 5, 5, 0, 0)
	d.DrawImage("photo", 35, 5, 48, 0)
	d.DrawImage("photo", 95, 5, 0, 32)
	d.DrawImage("photo", 155, 5, 20, 40)
	d.DrawImagePart("photo", 6, 4, 12, 8, 185, 5, 60, 40)
	d.ImageSmoothingEnabled(false)
	d.DrawImage("photo", 5, 60, 72, 0)
	d.ImageSmoothingEnabled(true)
	d.DrawImage("shapes", 90, 60, 90, 0)
	d.DrawImagePart("shapes", 175, 55, 100, 50, 190, 60, 100, 50)
	d.FillPattern("photo")
	d.FillRect(5, 125, 80, 40)
	d.ImageSmoothingEnabled(false)
	d.Pixels(100, 128, 48, 36, 4, []uint32{0xff0000, 0x00ff00, 0x0000ff, 0, 0xffffff, 0x808080, 0x123456, 0xfedcba, 0xff8000, 0x0080ff, 0x8000ff, 0x00ff80, 0x111111})
}

// Fitted draws into canvases that get their sizes in many ways, which are in
// internal/replay.
var Fitted = page{Open: fitted}

func fitted(s *State, b *web.Browser, start web.Start) {
	var d canvas.Drawing
	d.FillStyle("#09f")
	d.FillRect(0, 0, 5000, 5000)
	for i := range 34 {
		canvas.Draw(b, "fit"+strconv.Itoa(i), d)
	}
}

// Board draws in all the room that it has, and what somebody draws by hand on top.
var Board = page{Open: quiet, Actions: []action{
	{Name: "room", On: "resize", ID: "board", Do: room},
	{Name: "down", On: "pointerdown", ID: "board", Do: pen},
	{Name: "move", On: "pointermove", ID: "board", Do: pen},
	{Name: "press", On: "click", ID: "button", Do: larger},
	{Name: "gone", On: "click", ID: "press", Do: anotherBoard},
	{Name: "late", On: "click", ID: "third", Do: lateParts},
}}

func room(s *State, b *web.Browser, e web.Event) {
	w, h := float64(e.Width), float64(e.Height)
	var d canvas.Drawing
	d.FillStyle("#09f")
	d.FillRect(0, 0, w, h-30)
	d.FillStyle("#f30")
	d.FillRect(0, 0, 10, 10)
	d.FillRect(w-10, h-10, 10, 10)
	canvas.Draw(b, "board", d)
	b.SetText("out", strconv.Itoa(e.Width)+"x"+strconv.Itoa(e.Height))
}

// penX and penY say where the pen was last.
var penX, penY float64

func pen(s *State, b *web.Browser, e web.Event) {
	x, y := float64(e.X), float64(e.Y)
	if e.Name == "move" && e.Buttons == 1 {
		var d canvas.Drawing
		d.LineWidth(4)
		d.LineCap("round")
		if y < penY {
			d.StrokeStyle("#f30")
		}
		if x == penX {
			d.GlobalAlpha(0.6)
		}
		d.Translate(penX, penY)
		d.MoveTo(0, 0)
		d.LineTo(x-penX, y-penY)
		d.Stroke()
		d.Save()
		canvas.Add(b, "board", d)
	}
	penX, penY = x, y
}

// larger does what scripts by hand do: it gives the canvas another size, and draws anew.
// On a screen with twice as many pixels, the canvas already has this many.
func larger(s *State, b *web.Browser, e web.Event) {
	b.SetAttr("plain", "height", "160")
	var d canvas.Drawing
	d.FillRect(0, 0, 50, 160)
	canvas.Draw(b, "plain", d)
}

func anotherBoard(s *State, b *web.Browser, e web.Event) {
	b.Remove("plain")
	b.Add("list", "canvas", "plain")
	var d canvas.Drawing
	d.FillRect(0, 0, 300, 150)
	canvas.Draw(b, "plain", d)
}

// lateParts draws with a picture and a font that the browser doesn't have yet.
func lateParts(s *State, b *web.Browser, e web.Event) {
	b.SetAttr("late", "src", "late.png")
	var d canvas.Drawing
	d.DrawImage("late", 0, 0, 24, 16)
	d.Font("20px Block")
	d.FillText("xx", 40, 20)
	canvas.Draw(b, "plain", d)
}

// Filed makes files of a canvas, and asks how wide a text is.
var Filed = page{Open: filed, Actions: []action{
	{Name: "wide", Do: wide},
	{Name: "made", Do: made},
	{Name: "sent", Do: event},
	{Name: "press", On: "click", ID: "button", Do: foreign},
}}

func filed(s *State, b *web.Browser, start web.Start) {
	var d canvas.Drawing
	d.FillStyle("#09f")
	d.FillRect(10, 10, 100, 100)
	canvas.Draw(b, "plain", d)
	canvas.MeasureText(b, "wide", "plain", "20px Block", "four")
}

func wide(s *State, b *web.Browser, e web.Event) {
	say(s, b, e.Name, strconv.Itoa(e.Width))
	canvas.File(b, "made", "plain", "chart.png", 0)
	canvas.File(b, "made", "plain", "large.jpg", 1500)
	canvas.File(b, "made", "plain", "small.webp", 30)
}

// ready has the files that the browser has made.
var ready []web.File

func made(s *State, b *web.Browser, e web.Event) {
	if !e.OK {
		say(s, b, e.Name, "no")
		return
	}
	ready = append(ready, e.Files...)
	if len(ready) == 4 {
		b.SetAttr("link", "href", ready[3].Address)
		b.SetAttr("link", "download", ready[3].Name)
	}
	if len(ready) == 3 {
		slices.SortFunc(ready, func(a, b web.File) int { return strings.Compare(a.Name, b.Name) })
		for i, id := range []string{"link", "there"} {
			b.SetAttr(id, "href", ready[i].Address)
			b.SetAttr(id, "download", ready[i].Name)
		}
		b.SetAttr("out", "title", ready[2].Name+" "+ready[2].Type)
		b.Send(web.Request{Action: "sent", Address: "reply.json", Form: web.Form{"kind": {"chart"}}, Files: ready[1:2]})
	}
}

// foreign makes one more file of a canvas that has just got another size. Then it draws a
// picture of another website, of which a browser makes no file.
func foreign(s *State, b *web.Browser, e web.Event) {
	b.SetAttr("plain", "height", "100")
	canvas.File(b, "made", "plain", "higher.png", 0)
	var d canvas.Drawing
	d.DrawImage("photo", 0, 0, 0, 0)
	canvas.Draw(b, "plain", d)
	canvas.File(b, "made", "plain", "foreign.png", 0)
}

// Moving counts pictures, three with a time and then none.
var Moving = page{Open: moving, Actions: []action{{Name: "tick", Do: frame}}}

func moving(s *State, b *web.Browser, start web.Start) { b.NextFrame("tick") }

// before is the time of the picture before.
var before int

func frame(s *State, b *web.Browser, e web.Event) {
	later := "at the start"
	if before > 0 && e.Time > before {
		later = "later"
	}
	before = e.Time
	say(s, b, e.Name, later)
	b.NextFrame("tick")
	if len(s.Log) == 3 {
		b.Cancel("tick")
	}
}

// Strange asks for what can't be, with which a page stops.
var Strange = page{Open: undrawn, Actions: []action{
	{Name: "press", On: "click", ID: "button", Do: intoText},
	{Name: "gone", On: "click", ID: "press", Do: ofNobody},
}}

func intoText(s *State, b *web.Browser, e web.Event) { canvas.Draw(b, "out", canvas.Drawing{}) }

func ofNobody(s *State, b *web.Browser, e web.Event) {
	var d canvas.Drawing
	d.DrawImage("nobody", 0, 0, 0, 0)
	canvas.Draw(b, "plain", d)
}

// Misdrawn has the mistakes that a browser doesn't tell anybody, one with each press.
var Misdrawn = page{Open: undrawn, Actions: []action{
	{Name: "press", On: "click", ID: "button", Do: misdrawn},
	{Name: "wide", Do: event},
}}

func undrawn(s *State, b *web.Browser, start web.Start) {}

func misdrawn(s *State, b *web.Browser, e web.Event) {
	var d canvas.Drawing
	line := func(x, y float64) {
		d.MoveTo(0, 0)
		d.LineTo(x, y)
	}
	align := "middle"
	s.Count++
	switch s.Count {
	case 1:
		well(&d)
		canvas.Draw(b, "plain", canvas.Drawing{})
	case 2:
		d.FillStyle("blu")
	case 3:
		d.StrokeStyle("var(--nothing)")
	case 4:
		d.Font("20 px Arial")
	case 5:
		d.FillRect(5, 5, math.Inf(1), 10)
	case 6:
		d.Arc(50, 50, -5, 0, 1)
		d.Stroke()
	case 7:
		d.LineWidth(0)
	case 8:
		g := canvas.LinearGradient(0, 0, 100, 0)
		g.AddColorStop(0, "grren")
		d.FillGradient(g)
	case 9:
		d.TextAlign(align)
	case 10:
		d.SetLineDash(5, -5)
	case 11:
		d.DrawImage("late", 0, 0, 0, 0)
	case 12:
		line(50, 50)
	case 13:
		d.StrokeStyle("red")
		line(50, 50)
		d.Stroke()
		d.StrokeStyle("blue")
		line(100, 50)
		d.Stroke()
	case 14:
		d.Arc(50, 50, 20, 0, 90)
		d.Fill()
		d.Rotate(45)
	case 15:
		d.FillRect(0, 0, 10, 10)
		canvas.Draw(b, "plain", d)
		d.FillRect(20, 0, 10, 10)
	case 16:
		canvas.MeasureText(b, "wide", "plain", "bold", "text")
		return
	case 17:
		b.SetAttr("late", "loading", "lazy")
		b.SetAttr("late", "src", "late.png")
		d.DrawImage("late", 0, 0, 0, 0)
	}
	canvas.Draw(b, "plain", d)
}

// well has none of the mistakes, but steps that look like one.
func well(d *canvas.Drawing) {
	d.FillStyle("var(--accent)")
	d.StrokeStyle("var(--missing, rgb(1, 2, 3))")
	d.ShadowColor("currentcolor")
	d.Font("var(--face)")
	d.LineWidth(1)
	d.GlobalAlpha(0.5)
	d.SetLineDash()
	d.BeginPath()
	d.Rect(5, 5, 50, 50)
	d.Fill()
	d.Stroke()
	d.StrokeStyle("red")
	d.BeginPath()
	for i := range 5 { // a line that gets longer, always in the same color
		d.LineTo(float64(i)*10, 80)
		d.Stroke()
	}
	d.BeginPath()
	d.Arc(50, 50, 20, -math.Pi/2, 3*math.Pi/2)
	d.Clip()
	d.Rotate(math.Pi / 4)
	d.DrawImage("photo", 0, 0, 0, 0)
	d.FillText("NaN", 0, 0)
	d.Restore()
}
