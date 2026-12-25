// Package broken holds a page whose start-up code fails, so it never opens.
package broken

import "github.com/gav4you/go-web/platform/web"

type State struct{ N int }

var list []int

var first = list[len(list)]

// Page needs the value of first.
var Page = web.Page[State]{Open: open}

func open(s *State, b *web.Browser, start web.Start) { s.N = first }
