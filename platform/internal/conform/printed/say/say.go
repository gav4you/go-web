// Package say prints values that it knows nothing about, and makes some itself.
package say

import (
	"fmt"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

type size struct{ W, H int }

func (z size) String() string { return fmt.Sprintf("%dx%d", z.W, z.H) }

// Say prints everything as it is.
func Say(s *conform.State, b *web.Browser, e web.Event) {
	for _, x := range s.Any {
		s.Text(fmt.Sprint(x))
	}
	fmt.Println(s.Any...)
	s.Any = append(s.Any, size{3, 4}, []size{{5, 6}}, fmt.Errorf("around: %w", conform.Point{}.Bad()))
}
