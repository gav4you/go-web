package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ways are lines in which a call changes what stands beside it, written by hand. e is a Way, and
// take, give, hold and copied note what they get.
var ways = strings.Split(strings.TrimSpace(`
e.Count = e.Count + wayNext(e)
e.Count += wayNext(e)
e.List = []int{e.Count, wayNext(e)}
note(e.Count, wayNext(e) > 0)
x, y := e.Point, e.Point.Move(); s.All(x, y)
e.Next.Count = wayReplace(e)
x := e.Point; add := func() int { x.X++; return x.X }; s.B(x.X == add())
e.List[0], e.Count = e.Count, wayNext(e)
watch := []func(*Way) int{wayNext}; e.List = append(e.List, e.Count, watch[0](e))
e.List = []int{e.Count, twice(1)}
e.List = []int{e.Count, wayApply(1, twice)}
e.List = []int{e.Count, wayApply("a", (*Way).add(e, "text"))}
for e.List[e.Count], e.List[wayNext(e)&3] = range e.List[:2] {}
each := func(yield func(int, int) bool) { e.Count++; yield(1, 2) }; e.List = []int{e.Count, wayTotal(each)}
sum := 0; for i := range func(yield func(int) bool) { e.List = append(e.List, sum, wayText(yield(1))) } { sum += i }
sum := 0; var again func(int) int; again = func(n int) int { if n > 0 { for i := range func(yield func(int) bool) { yield(n - 1) } { sum += again(i) } }; return 1 }; again(3); s.I(sum)
names := []func(string) string{strings.ToUpper}; e.List = []int{e.Count, len(names[0]("a")), wayApply(1.5, func(x float64) int { return int(x) })}
n := wayNext(e); e.Count = e.Count + n
e.Count = wayNext(e) + e.Count
z := e.Point.Sum() + wayNext(e); local := WayPoint{X: z}; e.List = append(e.List, local.X, wayNext(e), local.Sum(), len(e.List))
if e.Count > 0 && wayNext(e) > 0 { e.Map["x"] = wayNext(e) }
for e.List[e.Count], e.List[wayNext(e)&3] = range each {}
take((e.Count), wayNext(e))
take(-e.Count, wayNext(e))
take(int(float64(e.Count)), wayNext(e))
take(min(e.Count, 1), wayNext(e))
take(max(e.Count, 1), wayNext(e))
take(len(e.List), wayMore(e))
take(len(e.Map), wayMore(e))
take(e.List[e.Count:][0], wayNext(e))
take(e.List[:e.Count][0], wayNext(e))
take(i.X, i.Set(5))
give(i.Get, i.Set(5))
hold(&WayPoint{X: e.Count}, wayNext(e))
hold(&e.Next.Point, wayReplace(e))
hold(&WayPoint{Y: e.Count}, wayNext(e))
copied(WayPoint{e.Count, 1}, wayNext(e))
copied((*e.Next).Point, wayReplace(e))
copied([]WayPoint{{X: e.Count}}[0], wayNext(e))
take(e.List[e.Count], wayNext(e))
take([2]int{e.Count}[0], wayNext(e))
set := func(n int) int { i.X = n; return n }; take(i.X, set(1))
w := &WayWrap{&e.Point}; take(w.X, wayRewrap(w))
take(int(real(complex(float64(e.Count), 2))), wayNext(e))
z := 1 + 2i; take(int(real(z)), wayWave(&z))
z := 1 + 2i; take(int(real(z+1)), wayWave(&z))
z := 1 + 2i; s.All(z, wayWave(&z))
z := 1 + 2i; s.All(z*2, wayWave(&z))
z := 1 + 2i; s.All(z/(1+1i), wayWave(&z))
z := 1 + 2i; s.All(-z, imag(z), wayWave(&z))
z := 1 + 2i; z += complex(float64(wayWave(&z)), 0); s.All(z)
z := 1 + 2i; z = z/2i + complex(0, float64(wayWave(&z))); s.All(z)
z := 1 + 2i; z = z * complex(0, float64(wayWave(&z))) * z; s.All(z)
z := 1 + 2i; s.All(z == 1+2i, wayWave(&z), z != 5+5i)
z := 1 + 2i; s.All(complex(imag(z), real(z)), wayWave(&z))
f := 1.5; s.All(complex(f, float64(wayHalf(&f))))
f := 1.5; s.All(complex(f+1, float64(wayHalf(&f))), complex(float64(wayHalf(&f)), f))
f := 1.5; s.All(real(complex(f, 1)), imag(complex(1, -f)), wayHalf(&f))
f := 1.5; z := complex(f, 0) + complex(0, float64(wayHalf(&f))) + complex(f, f); s.All(z)
z := []complex64{1i, 2}; s.All(z[0], len(z), wayWaves(z), z[0])
z := []complex64{1i, 2}; z[0], z[1] = z[1], complex(float32(wayWaves(z)), real(z[0])); s.All(z)
z := []complex64{1i, 2}; z[1] /= z[0] + complex(float32(wayWaves(z)), 0); s.All(z)
z := map[string]complex128{"a": 1i}; z["a"] *= complex(float64(e.Count), float64(wayNext(e))); s.All(z["a"])
z := map[complex128]int{1i: 1}; w := 1i; z[w] += wayWave(&w); s.All(z[1i], z[w], len(z))
z := [2]complex128{1i}; s.All(z == [2]complex128{1i}, wayWave(&z[0]))
z := struct { A complex64; B int }{1i, 2}; w := z; s.All(z == w, wayWaves([]complex64{z.A}), real(z.A)); w.A++; s.All(z == w)
switch z := 1i; z { case complex(0, float64(wayWave(&z))): s.I(1); case 5 + 5i: s.I(2); case 1i: s.I(3) }
first := 1; take(first, wayCall(func() int { first = 5; return 0 }))
first := 1; take(first, len(strings.FieldsFunc("a", func(r rune) bool { first = 5; return false })))
first := 1; take(first, wayWords(func(r rune) bool { first = 5; return false }))
var raw [4]byte; take(int(raw[0]), len(fmt.Append(raw[:0], 5)))
var raw [4]byte; take(int(raw[0]), len(fmt.Appendf(raw[:0], "%d", 5)))
var raw [4]byte; take(int(raw[0]), len(fmt.Appendln(raw[:0], 5)))
var raw [4]byte; take(int(raw[0]), len(fmt.Append(nil, 5)))
var raw [4]byte; take(int(raw[0]), len(strconv.AppendInt(raw[:0], 77, 10)))
var raw [4]byte; take(int(raw[0]), copy(raw[:], "abc"))
take(map[int]int{e.Count: 1}[5], wayNext(e))
take(map[int]int{e.Count: 1}[2], wayNext(e))
take(len([]*map[int]int{{e.Count: 1}}), wayNext(e))
take(e.List[:1:e.Count][0], wayNext(e))
take(len(e.List[1:2:e.Count+2]), cap(e.List[1:2:e.Count+2]), wayNext(e))
s.All(e.List[e.Count:2:wayNext(e)])
s.All(e.List[:e.Count:wayNext(e)])
s.All(e.List[:1:wayMore(e)])
o := []*map[int]int{{e.Count: wayNext(e)}}; s.All(*o[0])
wayBumps = 3; take(wayBumps, wayCall(wayBump))
wayBumps = 3; take(wayBumps, wayHanded(wayBump))
take(wayAt(e).X, e.Point.Move())
take(wayAll(e)[0], wayMore(e))
letters := []byte("ab"); take(len(string(letters)+"c"), wayPoke(letters))
letters := []byte("ab"); s.All(string(letters)+"c", wayPoke(letters))
q := &e.Point; give(q.Sum, q.Move())
q := &e.Point; take(q.Plus(q.Move()))
table := map[string]WayPoint{"a": {5, 6}}; take(table["a"].X, wayRemove(table))
table := map[string]WayPoint{"a": {5, 6}}; take(table["a"].X, wayWipe(table))
v := WayWrap{&e.Point}; swap := func() int { v.WayPoint = &WayPoint{8, 9}; return 1 }; take(v.X, swap())
v := WayWrap{&e.Point}; swap := func() int { v.WayPoint = &WayPoint{8, 9}; return 1 }; take(v.Plus(swap()))
var box struct{ In struct{ X int } }; take(box.In.X, wayReset(&box.In))
q := &e.Point; take(WayTwin(*q).X, q.Move())
count := &e.Count; take(*count, wayNext(e))
count := &e.Count; take(e.Count, waySet5(count))
half := 0.5; o := [][]any{{wayNext(e), half}, {wayNext(e), &half}}; s.All(o[0], o[1][0])
count := &e.Count; take(e.List[0], waySet5(count))
take(wayAll(e)[0], waySet5(&e.List[0]))
var steps WayNumber; take(int(steps), steps.set())
var watch WayClock; tick := WayTicker(&watch); take(int(watch.WayTicks), tick.tick())
var watch WayClock; take(watch.WayDial[0]+WayTurner(&watch).turn(), 1)
var watch WayClock; take(watch.X, any(&watch).(WayMover).Move())
var watch WayClock; tick := WayTicker(&watch); e.List[watch.WayTicks] = tick.tick()
var watch WayClock; tick := WayTicker(&watch); take(watch.still, tick.tick())
var row [3]int; take(row[0], waySet5(&row[1]))
var row [3]int; take(row[1], waySet5(&row[1]))
var row [3]int; rows := &row; take(rows[1], waySet5(&row[1]))
var row [3]int; part := row[:]; take(row[0], wayPoke2(part))
var row [3]int; rows, part := &row, row[:]; take(part[0], wayPoke3(rows))
sheet := &[2][2]int{{1, 2}, {3, 4}}; cell := &sheet[1][1]; take(*cell, wayWipe2(sheet))
name := "a"; pn := &name; take(len(*pn), wayRename(pn))
names := new([]string); take(len(*names), wayAddName(names))
q := &e.Point; pq := &q; take((*pq).X, wayRepoint(pq))
quiet := func() int { return len(e.List) }; take(e.Count, quiet())
loud := func() int { e.Count++; return 1 }; take(e.Count, loud())
quiet := func() int { return len(e.List) }; either := quiet; take(e.Count, either())
loud := func() int { e.Count++; return 1 }; var other func() int; other = func() int { return 2 }; other = loud; take(e.Count, other())
loud := func() int { e.Count++; return 1 }; other := func() int { return 2 }; hidden := &other; *hidden = loud; take(e.Count, other())
loud := func() int { e.Count++; return 1 }; func(given func() int, n int) { if given == nil { given = func() int { return 1 } }; take(e.Count, given()) }(loud, 1)
loud := func() int { e.Count++; return 1 }; var over func() int; for _, over = range []func() int{loud} {}; take(e.Count, over())
quiet, loud := func() int { return len(e.List) }, func() int { e.Count++; return 1 }; both := func() int { return quiet() + loud() }; take(e.Count, both())
take(e.Count, func() int { return 1 }())
set := func(n int) int { i.X = n; return n }; pf := &set; take((*pf)(1), wayRefunc(pf))
count := &e.Count; wayLoose = 2; take(wayLoose, waySet5(count))
var row [3]int; rows := &row; take(len(row), waySet5(&row[1]), len(rows))
count, names := &e.Count, new([]string); take(*count, wayAddName(names))
count := &e.Count; take(e.Map["a"], waySet5(count))
q := &e.Point; take(WayTwin(*q).X, wayNext(e))
take(wayMade(e).X, wayNext(e), wayPairs(e)[1], wayNext(e))
take(i.Set(5), i.X)
take(len("abc"), wayNext(e))
hold(&e.Point, wayNext(e))
give(i.Get, wayNext(e))
mine, q := WayPoint{X: 1}, &e.Point; take(mine.Plus(q.Move()), mine.X, q.Move())
s.I(wayCaught(4))
s.I(wayThrough(4))
o := map[WayPoint]int{}; e.Point.X, o[e.Point] = 9, 1; s.All(o)
o, p := map[WayPoint]int{}, &e.Point; p.X, o[*p] = 9, wayNext(e); s.All(o)
o, p := map[WayPoint]int{}, &e.Point; *p, o[*p] = WayPoint{}, wayNext(e); s.All(o)
o := map[WayPoint]int{}; e.Point, o[e.Point], o[*e.Next.at()] = WayPoint{1, 2}, e.Point.Y, 3; s.All(o)
o := map[WayPoint]int{}; e.Point.Y, o[e.Point] = wayTwo(e); s.All(o)
o, a := map[[2]int]int{}, [2]int{1, 2}; a[0], o[a] = 9, 1; s.All(o)
o, a := map[[2]int]int{}, [2]int{1, 2}; a, o[a] = [2]int{3, 4}, wayNext(e); s.All(o, a)
o, n := map[WayPoint]int{}, 1; var p *WayPoint; defer func() { s.All(n) }(); n, o[*p] = 3, wayNext(e); s.All(o)
o, n := map[any]int{}, 1; var p *WayPoint; defer func() { s.All(n) }(); n, o[*p] = 3, wayNext(e); s.All(o)
o := map[any]int{}; e.Point.X, o[e.Point] = 9, 1; s.All(o)
o := map[any]int{}; var k any = e.Point; k, o[k] = 9, 1; s.All(o, k)
o := map[any][]int{}; var k WayMover = &e.Point; o[k] = append(o[k], waySwap(&k)); s.All(len(o), o[k])
o := map[any][]int{}; k := 1; o[k] = append(o[k], waySet5(&k)); s.All(o)
o := map[WayPoint][]int{}; o[e.Point] = append(o[e.Point], e.Point.Move()); s.All(o)
o := map[WayPoint]int{}; for e.Point.X, o[e.Point] = range []int{3, 4} {}; s.All(o)
o := map[WayWrap][]int{}; k := WayWrap{&e.Point}; o[k] = append(o[k], wayRewrap(&k)); s.All(len(o), o[k])
w := WayWrap{&e.Point}; w.WayPoint, w.X = &WayPoint{}, 5; s.All(*w.WayPoint)
w := &WayWrap{&e.Point}; w.WayPoint, w.X, w.Y = &WayPoint{}, 5, wayNext(e); s.All(*w.WayPoint)
w := WayRoll{&WayWrap{&e.Point}}; w.WayWrap, w.X, w.WayPoint, w.Y = &WayWrap{&WayPoint{3, 4}}, 5, &WayPoint{}, wayNext(e); s.All(*w.WayPoint)
w := WayRoll{&WayWrap{&e.Point}}; w.WayPoint, w.X = &WayPoint{}, 5; w.X, w.WayWrap = 7, nil; s.All(w)
w := WayRoll{}; n := 1; defer func() { s.All(n) }(); n, w.X = 2, wayNext(e)
w := WayRoll{&WayWrap{&e.Point}}; for w.WayPoint, w.X = range map[*WayPoint]int{{5, 6}: 7} {}; s.All(*w.WayPoint)
w := WayRoll{&WayWrap{&e.Point}}; w.WayPoint, w.X = wayFresh(e); s.All(*w.WayPoint)
w := []WayRoll{{&WayWrap{&e.Point}}}; w[0].WayWrap, w[0].Y, w = nil, 5, nil; s.All(w)
o, list := map[float64]int{}, []int{7}; nan := wayNaN(); o[nan], e.Count = list[0], 1; o[nan], o[2] = o[2], o[nan]; s.All(len(o), o[2])
o, list := map[any]int{}, []int{7}; nan := any(wayNaN()); o[nan], o[nan] = list[0], wayNext(e); o[nan] += list[0]; s.All(len(o))
o, list := map[any][]int{}, []int{7}; var k any = list; o[k] = append(o[k], list[wayNext(e)])
o, list := map[any][]int{}, []int{7}; var k any = list; o[1] = append(o[k], list[wayNext(e)])
o, list := map[any]int{}, []int{7}; var k any = list; o[k] = list[wayNext(e)]
o, list := map[any]int{}, []int{7}; var k any = list; e.Count, o[k] = 8, list[wayNext(e)]
o, list := map[any]int{}, []int{7}; var k any = list; e.Count, o[k] = 8, wayNext(e); s.All(o)
o, n := map[int][]int{}, 1; o[n+1] = append(o[n+1], waySet5(&n)); s.All(o)
o, n := map[int][]int{2: {3}}, 1; o[n+1] = append(o[n-1], waySet5(&n)); s.All(o)
o, n := map[int][]int{2: {3}}, 1; o[n*2] = append(o[2*n], waySet5(&n)); s.All(o)
o, n := map[int][]int{}, 1; o[-n] = append(o[-n], waySet5(&n)); s.All(o)
o, n := map[int][]int{}, 1; o[^n] = append(o[-n], waySet5(&n)); s.All(o)
o, n := map[int8][]int{}, 1; o[int8(n)] = append(o[int8(n)], waySet5(&n)); s.All(o)
o, n := map[int][]int{}, 1; o[int(int8(n))] = append(o[int(int16(n))], waySet5(&n)); s.All(o)
o, n := map[float64][]int{}, 1; o[float64(n)/2] = append(o[float64(n)/2], waySet5(&n)); s.All(o)
o, x := map[float64][]int{}, 1.5; o[x+1] = append(o[x+1], wayHalf(&x)); s.All(o)
o, x := map[float64][]int{}, 1.5; o[x*2] = append(o[x+x], wayHalf(&x)); s.All(o)
o, t := map[string][]int{}, "a"; o[t+"b"] = append(o[t+"b"], wayRename(&t)); s.All(o)
o, t := map[string][]int{}, "a"; o[t] = append(o[t], wayRename(&t)); s.All(o)
o, t := map[string][]int{}, "ab"; o[t[:1]] = append(o[t[:1]], wayRename(&t)); s.All(o)
o, t := map[byte][]int{}, "ab"; o[t[1]] = append(o[t[1]], wayRename(&t)); s.All(o)
o, b := map[bool][]int{}, false; o[!b] = append(o[!b], wayTurn(&b)); s.All(o)
o, n := map[bool][]int{}, 1; o[n > 1] = append(o[n > 1], waySet5(&n)); s.All(o)
o := map[int][]int{}; o[e.Count+e.List[0]] = append(o[e.Count+e.List[0]], wayNext(e)); s.All(o)
o := map[int][]int{}; o[e.List[e.Count]] = append(o[e.List[e.Count]], wayNext(e)); s.All(o)
o := map[int][]int{}; o[e.Next.Count] = append(o[e.Next.Count], wayReplace(e)); s.All(o)
o := map[int][]int{}; o[e.Next.Point.X] = append(o[e.Next.Point.Y], wayReplace(e)); s.All(o)
o := map[int][]int{}; o[e.Point.X*2] = append(o[e.Point.X*2], e.Point.Move()); s.All(o)
o := map[int][]int{}; o[(*e).Count] = append(o[e.Count], wayNext(e)); s.All(o)
o := map[int][]int{}; o[(e.Count)] = append((o[e.Count]), wayNext(e)); s.All(o)
o := map[any][]int{}; o[e.Count+1] = append(o[e.Count+1], wayNext(e)); s.All(o)
o := map[any][]int{}; o[e.Count] = append(o[any(e.Count)], wayNext(e)); s.All(o)
o, n := map[int][]int{}, 1; o[n] = append(o[n], waySet5(&n), n); s.All(o)
o, n := map[int]string{}, 1; o[n+1] = o[n+1] + strconv.Itoa(waySet5(&n)); s.All(o)
o, n := map[int]int{}, 1; o[n+1] += waySet5(&n); s.All(o)
o, n := map[int]int{}, 1; o[n+1]++; o[n+waySet5(&n)]++; s.All(o)
take(e.Point.X, waySecond(&e.Point))
take(e.Point.X, wayTagged(&e.Point))
take(e.Point.Y, wayWhole(&e.Point))
x, y := e.Point, waySecond(&e.Point); s.All(x, y)
copied(e.Point, wayTagged(&e.Point))
q := (*WaySecond)(&e.Point); take(q.X, e.Point.Move())
q := (*WayTagged)(&e.Point); take(q.X, e.Point.Move(), q.X)
q := (*WayTagged)(&e.Point); take(q.Y, wayWhole((*WayPoint)(q)), e.Point.Y)
q := (*WayTagged)(&e.Point); copied(WayPoint(*q), waySecond(&e.Point))
list := []WayPoint{{1, 2}, {3, 4}}; take(list[1].X, waySecond(&list[1]))
list := []WayPoint{{1, 2}, {3, 4}}; copied(list[1], wayTagged(&list[1]))
list := [2]WayPoint{{1, 2}, {3, 4}}; take(list[1].X, wayWhole(&list[1]))
o := map[WayPoint]int{}; e.Point.X, o[e.Point] = waySecond(&e.Point), 1; s.All(o)
take(e.Count, (*WayNumber)(&e.Count).set())
take(e.List[0], (*WayNumber)(&e.List[0]).set())
row := [3]int{1, 2, 3}; take(row[1], wayRow(&row))
row := [3]int{1, 2, 3}; part := row[:]; take(part[1], wayRow(&row))
row := WayRow{1, 2, 3}; part := (*[3]int)(&row)[1:]; take(row[1], wayPoke2(part), row[1])
take(e.Point.X, (*WayTagged)(&e.Point).Jump(), e.Point.X)
var m WayMover = &e.Point; take((*WaySecond)(&e.Point).X, m.Move())
var m interface{ Jump() int } = (*WayTagged)(&e.Point); take(e.Point.X, m.Jump())
box := struct{ In struct{ X int "a:\"1\"" } }{}; take(box.In.X, wayReset((*struct{ X int })(&box.In)))
box := []struct{ X int "b:\"2\"" }{{1}}; take(box[0].X, wayFirst(([]struct{ X int })(box)))
box := map[string]*struct{ X int "b:\"2\"" }{"a": {1}}; take(box["a"].X, wayReset((map[string]*struct{ X int })(box)["a"]))
q := (*WayTagged)(&e.Point); s.All(any(q) == any(&e.Point), any((*WayPoint)(q)) == any(&e.Point), (*WayPoint)(q) == &e.Point)
var none *WayPoint; q := (*WayTagged)(none); s.All(q == nil, any(q) == nil); take(1, q.Jump())
`), "\n")

