package main

import "math"

var night = rgb{11, 16, 32}

// moon shows the Moon going around the Earth on the left, and what it looks
// like from the Earth on the right. The Sun is far away to the left.
func moon() clip {
	const (
		ex, ey, orbit = 330.0, 372.0, 210.0
		mx, my, big   = 930.0, 360.0, 230.0
		seconds       = 24
	)
	// The surface doesn't change, so it is computed once.
	size := int(2*big) + 2
	surface := make([]float64, size*size)
	for y := range size {
		for x := range size {
			u, v := float64(x)/big-1, float64(y)/big-1
			k := 0.66 + 0.5*rough(3.1*u+20, 3.1*v+20)
			for _, c := range [][3]float64{{-0.3, -0.35, 0.16}, {0.25, 0.1, 0.12}, {-0.1, 0.5, 0.18}, {0.5, -0.4, 0.09}, {-0.6, 0.15, 0.1}, {0.15, -0.65, 0.08}, {0.45, 0.5, 0.07}} {
				d := math.Hypot(u-c[0], v-c[1]) / c[2]
				if d < 1.25 {
					k += 0.16*math.Exp(-40*(d-1)*(d-1)) - 0.13*smooth(1.1-d)
				}
			}
			surface[y*size+x] = k
		}
	}
	return clip{
		name: "moon", seconds: seconds, poster: 6.4,
		still: func(f *frame) {
			f.fill(func(x, y int) rgb {
				glow := math.Exp(-float64(x) / 170)
				c := shade(night, 1+0.35*float64(y)/height)
				return rgb{uint8(min(255, float64(c.r)+150*glow)), uint8(min(255, float64(c.g)+118*glow)), uint8(min(255, float64(c.b)+50*glow))}
			})
			for i := range 150 {
				x, y := noise(float64(i)*7.3, 1)*1.5-0.25, noise(3, float64(i)*5.1)*1.5-0.25
				f.disc(x*width, y*height, 0.7+0.9*noise(float64(i), float64(i)), rgb{220, 226, 245}, 0.25+0.5*noise(float64(i)*3, 9))
			}
			for i := range 9 {
				y := 70 + float64(i)*72
				f.arrow(20, y, 78, y, 3, rgb{255, 214, 120}, 0.75)
			}
			f.ring(ex, ey, orbit, 2, rgb{130, 145, 185}, 0.5)
		},
		draw: func(f *frame, t float64) {
			// One month, a little slower at the new and at the full Moon.
			turn := t / seconds
			turn -= 0.035 * math.Sin(4*math.Pi*turn)
			// It starts between the Earth and the Sun, and goes around against the
			// clock, as seen from above the North Pole.
			angle := math.Pi - 2*math.Pi*turn
			px, py := ex+orbit*math.Cos(angle), ey+orbit*math.Sin(angle)
			ball(f, ex, ey, 58, rgb{70, 130, 220})
			ball(f, px, py, 25, rgb{214, 214, 208})
			f.line(ex+62*math.Cos(angle), ey+62*math.Sin(angle), px-30*math.Cos(angle), py-30*math.Sin(angle), 2, rgb{160, 200, 255}, 0.55)
			// The Moon as the Earth sees it: the light comes from the Sun's side.
			sun := 2 * math.Pi * turn
			lx, lz := math.Sin(sun), -math.Cos(sun)
			for y := range size {
				v := float64(y)/big - 1
				for x := range size {
					u := float64(x)/big - 1
					d := u*u + v*v
					if d > 1.02 {
						continue
					}
					edge := min(1, (1-math.Sqrt(d))*big+0.5)
					if edge <= 0 {
						continue
					}
					z := math.Sqrt(max(0, 1-d))
					light := max(0, u*lx+z*lz)
					k := surface[y*size+x] * (0.045 + 1.05*math.Pow(light, 0.7))
					f.blend(int(mx-big)+x, int(my-big)+y, shade(rgb{226, 224, 214}, k), edge)
				}
			}
			f.ring(mx, my, big, 1.5, rgb{150, 160, 190}, 0.35)
		},
		sound: func(t float64) float64 {
			return tune(t, 1.5, []float64{220, 277.18, 329.63, 415.3, 329.63, 277.18, 246.94, 293.66, 369.99, 440, 369.99, 293.66})
		},
	}
}

