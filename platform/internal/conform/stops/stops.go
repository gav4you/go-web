// Package stops holds code that must stop the page. Go panics in some of these
// cases. In the others Go would go on with a number that a browser can't hold
// exactly, or with text that is not text.
package stops

import (
	"errors"
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/conform"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

// Panics counts the cases in which Go panics, too. They come first.
const Panics = 22

// Cases counts all cases.
const Cases = 34

// Stop runs the case with the number in s.Count.
func Stop(s *conform.State, b *web.Browser, e web.Event) {
	run(s, s.Count)
}

func run(s *conform.State, n int) {
	list := []int{1, 2, 3}
	zero := s.Count - n
	big := 1<<53 - 1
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
		s.Int(big + 1)
	case 24:
		s.Int(big * 3)
	case 25:
		s.Int(-big - 2)
	case 26:
		s.Int(1 << (three * 20))
	case 27:
		s.Int(int(uint(zero) - 1))
	case 28:
		s.Int(int(uint(zero - 5)))
	case 29:
		s.Text("é"[:1])
	case 30:
		s.Text(string([]byte{0xff}))
	case 31:
		s.Int(list[:1][:3]...)
	case 32:
		s.Int(int(1e300 * float64(three)))
	case 33:
		s.Count = big
		s.Count++
	case 34:
		x := big
		x += three
		s.Int(x)
	}
}
