package faces

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

type corner struct {
	At   conform.Point
	Name string
	_    int
	of   any
}

type celsius float64

type (
	line  [2]conform.Point
	named interface{ Error() string }
	label string
	edge  int
)

func (a edge) Area() int  { return int(a * a) }
func (edge) Name() string { return "square" }

// Keys uses maps with keys that JavaScript can't find by itself: structs, arrays, numbers with a
// fraction and all that an interface can hold.
func Keys(s *conform.State, b *web.Browser, e web.Event) {
	points := map[conform.Point]string{{X: 1, Y: 2}: "a", {X: 3, Y: 4}: "b", {}: "zero"}
	p := conform.Point{X: 1, Y: 2}
	points[p] += "c"
	p.X = 3
	points[p] = "new" // the key in the map is a copy
	p.Y = 4
	delete(points, p)
	for k, v := range points {
		k.X += 100
		s.Count += k.X * len(v)
	}
	_, found := points[p]
	s.Bool(found)
	s.Int(len(points), s.Count)
	s.Text(points[conform.Point{X: 1, Y: 2}], points[conform.Point{X: 3, Y: 2}], points[conform.Point{}])
	s.Keyed.Points = points

	zero, nan := 0.0, math.NaN()
	reals := map[float64]int{0.5: 1, -0.5: 2, zero: 3, math.Inf(1): 4}
	reals[-zero]++ // the same entry, and its key is -0 from now on
	for k := range reals {
		if k == 0 {
			s.Bool(math.Signbit(k))
		}
	}
	reals[nan], reals[nan] = 5, 6
	reals[nan]++
	delete(reals, nan)
	_, found = reals[nan]
	s.Bool(found)
	s.Int(len(reals), reals[0], reals[nan], reals[math.Inf(1)])
	s.Keyed.Reals = maps.Clone(reals)
	clear(reals)
	s.Int(len(reals), len(s.Keyed.Reals))

	// Go makes an entry before it looks into the list, and that is one entry, also with NaN.
	list := []int{7, 8}
	reals[nan], s.Count = list[0], 1
	reals[nan], reals[0.5] = reals[0.5], list[1]
	reals[nan], reals[nan] = list[0], list[1]
	s.Int(len(reals))
	// The place on the left is the one that p leads to before p changes.
	p, points[p] = conform.Point{X: 9}, "left"
	p.Y, points[p] = 8, "nine"
	q := &p
	*q, points[*q] = conform.Point{}, "eight"
	s.Text(points[conform.Point{X: 3, Y: 4}], points[conform.Point{X: 9}], points[conform.Point{X: 9, Y: 8}], points[p])
	p = conform.Point{X: 3, Y: 4}

	degrees := map[celsius]string{0.1: "a"}
	small := map[float32]string{0.1: "b"}
	tenth := 0.1
	s.Text(degrees[celsius(tenth)], small[float32(tenth)])

	rows := map[[2]string][]int{{"a", "b,c"}: {1}, {"a,b", "c"}: {2}}
	at := [2]string{"a", "b,c"}
	rows[at] = append(rows[at], 7, 8)
	at[0], at[1] = "a,b", "c"
	rows[at][0] = 9
	s.Text(fmt.Sprint(rows))
	s.Keyed.Rows = rows

	lines := map[line]int{{{X: 1, Y: 2}, {X: 3, Y: 4}}: 1}
	lines[line{{X: 1, Y: 2}, {X: 3, Y: 4}}] *= 5
	lines[line{{X: 1, Y: 2}, {X: 3, Y: 5}}] -= 2
	s.Text(fmt.Sprint(lines))

	corners := map[corner]int{{Name: "x", of: 1}: 1, {Name: "x", of: 1.0}: 2, {Name: "x", of: p}: 3}
	corners[corner{Name: "x", of: conform.Point{X: 3, Y: 4}}]++
	s.Int(len(corners), corners[corner{Name: "x", of: 1}], corners[corner{Name: "x", of: p}], corners[corner{Name: "x"}])

	failed := errors.New("failed")
	one := 1
	all := map[any]string{1: "int", int8(1): "int8", 1.0: "float64", "1": "text", label("1"): "name", true: "bool", nil: "nil", p: "point", &one: "pointer", failed: "error", [1]int{1}: "array", 'a': "letter"}
	all[1.0] += "!"
	delete(all, int8(1))
	delete(all, &one)
	delete(all, failed)
	s.Int(len(all))
	s.Text(all[1], all[int8(1)], all[1.0], all["1"], all[label("1")], all[nil], all[conform.Point{X: 3, Y: 4}], all[[1]int{1}], all['a'], all[int32(97)], all[false])
	s.Keyed.Any = all

	// The same key twice, once as a constant. Go puts that one in first, unless something in the entry becomes an interface.
	five := len("12345")
	s.Int(map[any]int{five: 1, 5: 2}[five], map[int]int{five: 1, 5: 2}[five], map[int]any{five: 1, 5: 2}[five].(int))
	s.Int(map[corner]int{{of: five}: 1, {of: 5}: 2}[corner{of: 5}], map[[1]int]int{{five}: 1, {5}: 2}[[1]int{5}])

	// The map comes from a function that changes what it reads.
	place := []conform.Point{{X: 1}}
	name, there := func() map[any]string {
		place[0].X = 3*place[0].X + len(all)
		return all
	}()[any(1)]
	s.Text(name, fmt.Sprint(there, place))

	words := map[named]int{failed: 1, errors.New("failed"): 2, nil: 3}
	words[failed] += 5
	s.Int(len(words), words[failed], words[nil])

	shapes := map[conform.Shape]int{edge(2): 1, edge(3): 2}
	shapes[edge(2)]++
	for _, k := range slices.SortedFunc(maps.Keys(shapes), func(x, y conform.Shape) int { return x.Area() - y.Area() }) {
		s.Int(k.Area(), shapes[k])
	}
	s.Keyed.Shapes = shapes

	// Without a value, a key has another type than the value next to it.
	s.Text(fmt.Sprintf("%#v %#v %#v", map[any]int{nil: 1}, map[any]error{nil: nil}, map[named]any{nil: 2, failed: nil}[failed]))
	s.Text(fmt.Sprintf("%#v %#v", map[named]any{nil: nil}, []map[conform.Shape][]any{{nil: {nil, 1}}}))

	// A key that can't be compared stops all that is done with it.
	wrong := any([]int{1})
	for i, do := range []func(){
		func() { all[wrong] = "x" },
		func() { _ = all[wrong] },
		func() { delete(all, wrong) },
		func() { _ = map[any]int{}[wrong] },
		func() {
			var none map[any]int
			_, _ = none[wrong]
		},
		func() {
			var none map[any]int
			none[wrong]++
		},
		func() { _ = corners[corner{of: wrong}] },
		func() { corners[corner{of: map[string]int{}}]++ },
	} {
		func() {
			defer func() { s.Text(fmt.Sprint(i, " ", recover())) }()
			do()
		}()
	}
}
