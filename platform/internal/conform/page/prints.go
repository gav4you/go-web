package page

import (
	"math"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

type level int8

type ratio float64

// prints writes lines to the terminal, or to the browser's console.
func prints(s *conform.State, b *web.Browser, e web.Event) {
	println()
	println("one text, 100% %s %d %c %% of it")
	println("%s %d", "stays", "as it is", "", "ä😀", " ")
	println(1, -1, 0, 1<<62, math.MinInt64, uint64(math.MaxUint64), 'x', level(-7), uint8(200))
	println(true, false, s.Count >= 0)
	println(0.0, 1.0, -1.5, 100000.0, 999999.0, 1e6, 1234567.5, 123456789.0, 1e20, 1e21, 1e22, 1e100)
	println(1e-4, 0.00012345, 1e-5, -2.5e-7, 5e-324, math.MaxFloat64, ratio(0.25), 1.0/3)
	zero := 0.0
	println(-zero, zero*-1, 1/zero, -1/zero, zero/zero)
	x, y := 0.1, 0.2
	println(x+y, "is not", 0.3)
	n := 0
	next := func() int { n++; return n }
	println(next(), next(), "and", next())
	s.Int(n)
}