// phases draws the eight phases of the Moon in a row, for browsers that can't
// show the 3D model.
func phases(file string) error {
	f := newFrame()
	f.fill(func(x, y int) rgb { return night })
	for i := range 8 {
		cx, cy, r := 80+160*float64(i), 100.0, 62.0
		sun := 2 * math.Pi * float64(i) / 8
		for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
			for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
				u, v := (float64(x)+0.5-cx)/r, (float64(y)+0.5-cy)/r
				d := math.Hypot(u, v)
				a := (1-d)*r + 0.5
				if a <= 0 {
					continue
				}
				z := math.Sqrt(max(0, 1-d*d))
				light := max(0, u*math.Sin(sun)-z*math.Cos(sun))
				k := (0.7 + 0.45*rough(3.1*u+20, 3.1*v+20)) * (0.05 + math.Pow(light, 0.7))
				f.blend(x, y, shade(rgb{226, 224, 214}, k), a)
			}
		}
	}
	return poster(f, file, "crop=1280:200:0:0,scale=960:150:flags=lanczos")
}

// ball draws a ball lit from the left.
func ball(f *frame, cx, cy, r float64, c rgb) {
	for y := int(cy - r - 1); y <= int(cy+r+1); y++ {
		for x := int(cx - r - 1); x <= int(cx+r+1); x++ {
			u, v := (float64(x)+0.5-cx)/r, (float64(y)+0.5-cy)/r
			d := math.Hypot(u, v)
			if a := (1-d)*r + 0.5; a > 0 {
				f.blend(x, y, shade(c, 0.12+0.98*smooth(max(0, 0.5-u*1.4))), a)
			}
		}
	}
}

// bridge shows a truck on a stone arch, and where its weight goes.
func bridge() clip {
	const (
		cx, cy, inner, outer = 640.0, 640.0, 330.0, 412.0
		road                 = cy - outer - 10
		seconds              = 20
		stones               = 17
	)
	sky := rgb{226, 236, 244}
	return clip{
		name: "bridge", seconds: seconds, poster: 9.2,
		still: func(f *frame) {
			f.fill(func(x, y int) rgb {
				k := float64(y) / height
				return rgb{uint8(lerp(float64(sky.r), 250, k)), uint8(lerp(float64(sky.g), 244, k)), uint8(lerp(float64(sky.b), 232, k))}
			})
			f.box(-50, 600, width+50, height+50, 0, rgb{118, 162, 190}, 1)
			f.box(-50, road, cx-inner, height+50, 4, rgb{156, 140, 122}, 1)
			f.box(cx+inner, road, width+50, height+50, 4, rgb{156, 140, 122}, 1)
			f.shape(cx-outer, road, cx+outer, cy, rgb{178, 160, 138}, 1, func(x, y float64) float64 {
				return max(outer-math.Hypot(x-cx, y-cy), road-y, math.Abs(x-cx)-outer)
			})
			f.box(-50, road-16, width+50, road+4, 2, rgb{92, 92, 98}, 1)
		},
		draw: func(f *frame, t float64) {
			x := lerp(-160, width+160, smooth((t-0.5)/(seconds-2.5)))
			for i := range stones {
				a0 := math.Pi + math.Pi*float64(i)/stones
				a1 := math.Pi + math.Pi*float64(i+1)/stones
				mid := (a0 + a1) / 2
				// A stone near the truck carries more, and so do the ones below it.
				near := math.Exp(-math.Pow((cx+370*math.Cos(mid)-x)/260, 2))
				side := math.Abs(math.Cos(mid))
				load := 0.0
				if x > cx-outer-60 && x < cx+outer+60 {
					load = min(1, near+0.45*side)
				}
				c := rgb{uint8(lerp(196, 232, load)), uint8(lerp(178, 122, load)), uint8(lerp(152, 82, load))}
				f.shape(cx-outer, cy-outer, cx+outer, cy, c, 1, func(px, py float64) float64 {
					r := math.Hypot(px-cx, py-cy)
					a := math.Atan2(py-cy, px-cx)
					if a < 0 {
						a += 2 * math.Pi
					}
					return max(inner-r, r-outer, (a0-a)*r+1.6, (a-a1)*r+1.6)
				})
			}
			if on := smooth((outer + 60 - math.Abs(x-cx)) / 120); on > 0 {
				red := rgb{178, 40, 32}
				beat := 6 * math.Sin(2*math.Pi*1.2*t)
				f.arrow(x, road+14, x, road+64+beat, 7, red, on)
				for _, s := range []float64{-1, 1} {
					for i := range 3 {
						a := math.Pi*1.5 + s*(0.42+0.38*float64(i))
						b := a + s*0.24
						f.arrow(cx+371*math.Cos(a), cy+371*math.Sin(a), cx+371*math.Cos(b), cy+371*math.Sin(b), 6, red, on*(0.95-0.15*float64(i)))
					}
					f.arrow(cx+s*(outer+72), cy-28, cx+s*(outer+8), cy-28, 7, rgb{24, 92, 140}, on)
				}
			}
			// The truck.
			y := road - 16
			f.box(x-86, y-84, x+34, y-20, 6, rgb{38, 110, 150}, 1)
			f.box(x+38, y-64, x+86, y-20, 8, rgb{230, 172, 60}, 1)
			f.box(x+58, y-56, x+80, y-40, 3, rgb{214, 234, 244}, 1)
			f.box(x-88, y-24, x+88, y-14, 3, rgb{52, 54, 60}, 1)
			for _, dx := range []float64{-56, -20, 60} {
				f.disc(x+dx, y-13, 14, rgb{36, 36, 40}, 1)
				f.disc(x+dx, y-13, 6, rgb{170, 174, 180}, 1)
			}
		},
		sound: func(t float64) float64 {
			return tune(t, 1.25, []float64{146.83, 220, 174.61, 220, 130.81, 196, 164.81, 196})
		},
	}
}

