package page

import (
	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/late"
	"github.com/gav4you/go-web/platform/web"
)

// Values in interfaces go to code that is downloaded later, and come back from it.
// Neither side knows the other's types.

type gift struct{ Inside []int }

func (g gift) Open() int       { return len(g.Inside) }
func (g *gift) Close(n int)    { g.Inside = append(g.Inside, n) }
func (g gift) Compare(any) int { return 0 }

type ribbon string

func (r ribbon) Open() int { return -len(r) }

// weight is what only late's types have.
type weight interface{ Weight() int }

// These are made before the page starts, and only code that comes later asks what they are.
var given = []any{gift{[]int{1, 2}}, &gift{}, ribbon("red"), conform.Point{X: 5, Y: 6}, nil, late.Sealed}

func gives(s *conform.State, b *web.Browser, e web.Event) {
	s.Any = append([]any{len(s.Any)}, given...)
}

func returns(s *conform.State, b *web.Browser, e web.Event) {
	for _, v := range s.Any {
		if w, ok := v.(weight); ok {
			s.Int(w.Weight())
		}
		switch v := v.(type) {
		case *gift:
			s.Int(v.Open(), v.Compare(nil))
		case late.Letter:
			s.Text("letter " + v.To)
		case interface{ Error() string }:
			s.Text(v.Error())
		}
	}
	s.Bool(s.Any[len(s.Any)-1] == late.Sealed, s.Shape != nil)
}
