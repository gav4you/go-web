package careful

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/internal/conform/spare"
	"github.com/gav4you/go-web/platform/web"
)

// This file is about statements that stop in the middle. What they have done until then
// shows when somebody recovers.

type address struct{ street, town string }

type person struct {
	name string
	age  int
	home address
}

// find returns what it has found until something is missing: Go fills a result field by
// field.
func find(names []string, ages []int, i, j int) (p person, n int, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("%v, after %+v and %d", x, p, n)
		}
	}()
	return person{name: names[i], age: ages[j], home: address{"Main Street", names[j]}}, len(names[j]), nil
}

// both does the same for results without names, and for two of them.
func both(names []string, i, j int) ([2]address, address) {
	defer func() { recover() }()
	return [2]address{{names[0], "A"}, {"B", names[i]}}, address{town: names[j], street: "C"}
}

// lost is what row has to say.
type lost struct{ at int }

func (l *lost) Error() string { return "nobody has the number " + strconv.Itoa(l.at) }

// row has results behind the struct that go into interfaces. They are worked out before it.
func row(names []string, i int) (person, any, error) {
	defer func() { recover() }()
	return person{name: names[i], age: 7}, address{town: names[0]}, &lost{i}
}

// renamed reads a name for its second result before the third one changes it.
func renamed(names []string, i int) (person, any, int) {
	defer func() { recover() }()
	return person{name: names[i], age: 7}, address{town: names[0]}, shout(names)
}

func shout(names []string) int { names[0] += "!"; return len(names) }

func (l *log) number(n int) int     { l.word(strconv.Itoa(n)); return n }
func (l *log) word(s string) string { l.lines = append(l.lines, s); return s }

// money and place have methods that take a value, so there is nothing to call them with if
// a pointer is nil.
type money int

func (m money) say(n int) string { return fmt.Sprint(int(m), " for ", n) }

type place struct{ at conform.Point }

func (p place) say(n int) string { return fmt.Sprint(p.at.X, " and ", n) }

type nowhere struct{}

func (nowhere) say(n int) string { return fmt.Sprint("nowhere ", n) }

type sayer interface{ say(int) string }

// later calls the method of a T after something has changed. If T is a pointer, all calls
// see the change, also the one of f.
func later[T sayer](x T, change func()) (list []string) {
	f := x.say
	defer func() { list = append(list, f(4)) }()
	change()
	return []string{f(1), x.say(2), T.say(x, 3)}
}

// marked gives a value of a type that has the same name as the one in Halfway.
func marked() any {
	type mark struct{ n int }
	return mark{1}
}

// Halfway looks at what is done when a statement fails.
func Halfway(s *conform.State, b *web.Browser, e web.Event) {
	l := &log{}
	names := []string{"Ada", "Bo"}
	for _, at := range [][2]int{{0, 0}, {0, 5}, {5, 0}, {1, 2}, {5, 6}} {
		p, n, err := find(names, []int{36, 41, 7}, at[0], at[1])
		s.Text(fmt.Sprintf("%+v %d %v", p, n, err))
		x, y := both(names, at[0], at[1])
		s.Text(fmt.Sprintf("%+v %+v", x, y))
		who, where, why := row(names, at[0])
		s.Text(fmt.Sprintf("%+v %+v %v", who, where, why))
		who, where, n = renamed(slices.Clone(names), at[0])
		s.Text(fmt.Sprintf("%+v %+v %d", who, where, n))
	}

	var none *person
	people := []person{{name: "Cy"}}
	var table map[string]int
	var any any = "text"
	list, other, zero := []int{1, 2, 3}, []int{4, 5}, len(table)
	for i, f := range []func(){
		func() { list[l.number(0)] = list[l.number(5)] + l.number(1) },
		func() { list[0], list[1] = list[l.number(1)], l.number(7)/zero },
		func() { list[l.number(4)], none.age = l.number(1), l.number(2) },
		func() { list[l.number(1)], other[l.number(6)] = l.number(8), l.number(9) },
		func() { none.age = l.number(3) },
		func() { none.home.town += l.word("a") },
		func() { table[l.word("k")] = l.number(4) },
		func() { table[l.word("k")] += list[l.number(4)] },
		func() { list = append(list, list[l.number(8)], l.number(1)) },
		func() { s.Int(list[l.number(9)] + l.number(2)) },
		func() { s.Bool(list[zero+7] > 0 && l.number(1) > 0) },
		func() { s.Int(len([]int{list[zero+6], l.number(5)})) },
		func() { list[l.number(6)] = any.(int) },
		func() { list[2], list = l.number(5), list[l.number(3):l.number(2)] },
		func() {
			for list[l.number(1)] = range list[:l.number(9)] {
				s.Int(1)
			}
		},
		func() {
			var i int
			for i, list[i+2] = range other { // the second one goes to where i was before
				l.add("round %d", i)
			}
		},
		func() { s.Text(people[l.number(3)].name + strings.Repeat(l.word("b"), zero-1)) },
		func() { s.Bool(errors.Is([]error{nil}[zero+1], errors.New(l.word("c")))) },
		func() { s.Text(fmt.Sprint(people[zero+4].age, l.number(1), none.name)) },
		func() { defer l.add("never %d %d", list[l.number(7)], l.number(1)); l.add("not here") },
		func() {
			switch l.number(1) {
			case 1 / zero, l.number(2):
			}
		},
	} {
		s.Text(fmt.Sprint(i, " ", safely("statement", f), " ", list, other, len(table)))
	}

	amount, point := money(1), &place{conform.Point{X: 2}}
	for _, x := range []sayer{amount, point, (*money)(nil), (*place)(nil), (*nowhere)(nil), nil} {
		s.Text(fmt.Sprint(safely("say", func() { s.Text(x.say(l.number(1))) })))
	}
	s.Text(later(amount, func() { amount++ })...)
	s.Text(later(&amount, func() { amount++ })...)
	s.Text(later(point, func() { point.at.X++ })...)
	s.Text(later(*point, func() { point.at.X++ })...)
	for _, f := range []func() []string{
		func() []string { return later((*money)(nil), func() { l.add("changed") }) },
		func() []string { return later((*place)(nil), func() { l.add("changed") }) },
		func() []string { return later((*nowhere)(nil), func() { l.add("changed") }) },
		func() []string { return []string{(*nowhere).say(nil, list[l.number(5)])} },
		func() []string { return []string{(*nowhere).say(nil, l.number(5))} },
	} {
		s.Text(fmt.Sprint(safely("later", func() { s.Text(f()...) })))
	}

	type mark struct{ n int }
	s.Text(fmt.Sprint(safely("mark", func() { s.Int(marked().(mark).n) })))
	// So can types without a name: the hidden field of each belongs to its package.
	hidden, listed, both := spare.Hidden()
	s.Text(
		fmt.Sprint(safely("hidden", func() { s.Int(hidden.(struct{ n int }).n) })),
		fmt.Sprint(safely("listed", func() { s.Int(len(listed.([]struct{ n int }))) })),
		fmt.Sprint(safely("with a method", func() {
			s.Int(both.(struct {
				error
				n int
			}).n)
		})),
		fmt.Sprint(safely("another field", func() { s.Int(hidden.(struct{ m int }).m) })),
	)
	_, same := hidden.(struct{ n int })
	s.Bool(same)
	s.Text(slices.Clone(l.lines)...)
}
