package canvas

import "math"

// FillStyle sets the color for everything that is filled from here on, such as "#c00",
// "rgb(0 0 0 / 0.5)" or "tomato". "currentcolor" is the color of the canvas in the page's
// styles, and "var(--accent)" is the value of that variable there.
func (d *Drawing) FillStyle(color string) { d.say("fillStyle", color) }

// StrokeStyle sets the color of lines, as FillStyle does for what is filled.
func (d *Drawing) StrokeStyle(color string) { d.say("strokeStyle", color) }

// GlobalAlpha sets how much covers what was there before: 1 all of it, and 0 nothing.
func (d *Drawing) GlobalAlpha(alpha float64) { d.do("globalAlpha", alpha) }

// GlobalCompositeOperation sets how colors mix with those that are there, such as
// "multiply", "lighter" or "destination-out", which wipes out.
func (d *Drawing) GlobalCompositeOperation(operation string) {
	d.say("globalCompositeOperation", operation)
}

// LineWidth sets how thick lines are. They are 1 thick at first.
func (d *Drawing) LineWidth(width float64) { d.do("lineWidth", width) }

// LineCap sets how lines end: "butt", "round" or "square".
func (d *Drawing) LineCap(cap string) { d.say("lineCap", cap) }

// LineJoin sets the corners of lines: "miter", "round" or "bevel".
func (d *Drawing) LineJoin(join string) { d.say("lineJoin", join) }

// MiterLimit sets how long a pointed corner may get. It is 10 at first.
func (d *Drawing) MiterLimit(limit float64) { d.do("miterLimit", limit) }

// SetLineDash sets the lengths of dashes and gaps by turns. Without any, lines are whole.
func (d *Drawing) SetLineDash(lengths ...float64) { d.do("setLineDash", lengths...) }

// LineDashOffset sets where in the dashes a line begins.
func (d *Drawing) LineDashOffset(offset float64) { d.do("lineDashOffset", offset) }

// ShadowColor gives a shadow to everything from here on. It needs a ShadowBlur or an
// offset, too.
func (d *Drawing) ShadowColor(color string) { d.say("shadowColor", color) }

// ShadowBlur sets how soft the shadow is.
func (d *Drawing) ShadowBlur(blur float64) { d.do("shadowBlur", blur) }

// ShadowOffsetX sets how far to the right the shadow lies.
func (d *Drawing) ShadowOffsetX(x float64) { d.do("shadowOffsetX", x) }

// ShadowOffsetY sets how far down the shadow lies.
func (d *Drawing) ShadowOffsetY(y float64) { d.do("shadowOffsetY", y) }

// FillRect fills a rectangle.
func (d *Drawing) FillRect(x, y, width, height float64) { d.do("fillRect", x, y, width, height) }

// StrokeRect draws the outline of a rectangle.
func (d *Drawing) StrokeRect(x, y, width, height float64) { d.do("strokeRect", x, y, width, height) }

// ClearRect takes away what is drawn in a rectangle.
func (d *Drawing) ClearRect(x, y, width, height float64) { d.do("clearRect", x, y, width, height) }

// BeginPath begins a new path. Fill and Stroke draw all that has been added since.
func (d *Drawing) BeginPath() { d.do("beginPath") }

// ClosePath draws a line back to where this part of the path began.
func (d *Drawing) ClosePath() { d.do("closePath") }

// MoveTo begins another part of the path at a point.
func (d *Drawing) MoveTo(x, y float64) { d.do("moveTo", x, y) }

// LineTo adds a line to a point.
func (d *Drawing) LineTo(x, y float64) { d.do("lineTo", x, y) }

// QuadraticCurveTo adds a curve to the point x, y, that bends towards the point cx, cy.
func (d *Drawing) QuadraticCurveTo(cx, cy, x, y float64) { d.do("quadraticCurveTo", cx, cy, x, y) }

// BezierCurveTo adds a curve to the point x, y. It leaves towards the first point and
// comes from the second one.
func (d *Drawing) BezierCurveTo(cx1, cy1, cx2, cy2, x, y float64) {
	d.do("bezierCurveTo", cx1, cy1, cx2, cy2, x, y)
}

