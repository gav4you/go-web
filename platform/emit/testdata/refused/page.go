// Package refused holds Go that page code can't use. Every line that has to be
// refused says so, with a part of the message. The test fails if a line is
// accepted, or if a line without such a comment is refused.
package refused

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/gav4you/go-web/platform/emit/testdata/refused/other"
	"github.com/gav4you/go-web/platform/web"
)

var Page = web.Page[State]{Open: Open, Actions: []web.Action[State]{
	{Name: "concurrency", Do: concurrency},
	{Name: "types", Do: types},
	{Name: "statements", Do: statements},
	{Name: "library", Do: library},
	{Name: "order", Do: order},
	{Name: "constants", Do: constants},
	{Name: "jsons", Do: jsons},
	{Name: "functions", Do: functions},
	{Name: "values", Do: values},
	{Name: "ways", Do: ways},
	{Name: "crashes", Do: crashes},
	{Name: "recursion", Do: recursion},
}}

type State struct {
	Count int
	List  []int
	Point Point
	Map   map[string]int
	Next  *State
}

type Point struct{ X, Y int }

func (p *Point) Move() int { p.X++; return p.X }
func (p Point) Sum() int   { return p.X + p.Y }

type shape interface{ Area() int }

func (p Point) Area() int { return p.X * p.Y }

type number int

func (n *number) set() { *n = 5 } // refused: only pointers to structs work

func Open(s *State, b *web.Browser, start web.Start) {
	s.Count = other.Total
}

func next(s *State) int { s.Count++; return s.Count }

func concurrency(s *State, b *web.Browser, e web.Event) {
	go next(s)                   // refused: go: ask the Browser
	defer next(s)                // refused: defer
	c := make(chan int)          // refused: chan int
	c <- 1                       // refused: channel
	<-c                          // refused: the operator <-
	select {}                    // refused: channel
	var m sync.Mutex             // refused: sync.Mutex
	m.Lock()                     // refused: sync.Mutex
	defer func() { recover() }() // refused: defer
}

func types(s *State, b *web.Browser, e web.Event) {
	var z complex128 = 1 // refused: complex128
	_ = z
	var a any = 1     // refused: the interface
	_ = a.(int)       // refused: a type assertion
	switch a.(type) { // refused: a type switch
	}
	var i shape = s.Point // refused: shape
	s.Count = i.Area()    // refused: shape
	n := 5
	p := &n // refused: only pointers to structs work
	*p = 6  // refused: an assignment to this
	var arr [3]int
	s.List = arr[:]             // refused: a slice of [3]int
	pa := &arr                  // refused: only pointers to structs work
	pa[0] = 1                   // refused: *[3]int
	s.List = s.List[:1:2]       // refused: capacity
	s.Count = cap(s.List)       // refused: cap here
	floats := map[float64]int{} // refused: map[float64]int
	floats[1] = 1               // refused: map[float64]int
	keys := map[Point]int{}     // refused: map[refused.Point]int
	keys[s.Point] = 1           // refused: map[refused.Point]int
	var l other.List[int]       // refused: List[int]
	_ = l.Items
	var u uintptr // refused: uintptr
	_ = u
	wait := 5 * time.Second
	s.Count = int(wait)
	_ = wait.Seconds() // refused: (time.Duration).Seconds
	var v number
	v.set()
}

func generic[T any](x T) T { return x }

func functions(s *State, b *web.Browser, e web.Event) {
	s.Count = generic(1)      // refused: generic function
	s.Count = generic[int](1) // refused: generic functions
	_ = unsafe.String(nil, 0) // refused: unsafe.String here
	f := generic[int]         // refused: generic
	_ = f
	s.Count = many(two()) // refused: several results as the arguments
	println("x")          // refused: println here
	h := fmt.Sprint       // refused: fmt.Sprint: join strings
	_ = h
	clear(s.List)           // refused: clear
	_ = unsafe.Pointer(nil) // refused: unsafe
	_ = recover()           // refused: recover here
}

type wrap struct{ *Point }

func two() (int, int)      { return 1, 2 }
func many(list ...int) int { return len(list) }

func statements(s *State, b *web.Browser, e web.Event) {
	i := 0
again: // refused: a label here
	i++
	if i < 3 {
		goto again // refused: goto
	}
	for i = range 3 { // refused: range with existing variables
	}
	for i = range s.List { // refused: range with existing variables
	}
	walk := func(yield func(int) bool) {}
	for x := range walk { // refused: range over
		s.Count = x
	}
	var w wrap
	w.Point, w.X = &s.Point, 1 // refused: a left side that depends on another one
	switch s.Point {           // refused: a switch on
	case Point{}:
	}
}

