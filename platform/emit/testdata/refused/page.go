// Package refused holds Go that page code can't use. Every line that has to be
// refused says so, with a part of the message. The test fails if a line is
// accepted, or if a line without such a comment is refused.
package refused

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/emit/testdata/refused/other"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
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
	s.Count = generic(1) // refused: generic function
	f := generic[int]    // refused: generic
	_ = f
	s.Count = many(two()) // refused: several results as the arguments
	println("x")          // refused: println here
	h := fmt.Sprint       // refused: fmt.Sprint: join strings
	_ = h
	clear(s.List)           // refused: clear
	_ = unsafe.Pointer(nil) // refused: unsafe
	_ = recover()           // refused: recover here
}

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
	i, s.List[i] = 1, 2 // refused: a left side that depends on another one
	switch s.Point {    // refused: a switch on
	case Point{}:
	}
	s.List[next(s)] += next(s) // refused: put the parts with calls in variables first
	s.List[next(s)]++          // refused: put the parts with calls in variables first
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
	const big = 1 << 60
	s.Count = big      // refused: a browser is only exact up to
	s.Count = -1 << 63 // refused: a browser is only exact up to
	bad := "\xff"      // refused: not valid UTF-8
	_ = bad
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
