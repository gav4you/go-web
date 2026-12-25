package main

import "math"

type rgb struct{ r, g, b uint8 }

// frame is a picture of width by height pixels.
type frame struct{ pix []uint8 }

func newFrame() *frame { return &frame{make([]uint8, 3*width*height)} }

func (f *frame) fill(at func(x, y int) rgb) {
	for y := range height {
		for x := range width {
			c := at(x, y)
			i := 3 * (y*width + x)
			f.pix[i], f.pix[i+1], f.pix[i+2] = c.r, c.g, c.b
		}
	}
}

// blend puts c over the pixel, with a from 0 to 1.
func (f *frame) blend(x, y int, c rgb, a float64) {
	if a <= 0 || x < 0 || y < 0 || x >= width || y >= height {
		return
	}
	w := int(256 * min(1, a))
	i := 3 * (y*width + x)
	mix := func(old, new uint8) uint8 { return uint8((int(old)*(256-w) + int(new)*w) >> 8) }
	f.pix[i], f.pix[i+1], f.pix[i+2] = mix(f.pix[i], c.r), mix(f.pix[i+1], c.g), mix(f.pix[i+2], c.b)
}

// shape paints every pixel in a box by its distance to an edge: inside is
// negative. The edge is one pixel wide, which keeps it smooth.
func (f *frame) shape(x0, y0, x1, y1 float64, c rgb, a float64, dist func(x, y float64) float64) {
	for y := max(0, int(y0)-1); y <= min(height-1, int(y1)+1); y++ {
		for x := max(0, int(x0)-1); x <= min(width-1, int(x1)+1); x++ {
			if d := dist(float64(x)+0.5, float64(y)+0.5); d < 0.5 {
				f.blend(x, y, c, a*min(1, 0.5-d))
			}
		}
	}
}

func (f *frame) disc(cx, cy, r float64, c rgb, a float64) {
	f.shape(cx-r, cy-r, cx+r, cy+r, c, a, func(x, y float64) float64 { return math.Hypot(x-cx, y-cy) - r })
}

func (f *frame) ring(cx, cy, r, w float64, c rgb, a float64) {
	f.shape(cx-r-w, cy-r-w, cx+r+w, cy+r+w, c, a, func(x, y float64) float64 { return math.Abs(math.Hypot(x-cx, y-cy)-r) - w/2 })
}

func (f *frame) line(x0, y0, x1, y1, w float64, c rgb, a float64) {
	dx, dy := x1-x0, y1-y0
	l := dx*dx + dy*dy
	f.shape(min(x0, x1)-w, min(y0, y1)-w, max(x0, x1)+w, max(y0, y1)+w, c, a, func(x, y float64) float64 {
		t := 0.0
		if l > 0 {
			t = max(0, min(1, ((x-x0)*dx+(y-y0)*dy)/l))
		}
		return math.Hypot(x-x0-t*dx, y-y0-t*dy) - w/2
	})
}

func (f *frame) arrow(x0, y0, x1, y1, w float64, c rgb, a float64) {
	f.line(x0, y0, x1, y1, w, c, a)
	angle := math.Atan2(y1-y0, x1-x0)
	for _, turn := range []float64{2.6, -2.6} {
		f.line(x1, y1, x1+4*w*math.Cos(angle+turn), y1+4*w*math.Sin(angle+turn), w, c, a)
	}
}

func (f *frame) box(x0, y0, x1, y1, round float64, c rgb, a float64) {
	f.shape(x0, y0, x1, y1, c, a, func(x, y float64) float64 {
		dx := max(x0+round-x, x-x1+round, 0)
		dy := max(y0+round-y, y-y1+round, 0)
		return math.Hypot(dx, dy) - round
	})
}

func smooth(t float64) float64 {
	t = max(0, min(1, t))
	return t * t * (3 - 2*t)
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func shade(c rgb, k float64) rgb {
	p := func(v uint8) uint8 { return uint8(max(0, min(255, float64(v)*k))) }
	return rgb{p(c.r), p(c.g), p(c.b)}
}

// noise is smooth and always the same.
func noise(x, y float64) float64 {
	xi, yi := math.Floor(x), math.Floor(y)
	at := func(i, j float64) float64 {
		h := uint32(int64(i))*374761393 + uint32(int64(j))*668265263
		h = (h ^ h>>13) * 1274126177
		return float64((h^h>>16)&0xffff) / 0xffff
	}
	tx, ty := smooth(x-xi), smooth(y-yi)
	return lerp(lerp(at(xi, yi), at(xi+1, yi), tx), lerp(at(xi, yi+1), at(xi+1, yi+1), tx), ty)
}

func rough(x, y float64) float64 {
	return 0.5*noise(x, y) + 0.3*noise(2.1*x+7, 2.1*y+3) + 0.2*noise(4.3*x+1, 4.3*y+9)
}