// Rect adds a rectangle to the path.
func (d *Drawing) Rect(x, y, width, height float64) { d.do("rect", x, y, width, height) }

// RoundRect adds a rectangle with round corners to the path.
func (d *Drawing) RoundRect(x, y, width, height, radius float64) {
	radius = min(radius, math.Abs(width)/2, math.Abs(height)/2)
	d.MoveTo(x+math.Copysign(radius, width), y)
	d.ArcTo(x+width, y, x+width, y+height, radius)
	d.ArcTo(x+width, y+height, x, y+height, radius)
	d.ArcTo(x, y+height, x, y, radius)
	d.ArcTo(x, y, x+width, y, radius)
	d.ClosePath()
}

// Arc adds a part of a circle around x, y to the path. It goes clockwise from one angle
// to the other. An angle of 0 points to the right, and one of math.Pi/2 down.
func (d *Drawing) Arc(x, y, radius, start, end float64) { d.do("arc", x, y, radius, start, end) }

// ArcCounterclockwise is Arc in the other direction, as a ring needs it for its hole.
func (d *Drawing) ArcCounterclockwise(x, y, radius, start, end float64) {
	d.do("arc", x, y, radius, start, end, 1)
}

// ArcTo adds a round corner: a line towards the point x1, y1, and a part of a circle that
// turns towards the point x2, y2.
func (d *Drawing) ArcTo(x1, y1, x2, y2, radius float64) { d.do("arcTo", x1, y1, x2, y2, radius) }

// Ellipse adds a part of an ellipse around x, y to the path, turned by an angle. The other
// angles are as in Arc.
func (d *Drawing) Ellipse(x, y, radiusX, radiusY, rotation, start, end float64) {
	d.do("ellipse", x, y, radiusX, radiusY, rotation, start, end)
}

// EllipseCounterclockwise is Ellipse in the other direction.
func (d *Drawing) EllipseCounterclockwise(x, y, radiusX, radiusY, rotation, start, end float64) {
	d.do("ellipse", x, y, radiusX, radiusY, rotation, start, end, 1)
}

// Fill fills the path.
func (d *Drawing) Fill() { d.do("fill") }

// FillEvenOdd fills the path, but not where its parts lie over each other twice.
func (d *Drawing) FillEvenOdd() { d.say("fill", "evenodd") }

// Stroke draws the lines of the path.
func (d *Drawing) Stroke() { d.do("stroke") }

// Clip lets what follows only show inside of the path. Save before it and Restore after
// it end that.
func (d *Drawing) Clip() { d.do("clip") }

// ClipEvenOdd is Clip for the places that FillEvenOdd fills.
func (d *Drawing) ClipEvenOdd() { d.say("clip", "evenodd") }

// Font sets the font of texts as in CSS: "14px sans-serif" or "bold 1rem Inter, serif". It
// is "10px sans-serif" at first.
func (d *Drawing) Font(font string) { d.say("font", font) }

// TextAlign sets what of a text is at x: "start", "end", "left", "right" or "center".
func (d *Drawing) TextAlign(align string) { d.say("textAlign", align) }

// TextBaseline sets what of a text is at y: "alphabetic", which is the line on which
// letters stand, "top", "middle" or "bottom".
func (d *Drawing) TextBaseline(baseline string) { d.say("textBaseline", baseline) }

// FillText writes a text on one line.
func (d *Drawing) FillText(text string, x, y float64) { d.say("fillText", text, x, y) }

// FillTextWithin is FillText for a text that must not get wider than some pixels. Browsers
// press it together then.
func (d *Drawing) FillTextWithin(text string, x, y, width float64) {
	d.say("fillText", text, x, y, width)
}

// StrokeText writes the outlines of a text.
func (d *Drawing) StrokeText(text string, x, y float64) { d.say("strokeText", text, x, y) }

// Save remembers all styles, the place of the origin and what Clip has set, until Restore.
func (d *Drawing) Save() {
	d.saved++
	d.do("save")
}

// Restore goes back to what the last Save has remembered. Without one, it does nothing.
func (d *Drawing) Restore() {
	if d.saved > 0 {
		d.saved--
		d.do("restore")
	}
}