// besides are what these lines need.
const besides = `
type Way struct {
	Count int
	List  []int
	Point WayPoint
	Map   map[string]int
	Next  *Way
}

type WayPoint struct{ X, Y int }

func (p *WayPoint) Move() int    { p.X++; return p.X }
func (p WayPoint) Sum() int      { return p.X + p.Y }
func (p WayPoint) Plus(n int) int { return p.X + n }

type WayWrap struct{ *WayPoint }

type WayRoll struct{ *WayWrap }

type WayTwin WayPoint

type WayNumber int

func (n *WayNumber) set() int { *n = 5; return 1 }

type wayInner struct{ X int }

func (i *wayInner) Set(n int) int { i.X = n; return n }
func (i wayInner) Get() int       { return i.X }

type (
	WayClock struct {
		WayTicks
		WayDial
		WayPoint
		still int
	}
	WayTicks  int
	WayDial   [2]int
	WayTicker interface{ tick() int }
	WayTurner interface{ turn() int }
	WayMover  interface{ Move() int }
)

func (t *WayTicks) tick() int { *t++; return 1 }
func (d *WayDial) turn() int  { d[0]++; return 1 }

func (e *Way) add(string) func(string) int {
	return func(t string) int { e.Count += len(t); return e.Count }
}

var wayBumps, wayLoose int

// Second types for a WayPoint, and others for the same values.
type (
	WaySecond WayPoint
	WayTagged struct {
		X int "json:\"x\""
		Y int "json:\"y\""
	}
	WayRow [3]int
)

func (p *WayTagged) Jump() int { p.X += 10; return p.X }
func waySecond(p *WayPoint) int { (*WaySecond)(p).X = 90; return 1 }
func wayTagged(p *WayPoint) int { q := (*WayTagged)(p); q.X += 10; return q.X }
func wayWhole(p *WayPoint) int  { *(*WayTagged)(p) = WayTagged{70, 80}; return 1 }
func wayRow(p *[3]int) int      { (*WayRow)(p)[1] = 90; return 1 }
func wayFirst(l []struct{ X int }) int { l[0].X = 9; return 1 }

func wayNext(e *Way) int                 { e.Count++; return e.Count }
func wayReplace(e *Way) int              { e.Next = &Way{Point: WayPoint{70, 80}}; return 1 }
func wayMore(e *Way) int                 { e.List = append(e.List, 1); e.Map["a"]++; e.Map["b"] = 7; return 1 }
func wayText(ok bool) int                { return 1 }
func wayTotal(f func(func(int, int) bool)) (sum int) {
	for x, y := range f {
		sum += x + y
	}
	return sum
}
func wayApply[T any](x T, f func(T) int) int { return f(x) }
func waySet5(p *int) int                 { *p = 5; return 1 }
func wayHalf(p *float64) int              { *p = 7.5; return 1 }
func wayWave(p *complex128) int           { *p = 5 + 5i; return 1 }
func wayWaves(l []complex64) int          { l[0] *= 2i; return 3 }
func wayTurn(p *bool) int                 { *p = !*p; return 1 }
func wayPoke2(l []int) int               { l[0]++; return 1 }
func wayPoke3(l *[3]int) int             { l[0]++; return 1 }
func wayWipe2(p *[2][2]int) int          { *p = [2][2]int{}; return 1 }
func wayRename(p *string) int            { *p += "b"; return 1 }
func wayAddName(p *[]string) int         { *p = append(*p, "x"); return 1 }
func wayRepoint(p **WayPoint) int        { *p = &WayPoint{8, 9}; return 1 }
func wayRefunc(p *func(int) int) int     { *p = nil; return 1 }
func wayAt(e *Way) *WayPoint             { return &e.Point }
func (e *Way) at() *WayPoint             { return &e.Point }
func wayTwo(e *Way) (int, int)           { e.Point.X = 50; return 60, e.Point.X }
func wayFresh(e *Way) (*WayPoint, int)   { return &WayPoint{70, 80}, e.Point.X }
func waySwap(p *WayMover) int            { *p = &WayPoint{8, 9}; return 1 }
func wayNaN() float64                    { zero := 0.0; return zero / zero }
func wayAll(e *Way) []int                { return e.List }
func wayMade(e *Way) WayPoint            { return e.Point }
func wayPairs(e *Way) [2]int             { return [2]int{e.Count, e.Point.X} }
func wayBump() int                       { wayBumps++; return wayBumps }
func wayCall(f func() int) int           { return f() }
func wayHanded(f func() int) int         { return wayCall(func() int { return wayCall(f) }) }
func wayRewrap(w *WayWrap) int           { w.WayPoint = &WayPoint{8, 9}; return 1 }
func wayPoke(b []byte) int               { b[0]++; return 1 }
func wayWords(f func(rune) bool) int     { return len(strings.FieldsFunc("a b", f)) }
func wayRemove(m map[string]WayPoint) int { delete(m, "a"); return 1 }
func wayWipe(m map[string]WayPoint) int  { clear(m); return 1 }
func wayReset(p *struct{ X int }) int    { p.X = 7; return 1 }

var wayKept func()

func wayCaught(n int) int {
	total := n
	if n > 2 {
		wayKept = func() { total += 10 }
	}
	if n == 0 {
		wayKept()
		return 0
	}
	total += wayCaught(n - 1)
	return total
}

var wayHeld *WayPoint

func wayThrough(n int) int {
	p := WayPoint{X: n}
	if n == 3 {
		wayHeld = &p
	}
	if n == 0 {
		wayHeld.X = 50
		return 0
	}
	p.Y = p.X + wayThrough(n-1)
	return p.Y
}
`

func listWays() {
	var cases strings.Builder
	for i, line := range ways {
		fmt.Fprintf(&cases, "case %d:\n%s\n", i, line)
	}
	add("ways", []string{"begin", "3", "which", strconv.Itoa(len(ways))}, `{
e := &Way{Count: begin, List: []int{1, 2, 3, 4}, Point: WayPoint{5, 6}, Map: map[string]int{"a": 1}, Next: &Way{Point: WayPoint{7, 8}}}
next := e.Next
var i wayInner
take := func(list ...int) { s.All(list) }
give := func(f func() int, n int) { s.All(f(), n) }
hold := func(p *WayPoint, n int) { s.All(*p, n) }
copied := func(p WayPoint, n int) { s.All(p, n) }
note := func(n int, ok bool) { s.All(n, ok) }
twice := func(n int) int { e.Count++; return 2 * n }
each := func(yield func(int, int) bool) { e.Count++; yield(1, 2) }
defer func() {
if r := recover(); r != nil {
s.T(fmt.Sprint(r))
}
s.All(e.Count, e.List, e.Point, len(e.Map), e.Map["a"], next.Count, next.Point, e.Next.Count, i.X)
}()
switch which {
`+cases.String()+`}
}`)
	fns[len(fns)-1].code = besides
}
