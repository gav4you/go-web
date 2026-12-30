package late

import (
	"fmt"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/kit"
	"github.com/gav4you/go-web/platform/web"
)

// Kits uses generic code with types that only this package has, and some with the
// types that the opening code uses, too.
func Kits(s *conform.State, b *web.Browser, e web.Event) {
	letters := []Letter{{"Zoe"}, {"Ann"}, {"Moe"}}
	s.Keep(kit.Sort(letters, func(l Letter) string { return l.To }), kit.Keys(kit.SetOf(letters[0].To, "Bea")))
	var parcels kit.Tree[int, *parcel]
	for i, l := range letters {
		parcels.Set(-i, &parcel{l, i})
	}
	parcels.Walk(func(k int, p *parcel) bool { s.Int(k, p.Weight()); return true })
	s.Int(kit.Sum(1, 2, 3))
	s.Text(kit.Count(Letter{}), kit.Count(5), fmt.Sprintf("%T", kit.Some(parcel{})))
	for _, v := range s.Any {
		if m, ok := v.(kit.Maybe[int]); ok {
			s.Int(m.Or(-1))
		}
		if m, ok := v.(interface {
			Or(*conform.Point) *conform.Point
		}); ok {
			s.Keep(m.Or(&conform.Point{X: 9}))
		}
	}
	s.Keep(kit.Some(Letter{"Kim"}), kit.Some(3))
}
