// Package more prints values with every detail.
package more

import (
	"errors"
	"fmt"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Say prints names, types and everything that a verb gets wrong.
func Say(s *conform.State, b *web.Browser, e web.Event) {
	for _, x := range s.Any {
		s.Text(fmt.Sprintf("%+v|%T|%d|%8.3v|%q", x, x, x, x, x))
		if err, ok := x.(error); ok {
			s.Text(fmt.Sprintf("%#v", errors.Unwrap(err)))
		} else {
			s.Text(fmt.Sprintf("%#v", x))
		}
	}
	fmt.Printf("%v\n", s.Any)
}
