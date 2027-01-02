package late

import (
	"errors"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Letter is a type that others can name, and parcel isn't.
type Letter struct{ To string }

type parcel struct {
	Letter
	grams int
}

func (l Letter) Weight() int  { return 20 }
func (p *parcel) Weight() int { p.grams++; return p.grams + p.Letter.Weight() }

// Sealed is an error that both sides know.
var Sealed = errors.New("sealed")

type opener interface{ Open() int }

// Takes looks at values that other code made, and leaves some of its own.
func Takes(s *conform.State, b *web.Browser, e web.Event) {
	for _, v := range s.Any {
		o, _ := v.(opener)
		if c, ok := v.(interface{ Close(int) }); ok {
			c.Close(7)
			s.Int(8)
		}
		if o != nil {
			s.Int(o.Open())
		}
		if t, ok := v.(interface{ String() string }); ok {
			s.Text(t.String())
		}
		s.Bool(v == Sealed)
	}
	s.Any = append(s.Any, Letter{"Ann"}, &parcel{Letter{"Bob"}, 100}, &Letter{"Cy"}, Sealed)
}
