package page

import (
	"errors"
	"sync"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/spare"
	"github.com/gav4you/go-web/platform/web"
)

// Functions that do their work once, and remember the results. These get their
// state when the page starts.
var (
	calls  int
	center = sync.OnceValue(func() conform.Point {
		calls++
		return conform.Point{X: calls, Y: 10}
	})
	doubled = sync.OnceValue(func() int { return center().X*2 + center().Y })
)

func counted() ([3]int, error) {
	calls++
	return [3]int{calls, 1, 2}, errors.New("half")
}

type cellar struct {
	fill  func()
	books func() []string
}

func once(s *conform.State, b *web.Browser, e web.Event) {
	s.Int(calls)
	s.Int(doubled())
	s.Int(doubled(), calls)
	// Each call gives a copy.
	p := center()
	p.X += 100
	s.Int(p.X, center().X, center().Y)

	pair := sync.OnceValues(counted)
	list, err := pair()
	list[0] = -1
	again, same := pair()
	s.Int(list[0], again[0], calls)
	s.Bool(err == same)
	s.Text(err.Error())

	// But a slice is the same one, and each function has a state of its own.
	made := func() func() []string {
		return sync.OnceValue(func() []string { calls++; return []string{"a", "b"} })
	}
	one, two := made(), made()
	one()[0] = "x"
	s.Text(one()...)
	s.Text(two()...)
	s.Int(calls)

	filled := 0
	at := cellar{books: made()}
	at.fill = sync.OnceFunc(func() { filled++; at.books()[1] = "c" })
	for range 3 {
		at.fill()
	}
	s.Int(filled)
	s.Text(at.books()...)
	all := map[string]func(){"count": sync.OnceFunc(func() { filled += 10 })}
	all["count"]()
	all["count"]()
	s.Int(filled)

	s.Int(spare.Total)
	s.Int(spare.Second())
}
