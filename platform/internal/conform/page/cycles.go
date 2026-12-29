package page

import (
	"encoding/json"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// A loop has lists that can be a part of their own elements.
type loop struct {
	N    int
	Kids []loop
	In   struct{ Deep []loop }
	Both [2][]loop
	By   map[string][]loop
	Next *loop
}

// Go panics when an element makes the list shorter than the text says. Package
// stops has these cases.
var circular = []string{
	`{"Kids":[]}`,
	`{"Kids":null}`,
	`{"Kids":[null]}`,
	`{"Kids":[null,null,null]}`,
	`{"N":1,"Kids":[{},{},{}]}`,
	`{"Kids":[{"N":1},{"N":2},{"N":3},{"N":4},{"N":5}]}`,
	`{"Kids":[{"Kids":[{},{}]}]}`,
	`{"Kids":[{"Kids":[{"N":1},{"N":2},{"N":3}]},{"N":4},{"N":5}]}`,
	`{"Kids":[{"N":1},{"Kids":[{"N":2},{"N":3},{"N":4},{"N":5}]},{"N":6}]}`,
	`{"Kids":[{"Kids":[{"Kids":[{"N":1},{"N":2}]},{"N":3}]},{"N":4}]}`,
	`{"Kids":[{"N":1,"Kids":7},8,{"N":2}]}`,
	`{"Kids":[{"In":{"Deep":[{"N":1},{"N":2}]}},{"In":{"Deep":[null,null,null,null]}}]}`,
	`{"In":{"Deep":[{"In":{"Deep":[{"N":1},{"N":2}]}},{"N":3}]}}`,
	`{"In":{"Deep":[null,null,null,{"N":1}]}}`,
	`{"Both":[[{"N":1},{"N":2}],[{"Both":[null,[{"N":3},{"N":4},{"N":5}]]},{"N":6}]]}`,
	`{"Both":[[{"Both":[[{"N":1},{"N":2}]]},{"N":3},{"N":4}]]}`,
	`{"By":{"a":[{"By":{"a":[{"N":1},{"N":2}],"b":[]}},{"N":3}],"b":null}}`,
	`{"Next":{"Kids":[{"Next":{"Kids":[{"N":1},{"N":2},{"N":3}]}},{"N":4},{"N":5}]}}`,
}

// cycles reads JSON into such lists. For each element, Go looks anew for the list
// that it belongs to, because the one before can have changed it.
func cycles(s *conform.State, b *web.Browser, e web.Event) {
	for _, text := range circular {
		for size := 1; size <= 3; size++ {
			for at := range size {
				for _, length := range []int{size, 1} {
					list := many(size)
					x := &list[at]
					part := list[:length]
					x.Kids, x.In.Deep, x.Both[1], x.Next = part, part, part, x
					x.By = map[string][]loop{"a": part}
					s.Bool(json.Unmarshal([]byte(text), x) == nil)
					shape(s, list, 2)

					// Two lists that contain each other.
					other := many(2)
					list = many(size)
					x = &list[at]
					other[0].Kids, other[1].Kids, x.Kids = list, list[:length], other[:length%2+1]
					s.Bool(json.Unmarshal([]byte(text), x) == nil)
					shape(s, list, 2)
					shape(s, other, 1)
				}
			}
		}
	}
}

func many(n int) []loop {
	list := make([]loop, n)
	for i := range list {
		list[i].N = 10 * (i + 1)
	}
	return list
}

// shape notes what is in a list, some levels deep.
func shape(s *conform.State, list []loop, deep int) {
	s.Int(len(list))
	if deep == 0 {
		return
	}
	for i := range list {
		x := &list[i]
		s.Int(x.N, len(x.By))
		shape(s, x.Kids, deep-1)
		shape(s, x.In.Deep, deep-1)
		shape(s, x.Both[0], deep-1)
		shape(s, x.Both[1], deep-1)
		shape(s, x.By["a"], deep-1)
		if x.Next != nil {
			shape(s, x.Next.Kids, 0)
		}
	}
}
