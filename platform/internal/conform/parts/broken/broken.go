// Package broken holds a page whose start-up code fails, so it never opens.
package broken

import "github.com/gav4you/go-web/platform/web"

type State struct{ N int }

var list []int

// Go looks for the first of these numbers before it calls later. In a function, it would call
// later first.
var numbers = []int{list[len(list)], later()}

func later() int { panic("Go doesn't come to this") }

// Page needs the numbers.
var Page = web.Page[State]{Open: open}

func open(s *State, b *web.Browser, start web.Start) { s.N = numbers[0] }
