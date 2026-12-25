// Package stops holds code that must stop the page. Go panics in some of these
// cases. In the others Go goes on: with bytes that are not text, with a number
// that it doesn't promise, or with more nested calls than a browser has room for.
package stops

import (
	"errors"
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

// Panics counts the cases in which Go panics, too. They come first.
const Panics = 29

// Cases counts all cases.
const Cases = 38

// Stop runs the case with the number in s.Count.
func Stop(s *conform.State, b *web.Browser, e web.Event) {
	run(s, s.Count)
}

func run(s *conform.State, n int) {
	list := []int{1, 2, 3}
	zero := s.Count - n
	three := zero + 3
	switch n {
	case 1:
		s.Int(list[three])
	case 2:
		s.Int(list[zero-1])
	case 3:
		list[three] = 1
	case 4:
		s.Int(5 / zero)
	case 5:
		s.Int(5 % zero)
	case 6:
		s.Int(list[three-1 : zero]...)
	case 7:
		var m map[string]int
		m["x"] = 1
	case 8:
		var p *conform.Point
		s.Int(p.X)
	case 9:
		var err error
		s.Text(err.Error())
	case 10:
		panic("on purpose")
	case 11:
		panic(errors.New("an error"))
	case 12:
		s.Int(int("abc"[three]))
	case 13:
		s.Text("abc"[three+1:])
	case 14:
		var f func()
		f()
	case 15:
		s.Int(make([]int, zero-1)...)
	case 16:
		_ = list[three]
	case 17:
		var p *conform.Point
		_ = p.X
	case 18:
		s.Text(strings.Repeat("x", zero-1))
	case 19:
		var p *conform.Point
		q := *p
		s.Int(q.X)
	case 20:
		var p *conform.Point
		s.Bool(*p == conform.Point{})
	case 21:
		var p *conform.Point
		s.Int(p.Moved(1, 2).X)
	case 22:
		var p *conform.Point
		f := p.Moved
		s.Int(f(1, 2).X)
	case 23:
		s.Text("abc"[zero-1:])
	case 24:
		var p *conform.Point
		_ = *p
	case 25:
		var p *conform.Point
		q := &*p
		s.Bool(q == nil)
	case 26:
		var p *struct{}
		*p = struct{}{}
	case 27:
		var p *conform.Point
		s.Bool((*p).Missing())
	case 28:
		var p *conform.Point
		f := (*p).Missing
		s.Bool(f())
	case 29:
		var p *struct{ Rows [2][2]int }
		for i, x := range p.Rows[zero] {
			s.Int(i, x)
		}
	case 30:
		s.Text("é"[:1])
	case 31:
		s.Text(string([]byte{0xff}))
	case 32:
		s.Int(list[:1][:3]...)
	case 33:
		s.Int(int(1e300 * float64(three)))
	case 34:
		s.Int(int(int8(127.5 + float64(three))))
	case 35:
		s.Int(int(uint32(float64(zero) - 1)))
	case 36:
		s.Int(int(int16(float64(zero) / float64(zero))))
	case 37:
		s.Int(int(uint64(float64(zero) - 1)))
	case 38:
		s.Int(depth(1_000_000))
	}
}

func depth(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + depth(n-1)
}
