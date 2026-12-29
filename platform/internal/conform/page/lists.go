package page

import (
	"encoding/json"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// A pointer into a list stays with its place there, whatever is put into it.
type slot struct {
	N    int
	Tags []string
	In   conform.Point
	Row  [2]conform.Point
}

func slots(n ...int) []slot {
	var list []slot
	for _, n := range n {
		list = append(list, slot{N: n, In: conform.Point{X: n}, Row: [2]conform.Point{{Y: n}, {Y: -n}}})
	}
	return list
}

func numbersOf(list []slot) []int {
	var all []int
	for _, c := range list {
		all = append(all, c.N, c.In.X, c.Row[0].Y, c.Row[1].Y)
	}
	return all
}

func lists(s *conform.State, b *web.Browser, e web.Event) {
	// Taking an element out.
	list := slots(1, 2, 3, 4)
	p, in, row := &list[1], &list[1].In, &list[1].Row[1]
	list = append(list[:1], list[2:]...)
	s.Int(p.N, in.X, row.Y, len(list))
	p.N, in.X, row.Y = 9, 8, 7
	s.Int(numbersOf(list)...)

	// Putting one in, which moves the others up.
	list = slots(1, 2, 3)
	p, in, row = &list[1], &list[1].In, &list[2].Row[0]
	list = append(list[:1], append([]slot{{N: 5}}, list[1:2]...)...)
	s.Int(p.N, in.X, row.Y)
	list = append(list, slot{N: 6}, slot{N: 7})
	p, in, row = &list[2], &list[3].In, &list[4].Row[1]
	copy(list[2:], list[1:])
	list[1] = slot{N: 11}
	s.Int(p.N, in.X, row.Y)
	p.N, in.X, row.Y = 20, 21, 22
	s.Int(numbersOf(list)...)
	copy(list, list[2:])
	s.Int(p.N, in.X, row.Y)
	s.Int(numbersOf(list)...)
	s.Int(copy(list, list), copy(list[1:], slots(30, 31)), p.N)
	s.Int(numbersOf(list)...)

	// Room that is there is used, and what stands there is changed.
	list = slots(1, 2, 3)
	p, last := &list[1], &list[2]
	short := append(list[:1], slot{N: 40, Tags: []string{"new"}})
	s.Int(p.N, len(p.Tags), last.N)
	short = append(short, *p, *last)
	s.Int(last.N, short[2].N, len(short))
	last.Tags[0] = "changed"
	s.Text(short[2].Tags[0], short[1].Tags[0], list[1].Tags[0])
	// Without room the elements move, and the pointers stay behind.
	short = append(short, short...)
	p.N, last.N = 50, 51
	s.Int(numbersOf(list)...)
	s.Int(numbersOf(short)...)
	short[0].N, short[4].N = 60, 61
	s.Int(numbersOf(list)...)
	s.Int(numbersOf(short)...)

	// Lists of arrays, and of structs without a name.
	rows := [][2]conform.Point{{{X: 1}, {X: 2}}, {{X: 3}, {X: 4}}, {{X: 5}, {X: 6}}}
	q := &rows[1][1]
	rows = append(rows[:0], rows[1:]...)
	s.Int(q.X, len(rows))
	q.X = 12
	copy(rows[1:], rows)
	s.Int(rows[0][0].X, rows[0][1].X, rows[1][0].X, rows[1][1].X, q.X)
	open := []struct{ N int }{{1}, {2}, {3}}
	r := &open[0]
	copy(open, open[1:])
	r.N *= 10
	s.Int(open[0].N, open[1].N, open[2].N)
	plain := [][2]int{{1, 2}, {3, 4}, {5, 6}}
	kept := plain[1]
	plain = append(plain[:1], plain[2:]...)
	plain[1][0]++
	s.Int(kept[0], kept[1], plain[1][0], plain[1][1])

	// Clearing a list leaves its elements where they are.
	list = slots(4, 5, 6)
	p, row = &list[1], &list[1].Row[0]
	row.X = 9
	clear(list[1:])
	s.Int(list[0].N, list[1].N, p.N, row.X, len(list))
	p.N, row.X = 70, 71
	s.Int(numbersOf(list)...)
	clear(plain)
	s.Int(plain[0][0], len(plain))

	// Lists that hold pointers move the pointers.
	many := []*slot{{N: 1}, {N: 2}, {N: 3}}
	second := many[1]
	many = append(many[:1], many[2:]...)
	second.N = 70
	s.Int(many[0].N, many[1].N, many[:2][1].N, second.N, len(many))

	// A list inside of what is moved is shared.
	list = slots(1, 2)
	list[0].Tags = []string{"a", "b"}
	copy(list[1:], list)
	list[1].Tags[0] = "c"
	s.Text(list[0].Tags...)
	p, row = &list[0], &list[1].Row[0]
	into := struct{ List []slot }{list}
	if err := json.Unmarshal([]byte(`{"List":[{"N":80,"In":{"Y":81}},{"Row":[{"X":82}]},{"N":83}]}`), &into); err != nil {
		s.Text(err.Error())
	}
	s.Int(numbersOf(into.List)...)
	s.Int(p.N, row.X)
	if err := json.Unmarshal([]byte(`{"List":[{"N":90},{"Row":[{"X":92}]}]}`), &into); err != nil {
		s.Text(err.Error())
	}
	s.Int(p.N, row.X, len(into.List), into.List[0].N, into.List[1].Row[0].X)

	// Lists that are part of other values.
	var h struct {
		List []slot
		By   map[string][]slot
	}
	h.List = slots(1, 2, 3)
	h.By = map[string][]slot{"x": h.List[:2]}
	p = &h.By["x"][1]
	h.List = append(h.List[:1], h.List[2])
	s.Int(p.N, h.By["x"][1].N)
	h.By["x"] = append(h.By["x"][:0], h.By["x"][1])
	s.Int(numbersOf(h.List)...)
	s.Int(h.By["x"][0].N, p.N)

	growing(s)
}

// spread adds an entry for every one there is.
func spread(m map[string]int, k string, v int) { m[strings.ToUpper(k)] = v }

type shelf struct{ Books map[string]int }

func (s *shelf) rename(from, to string) {
	s.Books[to] = s.Books[from]
	delete(s.Books, from)
}

// growing changes maps while a loop goes over them. Go may pass by a new entry
// or not, so the results here are those that don't depend on it.
func growing(s *conform.State) {
	total := func(m map[string]int) {
		n := 0
		for k, v := range m {
			n += len(k)*1000 + v
		}
		s.Int(len(m), n)
	}
	m := map[string]int{"a": 1, "bb": 2, "ccc": 3}
	for k, v := range m {
		delete(m, k)
		m[strings.ToUpper(k)] = v
	}
	total(m)
	s.Int(m["A"], m["BB"], m["CCC"])
	for k, v := range m {
		delete(m, k)
		spread(m, "x"+strings.ReplaceAll(k, "X", ""), v)
	}
	s.Int(len(m))
	add := func(k string) { m[k]++ }
	for k := range m {
		add(k)
		add("again")
	}
	s.Bool(m["again"] >= 3)
	sh := &shelf{map[string]int{"one": 1, "two": 2}}
	for k := range sh.Books {
		if !strings.HasSuffix(k, "!") {
			sh.rename(k, k+"!")
		}
	}
	total(sh.Books)
	for k := range sh.Books {
		if err := json.Unmarshal([]byte(`{"Books":{"`+k+`?":4}}`), sh); err != nil {
			s.Text(err.Error())
		}
	}
	s.Int(sh.Books["one!?"], sh.Books["two!?"])
	seen := map[int]bool{1: true, 2: true, 3: true}
	for n := range seen {
		seen[n%3+1] = false // there already
		seen[-n] = true
		delete(seen, -n)
	}
	s.Int(len(seen))

	// What is gone is not passed any more, and what changed is new.
	left := map[int]int{1: 5, 2: 5, 3: 5, 4: 5}
	passes, sum := 0, 0
	for k, v := range left {
		passes++
		sum += v
		for j := range left {
			if j != k {
				delete(left, j)
			}
		}
	}
	s.Int(passes, sum, len(left))
	left = map[int]int{1: 5, 2: 5, 3: 5}
	sum = 0
	for _, v := range left {
		sum += v
		for j := range left {
			left[j] = 1
		}
	}
	s.Int(sum)
	for range left {
		clear(left)
	}
	s.Int(len(left))
	var none map[int]int
	for k := range none {
		none[k+1] = 1
	}
	s.Int(len(none))
}