// Translate moves the origin, which is the upper left corner at first, for what follows.
func (d *Drawing) Translate(x, y float64) { d.do("translate", x, y) }

// Rotate turns what follows around the origin, clockwise.
func (d *Drawing) Rotate(angle float64) { d.do("rotate", angle) }

// Scale makes what follows larger or smaller, seen from the origin.
func (d *Drawing) Scale(x, y float64) { d.do("scale", x, y) }

// Transform moves, turns, slants and scales what follows in one step, as matrix() does in
// CSS.
func (d *Drawing) Transform(a, b, c, e, f, g float64) { d.do("transform", a, b, c, e, f, g) }

// SetTransform is Transform in place of all that Translate, Rotate, Scale and Transform have
// done before. SetTransform(1, 0, 0, 1, 0, 0) takes them back.
func (d *Drawing) SetTransform(a, b, c, e, f, g float64) { d.do("setTransform", a, b, c, e, f, g) }

// FillPattern is FillStyle with a picture that is repeated in both directions, such as the
// one of the element <img> with this id. See DrawImage.
func (d *Drawing) FillPattern(id string) {
	d.say("createPattern", id)
	d.do("fillStyle")
}

// DrawImage draws the picture of the element <img> with this id, which can be hidden. It
// can also be a <video> or another <canvas>. If width or height is 0, it follows from the
// other one and the shape of the picture, and if both are, the picture has its own size.
func (d *Drawing) DrawImage(id string, x, y, width, height float64) {
	d.say("drawImage", id, x, y, width, height)
}

// DrawImagePart draws a part of a picture. The first four numbers say which one, in pixels
// of the picture.
func (d *Drawing) DrawImagePart(id string, partX, partY, partWidth, partHeight, x, y, width, height float64) {
	d.say("drawImage", id, partX, partY, partWidth, partHeight, x, y, width, height)
}

// ImageSmoothingEnabled says whether pictures get soft when they are drawn larger than they
// are. Without it, one shows its pixels.
func (d *Drawing) ImageSmoothingEnabled(on bool) {
	n := 0.0
	if on {
		n = 1
	}
	d.do("imageSmoothingEnabled", n)
}

// Pixels draws a picture that page code has computed, such as a map of temperatures. Each
// of the colors is one of its pixels, such as 0xcc0000 for red, from left to right and then
// down. columns says how many are in a row. The picture is stretched to width and height.
func (d *Drawing) Pixels(x, y, width, height float64, columns int, colors []uint32) {
	numbers := []float64{x, y, width, height, float64(columns)}
	for _, c := range colors {
		numbers = append(numbers, float64(c))
	}
	d.do("putImageData", numbers...)
}

// A Gradient is a color that changes from one place to another, for FillGradient and
// StrokeGradient.
type Gradient struct {
	name   string
	from   []float64
	stops  []float64
	colors []string
}

// LinearGradient changes along the line from one point to another.
func LinearGradient(x0, y0, x1, y1 float64) *Gradient {
	return &Gradient{name: "createLinearGradient", from: []float64{x0, y0, x1, y1}}
}

// RadialGradient changes from one circle to another.
func RadialGradient(x0, y0, radius0, x1, y1, radius1 float64) *Gradient {
	return &Gradient{name: "createRadialGradient", from: []float64{x0, y0, radius0, x1, y1, radius1}}
}

// AddColorStop sets the color at a place between 0, the beginning, and 1, the end.
func (g *Gradient) AddColorStop(offset float64, color string) {
	g.stops, g.colors = append(g.stops, offset), append(g.colors, color)
}

// FillGradient is FillStyle with a gradient.
func (d *Drawing) FillGradient(g *Gradient) { d.gradient("fillStyle", g) }

// StrokeGradient is StrokeStyle with a gradient.
func (d *Drawing) StrokeGradient(g *Gradient) { d.gradient("strokeStyle", g) }

func (d *Drawing) gradient(style string, g *Gradient) {
	d.do(g.name, g.from...)
	for i, color := range g.colors {
		d.say("addColorStop", color, g.stops[i])
	}
	d.do(style)
}