func library(s *State, b *web.Browser, e web.Event) {
	fmt.Println("x")                   // refused: fmt.Println
	_ = fmt.Sprintf("%d", 1)           // refused: fmt.Sprintf: join strings
	_ = time.Now()                     // refused: time.Now
	_ = math.Sin(1)                    // refused: math.Sin: its result can differ
	sort.Ints(s.List)                  // refused: sort.Ints
	_, _ = strconv.ParseFloat("1", 64) // refused: strconv.ParseFloat
	var sb strings.Builder             // refused: strings.Builder
	sb.WriteString("x")                // refused: strings.Builder
	_ = strings.Title("x")             // refused: strings.Title
	_ = errors.Is(nil, nil)            // refused: errors.Is
}

func constants(s *State, b *web.Browser, e web.Event) {
	bad := "\xff" // refused: not valid UTF-8
	_ = bad
	bad = "\ufffd\xff" // refused: not valid UTF-8
	x := float32(1)
	_ = x
	var y struct{ __proto__ int } // refused: a field called __proto__
	_ = y
}

type tagged struct {
	N int `json:"n,string"`
}

type twice struct {
	A int `json:"a"`
	B int `json:"A"`
}

type spaced struct {
	A int `json:"a b"`
}

type proto struct {
	A int `json:"__proto__"`
}

type embeds struct {
	Point
}

type raw struct {
	R json.RawMessage
	B []byte
	F float32
}

type own struct{ N int }

func (o own) MarshalJSON() ([]byte, error) { return nil, nil }

func jsons(s *State, b *web.Browser, e web.Event) {
	data := []byte(e.Body)
	var t tagged
	_ = json.Unmarshal(data, &t) // refused: the JSON option "string"
	var w twice
	_ = json.Unmarshal(data, &w) // refused: where two fields are called
	var p spaced
	_ = json.Unmarshal(data, &p) // refused: the JSON name
	var q proto
	_ = json.Unmarshal(data, &q) // refused: which every JavaScript object has already
	var m embeds
	_ = json.Unmarshal(data, &m) // refused: an embedded field
	var r raw
	_ = json.Unmarshal(data, &r)  // refused: JSON for []byte
	_, _ = json.Marshal(own{})    // refused: its own JSON methods
	_ = json.Unmarshal(data, nil) // refused: only pointers to structs work
	_ = json.Valid(data)          // refused: json.Valid
}

func order(s *State, b *web.Browser, e web.Event) {
	s.Count = s.Count + next(s)                     // refused: next to the call on line
	s.Count += next(s)                              // refused: next to the call on line
	s.List = []int{s.Count, next(s)}                // refused: next to the call on line
	b.Do(web.Effect{Num: s.Count, On: next(s) > 0}) // refused: next to the call on line
	x, y := s.Point, s.Point.Move()                 // refused: next to the call on line
	_, _ = x, y
	s.Next.Count = replace(s) // refused: next to the call on line
	add := func() int { x.X++; return 1 }
	if x.X == add() { // refused: next to the call on line
		return
	}
	s.List[0], s.Count = s.Count, next(s) // refused: next to the call on line
	// These are fine.
	n := next(s)
	s.Count = s.Count + n
	s.Count = next(s) + s.Count
	z := s.Point.Sum() + next(s)
	local := Point{X: z}
	s.List = append(s.List, local.X, next(s), local.Sum(), len(s.List))
	if s.Count > 0 && next(s) > 0 {
		s.Map["x"] = next(s)
	}
}

func replace(s *State) int { s.Next = &State{}; return 1 }

var pipe chan int // refused: chan int

type trouble struct{}

type piped struct{ C chan int }

func (t trouble) Error() string { return "trouble" }

type hole struct{ A, _ int }

type inner struct{ X int }

func (i *inner) Set(n int) int { i.X = n; return n }
func (i inner) Get() int       { return i.X }

func words() (string, int) { return "a", 1 }
func word() string         { return "a" }
func wrapped() complex128  { return 0 } // refused: complex128

func values(s *State, b *web.Browser, e web.Event) {
	_ = io.EOF                // refused: the variable io.EOF
	var any1 any = 5          // refused: the interface
	var err error = trouble{} // refused: only errors.New makes one
	text := err.Error         // refused: the method Error as a value
	_ = text
	f := generic[int] // refused: generic
	_ = f
	_ = []int{1 << 17: 1}       // refused: elements left out
	_ = []*[2]int{}             // refused: only pointers to structs work
	_ = strings.Repeat(words()) // refused: several results as the arguments
	valid := json.Valid         // refused: json.Valid as a value
	_ = valid
	_ = word() > word()              // refused: between two calls
	_ = [2]int(s.List)               // refused: a conversion from
	_ = hole{1, next(s)}             // refused: for a field called _
	for n, _ := 0, next(s); n < 0; { // refused: this start of a for statement
	}
	_ = any1
	_ = wrapped()
	if pipe == nil { // refused: chan int
	}
	s.Count = <-pipe                  // refused: the operator <-
	pipe = nil                        // refused: nil as a chan int
	_ = json.Unmarshal(nil, &piped{}) // refused: chan int
	_, _ = json.Marshal(piped{})      // refused: chan int
	c := make(chan int)               // refused: chan int
	_ = c == nil                      // refused: chan int
	func(x complex64) {}(0)           // refused: complex64
}