// sound shows how a push travels through the air from a tuning fork to an ear.
func sound() clip {
	const (
		fx, fy  = 150.0, 360.0
		seconds = 20
		speed   = 210.0 // pixels in a second
		length  = 150.0 // of a wave, in pixels
	)
	type dot struct{ x, y float64 }
	var air []dot
	for i := range 22 * 9 {
		x := 250 + 41*float64(i%22) + 14*noise(float64(i), 2)
		y := 95 + 66*float64(i/22) + 20*noise(float64(i), 4)
		air = append(air, dot{x, y})
	}
	return clip{
		name: "sound", seconds: seconds, poster: 11, rough: 8,
		still: func(f *frame) {
			f.fill(func(x, y int) rgb {
				return rgb{uint8(lerp(18, 28, float64(y)/height)), uint8(lerp(30, 48, float64(y)/height)), uint8(lerp(44, 66, float64(y)/height))}
			})
			// The ear.
			f.ring(1185, fy, 74, 15, rgb{236, 190, 160}, 1)
			f.ring(1192, fy+8, 38, 10, rgb{216, 160, 130}, 1)
			f.disc(1196, fy+10, 13, rgb{120, 70, 60}, 1)
		},
		draw: func(f *frame, t float64) {
			swing := 7 * math.Sin(2*math.Pi*speed/length*t) * smooth(t/0.6)
			steel := rgb{196, 206, 220}
			f.line(fx, fy+170, fx, fy+250, 14, steel, 1)
			for _, s := range []float64{-1, 1} {
				f.line(fx, fy+170, fx+s*34, fy+130, 14, steel, 1)
				f.line(fx+s*34, fy+130, fx+s*(34+swing), fy-170, 14, steel, 1)
			}
			front := speed * (t - 0.4)
			for _, d := range air {
				r := math.Hypot(d.x-fx, 0.55*(d.y-fy))
				push := 0.0
				if r < front {
					push = smooth((front-r)/80) * math.Sin(2*math.Pi*(r-front)/length)
				}
				dense := 0.5 + 0.5*math.Cos(2*math.Pi*(r-front)/length)
				if r >= front {
					dense = 0.2
				}
				f.disc(d.x+16*push, d.y, 8, rgb{uint8(lerp(110, 255, dense)), uint8(lerp(160, 206, dense)), uint8(lerp(196, 110, dense))}, 0.9)
			}
			if front > 960 {
				f.ring(1192, fy+8, 38+3*math.Sin(2*math.Pi*speed/length*t), 4, rgb{255, 206, 110}, 0.9)
			}
		},
		sound: func(t float64) float64 {
			return 0.55 * math.Sin(2*math.Pi*440*t) * (0.72 + 0.28*math.Sin(2*math.Pi*1.4*t)) * smooth(t/2)
		},
	}
}
