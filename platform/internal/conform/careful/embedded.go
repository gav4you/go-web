package careful

import (
	"fmt"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// The methods of these types change the value. Embedded in a struct, page code only calls
// them through an interface, so there is no pointer to the field to be seen anywhere.
type (
	count int
	pair  [2]int
	spot  struct{ x, y int }
)

func (c *count) bump() int { *c += 2; return 1 }
func (p *pair) bump() int  { p[1] += 2; return 1 }
func (s *spot) bump() int  { s.y += 2; return 1 }

// here gives a pointer to keep.
func (c *count) here() *count { return c }
func (p *pair) here() *pair   { return p }
func (s *spot) here() *spot   { return s }

type bumper interface{ bump() int }

type (
	counted struct {
		name string
		count
	}
	paired  struct{ pair }
	spotted struct{ *base }
	base    struct{ spot }
)

// Embedded changes embedded fields through an interface, and keeps pointers to them.
func Embedded(s *conform.State, b *web.Browser, e web.Event) {
	c, p, d := counted{name: "c", count: 1}, paired{pair{0, 1}}, spotted{&base{spot{y: 1}}}
	for _, i := range []bumper{&c, &p, d, d.base} {
		x, y, z := c.count, p.pair, d.spot
		s.Int(i.bump(), int(x), y[1], z.y)
		s.Int(int(c.count), p.pair[1], d.y)
		switch c.count {
		case count(i.bump()), c.count - 2:
			s.Text("another number")
		default:
			s.Text("the same number")
		}
		switch d.spot {
		case spot{y: 10 * i.bump()}:
			s.Text("another place")
		case d.spot:
			s.Text("the same place")
		}
	}

	kept := any(&p).(interface{ here() *pair }).here()
	p.pair = pair{5, 6}
	kept[0]++
	s.Text(fmt.Sprint(*kept, p.pair, p))
	there := any(d).(interface{ here() *spot }).here()
	d.spot = spot{7, 8}
	there.x++
	s.Text(fmt.Sprint(*there, d.spot, *d.base, c))
	number := any(&c).(interface{ here() *count }).here()
	c.count = 7
	*number++
	c = counted{"d", c.count * 10}
	s.Text(fmt.Sprint(*number, c))
}