// What a call can change next to it, in every way to read it.
func ways(s *State, b *web.Browser, e web.Event) {
	take := func(list ...int) {}
	var i inner
	take((s.Count), next(s))                  // refused: next to the call on line
	take(-s.Count, next(s))                   // refused: next to the call on line
	take(int(float64(s.Count)), next(s))      // refused: next to the call on line
	take(min(s.Count, 1), next(s))            // refused: next to the call on line
	take(len(s.List), more(s))                // refused: next to the call on line
	take(len(s.Map), more(s))                 // refused: next to the call on line
	take(s.List[s.Count:][0], next(s))        // refused: next to the call on line
	take(s.List[:s.Count][0], next(s))        // refused: next to the call on line
	take(i.X, i.Set(5))                       // refused: next to the call on line
	give(i.Get, i.Set(5))                     // refused: next to the call on line
	hold(&Point{X: s.Count}, next(s))         // refused: next to the call on line
	hold(&s.Next.Point, replace(s))           // refused: next to the call on line
	hold(&Point{Y: s.Count}, next(s))         // refused: next to the call on line
	copied(Point{s.Count, 1}, next(s))        // refused: next to the call on line
	copied((*s.Next).Point, replace(s))       // refused: next to the call on line
	copied([]Point{{X: s.Count}}[0], next(s)) // refused: next to the call on line
	take(s.List[s.Count], next(s))            // refused: next to the call on line
	take([2]int{s.Count}[0], next(s))         // refused: next to the call on line
	set := func(n int) int { i.X = n; return n }
	take(i.X, set(1)) // refused: next to the call on line
	w := &wrap{&s.Point}
	take(w.X, rewrap(w)) // refused: next to the call on line
	// A function that is handed on.
	first := 1
	take(first, call(func() int { first = 5; return 0 })) // refused: next to the call on line
	take(bumps, call(bump))                               // refused: next to the call on line
	take(bumps, handed(bump))                             // refused: next to the call on line
	take(at(s).X, s.Point.Move())                         // refused: next to the call on line
	take(all(s)[0], more(s))                              // refused: next to the call on line
	// These are fine.
	take(made(s).X, next(s), pairs(s)[1], next(s))
	take(i.Set(5), i.X)
	take(cap1(s), next(s), i.X)
	take(len("abc"), next(s))
	hold(&s.Point, next(s))
	give(i.Get, next(s))
	s.List = append(s.List)
}

var bumps int

func at(s *State) *Point       { return &s.Point }
func all(s *State) []int       { return s.List }
func made(s *State) Point      { return s.Point }
func pairs(s *State) [2]int    { return [2]int{s.Count, s.Point.X} }
func bump() int                { bumps++; return bumps }
func call(f func() int) int    { return f() }
func handed(f func() int) int  { return call(func() int { return call(f) }) }
func rewrap(w *wrap) int       { w.Point = &Point{}; return 1 }
func cap1(s *State) int        { return len(s.List) }
func more(s *State) int        { s.List = append(s.List, 1); s.Map["a"]++; return 1 }
func give(f func() int, n int) {}
func hold(p *Point, n int)     {}
func copied(p Point, n int)    {}

type endless *endless

type nested []nested

func (n nested) MarshalJSON() ([]byte, error) { return nil, nil }

func pair() ([]int, int) { return []int{1}, 2 }
func both() (a, b []int) { return []int{1}, []int{2} }

func kind(v any) int { // refused: the interface
	switch v := v.(type) { // refused: a type switch
	case int:
		return v
	case string:
		v += "x"
		return len(v)
	}
	return 0
}

// The translator failed on these once.
func crashes(s *State, b *web.Browser, e web.Event) {
	s.Count = kind(1)             // refused: a constant as any
	s.List = append(pair())       // refused: several results as the arguments of append
	_ = copy(both())              // refused: several results as the arguments of copy
	time.Local = time.UTC         // refused: the variable time.Local
	var p endless                 // refused: refused.endless
	_ = p == nil                  // refused: refused.endless
	_, _ = json.Marshal(nested{}) // refused: its own JSON methods
}

var kept func()

// Another call of the function gets to the variables of this one.
func caught(n int) int {
	total := n
	if n > 2 {
		kept = func() { total += 10 }
	}
	if n == 0 {
		kept()
		return 0
	}
	total += caught(n - 1) // refused: next to the call on line
	return total
}

var held *Point

func through(n int) int {
	p := Point{X: n}
	if n == 3 {
		held = &p
	}
	if n == 0 {
		held.X = 50
		return 0
	}
	p.Y = p.X + through(n-1) // refused: next to the call on line
	return p.Y
}

func recursion(s *State, b *web.Browser, e web.Event) { s.Count = caught(4) + through(4) }
