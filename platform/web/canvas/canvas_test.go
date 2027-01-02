package canvas

import (
	"math"
	"strings"
	"testing"

	"github.com/gav4you/go-web/platform/web"
)

func TestString(t *testing.T) {
	var d Drawing
	d.FillStyle("#c00")
	d.FillRect(10, 10, 50.5, 80)
	d.BeginPath()
	d.SetLineDash()
	d.FillText("5 \"a\"", 1, 2)
	d.FillRect(0, 0, 1, 1)
	g := LinearGradient(0, 0, 10, 0)
	g.AddColorStop(0.5, "red")
	d.StrokeGradient(g)
	d.EllipseCounterclockwise(1, 2, 3, 4, 5, 6, 7)
	want := `fillStyle("#c00")
fillRect(10, 10, 50.5, 80)
beginPath()
setLineDash()
fillText("5 \"a\"", 1, 2)
fillRect(0, 0, 1, 1)
createLinearGradient(0, 0, 10, 0)
addColorStop("red", 0.5)
strokeStyle()
ellipse(1, 2, 3, 4, 5, 6, 7, 1)
`
	if got := d.String(); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	if got := (Drawing{}).String(); got != "" {
		t.Errorf("an empty drawing has the steps %q", got)
	}
}

// Whoever copies a drawing can go on with both, whatever room is left in its lists.
func TestCopies(t *testing.T) {
	for n := range 20 {
		var d Drawing
		for range n {
			d.LineTo(1, 1)
		}
		before := d.String()
		one, two := d, d
		one.FillStyle("red")
		one.LineTo(2, 2)
		d.LineTo(3, 3)
		two.FillText("two", 4, 4)
		three := two
		two.LineTo(5, 5)
		three.LineTo(6, 6)
		for _, x := range []struct {
			d    Drawing
			want string
		}{
			{one, "fillStyle(\"red\")\nlineTo(2, 2)\n"},
			{d, "lineTo(3, 3)\n"},
			{two, "fillText(\"two\", 4, 4)\nlineTo(5, 5)\n"},
			{three, "fillText(\"two\", 4, 4)\nlineTo(6, 6)\n"},
		} {
			if got := x.d.String(); got != before+x.want {
				t.Fatalf("after %d steps: got %q, want %q", n, got, before+x.want)
			}
		}
	}
}

func TestRestore(t *testing.T) {
	var d Drawing
	d.Restore()
	d.Save()
	d.Save()
	d.Restore()
	d.Restore()
	d.Restore()
	d.Save()
	if got, want := d.String(), "save()\nsave()\nrestore()\nrestore()\nsave()\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if d.saved != 1 {
		t.Errorf("%d are open, want 1", d.saved)
	}
}

// A browser throws at a radius that is larger than the rectangle, and draws in the other
// direction for a negative size.
func TestRoundRect(t *testing.T) {
	for _, c := range []struct{ width, height, radius, want float64 }{{60, 30, 10, 10}, {60, 30, 100, 15}, {-60, 30, 10, -10}, {4, -30, 10, 2}, {0, 30, 10, 0}} {
		var d Drawing
		d.RoundRect(100, 100, c.width, c.height, c.radius)
		if got := d.steps[2] - 100; got != c.want {
			t.Errorf("%v: the path begins %v to the right, want %v", c, got, c.want)
		}
		if radius := d.steps[4+2+4]; radius != math.Abs(c.want) {
			t.Errorf("%v: got the radius %v", c, radius)
		}
	}
}

func TestEffects(t *testing.T) {
	b := new(web.Browser)
	var d Drawing
	d.Save()
	d.Font("9px serif")
	d.FillText("a\x00b", 1, 2)
	Draw(b, "chart", d)
	Add(b, "chart", d)
	File(b, "made", "chart", "chart.png", 300)
	MeasureText(b, "wide", "chart", "9px serif", "text")
	list := b.Take()
	if len(list) != 4 {
		t.Fatalf("got %d effects", len(list))
	}
	for _, e := range list[:2] {
		if e.ID != "chart" || e.Name != "save font fillText" || e.Text != "9px serif\x00ab" || e.Num != 1 || len(e.List) != 2+2+4 {
			t.Errorf("got %+v", e)
		}
	}
	if e := list[2]; e.Op != "canvas.file" || e.ID != "made" || e.Name != "chart" || e.Text != "chart.png" || e.Num != 300 {
		t.Errorf("got %+v", e)
	}
	if e := list[3]; e.ID != "wide" || e.Name != "chart" || !strings.HasPrefix(e.Text, "9px serif\x00") {
		t.Errorf("got %+v", e)
	}
}
