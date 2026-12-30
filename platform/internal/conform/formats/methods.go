package formats

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// Methods that change what is being printed. Go evaluates and copies everything that a
// line prints before it calls the first of them.

type noisy struct{ n int }

func (x noisy) String() string {
	calls++
	one.n += 10
	both.B.n += 100
	many[1].n += 1000
	return fmt.Sprint("noisy", x.n)
}

type worse struct{ n int }

func (e *worse) Error() string {
	calls++
	e.n++
	return fmt.Sprint("worse", e.n)
}

var (
	calls = 0
	one   = noisy{1}
	both  = struct{ A, B noisy }{noisy{1}, noisy{2}}
	many  = [3]noisy{{1}, {2}, {3}}
	some  = ""
)

// Changes prints values whose methods change them.
func Changes(s *conform.State, b *web.Browser, e web.Event) {
	s.Text(fmt.Sprint(noisy{}, calls))
	s.Text(fmt.Sprintf("%v %d", noisy{}, calls))
	s.Text(fmt.Sprintf("%v %d", []noisy{{}}, calls))
	s.Text(fmt.Sprintf("%v %d", any(noisy{}), calls))
	s.Text(fmt.Sprintf("%d %v %v", calls, noisy{}, calls))
	s.Text(fmt.Sprintln(noisy{}, calls, noisy{}, calls))
	s.Text(fmt.Errorf("%v %d", noisy{}, calls).Error())
	s.Text(fmt.Sprintf("%5v %5d", noisy{}, calls))
	s.Text(fmt.Sprintf(some+"%v %d", noisy{}, calls))
	s.Text(fmt.Sprint(one))
	s.Text(fmt.Sprint(one, one))
	s.Text(fmt.Sprint(both))
	s.Text(fmt.Sprintf("%+v", both))
	s.Text(fmt.Sprint(many))
	s.Text(fmt.Sprint(&both))
	p := &one
	s.Text(fmt.Sprint(*p, p.n))
	s.Text(fmt.Sprintf("%6v|%6d", *p, p.n))
	q := &calls
	s.Text(fmt.Sprintf("%v %v", *p, *q))
	err := &worse{}
	s.Text(fmt.Sprint(err, err.n))
	s.Text(fmt.Sprint(err, *err))
	s.Text(fmt.Errorf("%w %d", err, err.n).Error())
	x := any(both)
	s.Text(fmt.Sprint(x, x))
	s.Int(calls, one.n, both.B.n, many[1].n)

	// The verb w can have a width and flags, too.
	gone := errors.New("gone")
	var none error
	s.Text(fmt.Errorf("%5w|", gone).Error())
	s.Text(fmt.Errorf("%-5w|", gone).Error())
	s.Text(fmt.Errorf("%+w|", gone).Error())
	s.Text(fmt.Errorf("%.1w|", &tooLate{monday}).Error())
	s.Text(fmt.Errorf("%#w|", keyError("a")).Error())
	s.Text(fmt.Errorf("%5w|", none).Error())
	s.Bool(errors.Is(fmt.Errorf("%5w|", gone), gone), errors.Unwrap(fmt.Errorf("%+w|", gone)) == gone)
}

// editor is a value whose method changes what stands around it.
type editor struct{ edit func() }

func (e *editor) String() string { e.edit(); return "edited" }

type line struct {
	By *editor
	N  int
	L  []int
}

