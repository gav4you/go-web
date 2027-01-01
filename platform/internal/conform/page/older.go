//go:build go1.21

package page

import (
	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// The first line makes this a file for Go 1.21, where all rounds of a loop share
// its variables. These loops don't depend on it, so page code can use them.
func older(s *conform.State, b *web.Browser, e web.Event) {
	var fs []func() int
	var ps []*item
	for i := 0; i < 3; i++ {
		i := i
		fs = append(fs, func() int { i += 10; return i })
	}
	for i, j := 0, 9; i < j; i, j = i+2, j-1 {
		sum := i*100 + j
		fs = append(fs, func() int { return sum })
	}
	for i := 0; i < 9; i++ {
		i += i
		s.Int(i)
	}
	for v := (item{S: "a"}); v.N < 3; v.N++ {
		v.S += "b"
		w := v
		ps = append(ps, &w)
	}
	for i, v := range []item{{1, "x"}, {2, "y"}} {
		v.N += i * 10
		v := v
		ps = append(ps, &v)
		i++
		s.Int(i)
	}
	for k, v := range map[string]int{"only": 5} {
		k, v := k, v
		fs = append(fs, func() int { return len(k) + v })
	}
	for i, r := range "aé😀" {
		r := r
		fs = append(fs, func() int { return int(r) })
		s.Int(i)
	}
	for i := range [3]int{} {
		func() { s.Int(len(fs)) }()
		s.Int(i)
	}
	for _, f := range fs {
		s.Int(f(), f())
	}
	for _, p := range ps {
		s.Int(p.N)
		s.Text(p.S)
	}
}