// Turns prints lists and structs whose later parts change while the first one is printed.
// Go looks at each part when its turn comes, but copies a struct, an array and the order
// of a map before.
func Turns(s *conform.State, b *web.Browser, e web.Event) {
	show := func(x any) {
		s.Text(fmt.Sprint(x), fmt.Sprintf("%v", x), fmt.Sprintf("%+v", x))
	}
	var list []line
	edit := &editor{func() { list[0].N, list[0].L, list[1].N = 7, []int{8}, list[1].N+1 }}
	list = []line{{edit, 1, nil}, {nil, 2, nil}}
	show(list)
	s.Text(fmt.Sprintf("%v %d", list, list[1].N))

	p := &line{N: 1}
	p.By = &editor{func() { p.N, p.L = p.N+1, append(p.L, 8) }}
	show(p)
	show(*p)
	show([]any{*p, p.N, *p})

	var row [2]line
	row = [2]line{{&editor{func() { row[0].N, row[1].N = 7, row[1].N+1 }}, 1, nil}, {nil, 2, nil}}
	show(row)
	show(&row)
	show(row[:])

	m := map[string]line{}
	m["a"] = line{&editor{func() { m["a"], m["b"] = line{nil, 5, nil}, line{nil, 6, nil} }}, 1, nil}
	m["b"] = line{nil, 2, nil}
	s.Text(fmt.Sprint(m), fmt.Sprint(m))
	many := map[string][]line{"a": {{nil, 1, nil}}, "b": {{nil, 2, nil}}}
	many["a"][0].By = &editor{func() { many["a"][0].N, many["b"][0].N = 5, many["b"][0].N+1 }}
	show(many)

	var in struct {
		L []line
		P *line
		N int
	}
	in.L = []line{{&editor{func() { in.L[0].N, in.L[1].N, in.N = 5, 6, in.N+1 }}, 1, nil}, {nil, 2, nil}}
	show(in)
	show(&in)

	var things []any
	things = []any{&editor{func() { things[1], things[2] = 7, "x" }}, 1, 2}
	show(things)
	things[1], things[2] = 1, 2
	s.Text(fmt.Sprint(things...), fmt.Sprintln(things...))
	things = []any{&editor{func() { things = append(things[:1], 4, 5, 6) }}, 1, 2}
	show(things)
}

type keyError string

func (k keyError) Error() string { return "no key " + string(k) }

// Methods that fail. Go prints why, and goes on.

type (
	stars   int
	share   int
	table   map[string]int
	length  int
	most    int
	shifted int
	asked   func() string
	around  struct{ err error }
	failed  int
	number  int
	text    int
	wrong   int
	missing int
	nothing int
	uneven  int
	element int
	part    int
	parts   int
)

func (n stars) String() string   { return "<" + strings.Repeat("*", int(n)) + ">" }
func (n share) String() string   { return strconv.Itoa(7 / int(n)) }
func (m table) String() string   { m["a"] = 1; return "table" }
func (n length) String() string  { return fmt.Sprint(len(make([]int, n))) }
func (n most) String() string    { return fmt.Sprint(len(make([]int, 1, n))) }
func (n shifted) String() string { return fmt.Sprint(1 << n) }
func (f asked) String() string   { return f() }
func (e around) Error() string   { return "around " + e.err.Error() }
func (n failed) String() string  { panic(errors.New("own " + strconv.Itoa(int(n)))) }
func (n number) String() string  { panic(n + 1) }
func (n text) String() string    { panic(fmt.Sprint("text ", int(n))) }
func (n wrong) String() string   { var a any = "t"; return strconv.Itoa(a.(int)) }
func (n missing) String() string { var a any; return a.(string) }
func (n nothing) String() string { var s fmt.Stringer; return s.String() }
func (n uneven) String() string {
	a, b := any([]int{1}), any([]int{1})
	return strconv.FormatBool(a == b)
}
func (n element) String() string { l := []int{4}; return strconv.Itoa(l[n]) }
func (n part) String() string    { return "abc"[n:] }
func (n parts) String() string {
	return fmt.Sprint([]int{4, 5}[:n], [3]int{1, 2, 3}, [2]int([]int{4, 5}[n:]))
}

// Fails prints values whose methods fail.
func Fails(s *conform.State, b *web.Browser, e web.Event) {
	for _, x := range []any{
		stars(2), stars(-1), share(0), table(nil), length(-1), most(0), shifted(-1), asked(nil), around{nil},
		failed(4), text(5), wrong(5), missing(5), nothing(5), uneven(5), element(0), element(-1), element(5),
		part(-1), part(3), part(5), parts(-1), parts(0), parts(1), parts(5), (*counter)(nil), (*noisy)(nil),
	} {
		s.Text(fmt.Sprint(x), fmt.Sprintf("%v|%s", x, x))
	}
	s.Text(fmt.Sprintf("%d %s %v %q", stars(-1), stars(-1), stars(-1), stars(-1)))
	s.Text(fmt.Sprintf("%d", share(0)))
	s.Text(fmt.Sprint([]stars{1, -1}))
	s.Text(fmt.Sprint(map[string]share{"a": 0, "b": 7}))

	n := 1 << 60
	s.Text(strings.Repeat("", n), strings.Repeat("ab", n>>59), strings.Repeat("", 1<<40), strings.Repeat("ab", 0))
	s.Int(n)
}
