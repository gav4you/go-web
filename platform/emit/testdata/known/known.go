// Package known calls methods of interfaces. Sometimes Go's compiler finds out which type is in
// there and sometimes it doesn't, and the test asks the compiler itself.
package known

import (
	"bytes"
	"fmt"
	"io"
)

type (
	Shape interface{ Area(n int) int }
	Named Shape
	Pair  struct{ X, Y int }
	Other struct{ Z int }
	Num   int
	Inner struct{ *Other }
	Outer struct{ Shape }
)

func (p Pair) Area(n int) int   { return p.X + n }
func (o *Other) Area(n int) int { return o.Z + n }
func (m Num) Area(n int) int    { return int(m) + n }

const off, one = false, 1

var k = 9

var global = func() int {
	var s Shape = Pair{1, 2}
	return s.Area(1)
}()

func pair() Pair            { return Pair{1, 2} }
func shape() Shape          { return Pair{1, 2} }
func pairs() (Pair, int)    { return Pair{1, 2}, 1 }
func shapes() (Shape, bool) { return Pair{1, 2}, true }

func eachPair(yield func(Pair) bool)        { yield(Pair{1, 2}) }
func eachShape(yield func(Shape) bool)      { yield(Pair{1, 2}) }
func eachTwo(yield func(int, *Other) bool)  { yield(1, &Other{2}) }
func eachOne(yield func(Shape, Pair) bool)  { yield(Pair{1, 2}, Pair{3, 4}) }
func eachNone(yield func() bool)            { yield() }
func eachWriter(yield func(io.Writer) bool) { yield(&bytes.Buffer{}) }
func generic[T any](x T) int                { var s Shape = Pair{1, 2}; return s.Area(1) }
func parametric[T Shape](x T) int           { var s Shape = x; return s.Area(1) }
func ofList[T any](list []T, s Shape) int   { s = Pair{len(list), 2}; return s.Area(1) }
func (o Outer) Twice(n int) int             { return o.Shape.Area(o.Area(n)) }
func parameter(s Shape) int                 { return s.Area(1) }
func result() (s Shape)                     { s = Pair{1, 2}; s.Area(1); return }
func several(list ...Shape) int             { return list[0].Area(1) }
func inGeneric[T any](x T) int {
	type own struct{ Pair }
	var s Shape = own{Pair{1, 2}}
	var t Shape = struct{ Pair }{Pair{1, 2}}
	return s.Area(1) + t.Area(2)
}

type Box[T any] struct{ x T }

func (b Box[T]) Area(n int) int { return n }
func (b Box[T]) Both() int {
	var s, t Shape = b, Box[int]{1}
	return s.Area(1) + t.Area(2)
}

// How a variable gets what is in it.
func Values(start int) {
	{
		var s Shape = Pair{1, 2}
		s.Area(1)
	}
	{
		var s Shape = &Pair{1, 2}
		s.Area(1)
	}
	{
		s := Shape(Num(1))
		s.Area(1)
		(s).Area(2)
		Shape(s).Area(3)
		Named(s).Area(4)
		s.(Shape).Area(5)
		any(s).(Shape).Area(6)
		s.(Num).Area(7)
		func() { s.Area(8) }()
	}
	{
		var s Shape
		s.Area(1)
		s = Pair{1, 2}
	}
	{
		var s Shape
		s.Area(1)
	}
	{
		var s Shape = Pair{1, 2}
		s = nil
		s = (nil)
		s = s
		s.Area(1)
	}
	{
		var s Shape = Pair{1, 2}
		s = Shape(nil)
		s.Area(1)
	}
	{
		var s, t Shape = Pair{1, 2}, nil
		s = t
		s.Area(1)
		t.Area(2)
	}
	{
		t := Shape(nil)
		var s Shape = Pair{1, 2}
		s = t
		s.Area(1)
	}
	{
		var s, t Shape = Pair{1, 2}, Pair{3, 4}
		s, t = t, s
		s.Area(1)
		t.Area(2)
	}
	{
		var s Shape = Pair{1, 2}
		if k > 5 {
			s = &Pair{1, 2}
		}
		s.Area(1)
	}
	{
		var s Shape = Pair{1, 2}
		t := &s
		_ = t
		s.Area(1)
	}
	{
		s := Shape(pair())
		t := shape()
		u, n := shapes()
		_ = n
		var v Shape
		var m int
		v, m = pairs()
		_ = m
		s.Area(1)
		t.Area(2)
		u.Area(3)
		v.Area(4)
	}
	{
		var a any = Pair{1, 2}
		s := a.(Shape)
		t, ok := a.(Shape)
		var u, v Shape
		u, ok = a.(Pair)
		v, ok = a.(Named)
		s.Area(1)
		t.Area(2)
		u.Area(3)
		v.Area(4)
		_ = ok
	}
	{
		var a any
		var ok any
		a, ok = a.(int)
		a = Pair{1, 2}
		a.(Shape).Area(1)
		ok = Num(1)
		ok.(Shape).Area(2)
	}
	{
		m, l := map[int]Pair{1: {1, 2}}, []Shape{Num(1)}
		var s, t Shape = m[1], l[0]
		var u Shape
		u, ok := m[1]
		_ = ok
		s.Area(1)
		t.Area(2)
		u.Area(3)
		l[0].Area(4)
	}
	{
		o := Outer{Pair{1, 2}}
		o.Area(1)
		o.Shape.Area(2)
		o.Twice(3)
		var s, t Shape = o, Inner{&Other{1}}
		s.Area(4)
		t.Area(5)
	}
	{
		type N = struct{ Pair }
		type own struct{ Num }
		var s, t, u, v Shape = struct{ Pair }{Pair{1, 2}}, struct{ Pair }{Pair{1, 2}}, N{Pair{1, 2}}, own{1}
		s.Area(1)
		s = struct{ Pair }{Pair{3, 4}}
		t.Area(2)
		u.Area(3)
		u = N{Pair{3, 4}}
		v.Area(4)
		v = own{2}
	}
	{
		var b bytes.Buffer
		var w io.Writer = &b
		w.Write(nil)
		var s fmt.Stringer = &b
		_ = s.String()
		io.WriteString(w, "a")
	}
	if s := Shape(Pair{1, 2}); k > 5 {
		s.Area(1)
	} else {
		s.Area(2)
	}
	for i, s := 0, Shape(Pair{1, 2}); i < 1; i++ {
		s.Area(1)
	}
	_ = generic("a") + parametric(Pair{1, 2}) + parametric(Num(1)) + inGeneric(1) + Box[string]{}.Both() + ofList([]int{1}, nil)
	_ = generic(1) + parameter(nil) + several(nil) + global
	result()
	func(s Shape) {
		s = Pair{1, 2}
		s.Area(1)
	}(nil)
	func() (s Shape) {
		s = Pair{1, 2}
		s.Area(1)
		return
	}()
}

// Loops and switches.
func Loops(start int) {
	{
		var s, t, u, v, w, x Shape
		for _, s = range []Pair{{1, 2}} {
			s.Area(1)
		}
		for _, t = range &[1]Pair{{1, 2}} {
			t.Area(1)
		}
		for u, v = range map[Pair]Num{{1, 2}: 3} {
			u.Area(1)
			v.Area(2)
		}
		for _, w = range []Shape{Num(1)} {
			w.Area(1)
		}
		for _, x := range []Shape{Num(1)} {
			x.Area(1)
		}
		for _, x = range [...]Num{1} {
		}
		x.Area(2)
	}
	{
		var s, t, u, v Shape
		for s = range eachPair {
			s.Area(1)
		}
		for t = range eachShape {
			t.Area(1)
		}
		for _, u = range eachTwo {
			u.Area(1)
		}
		for _, v = range eachOne {
			v.Area(1)
		}
		for s := range eachPair {
			Shape(s).Area(1)
		}
		for s := range eachShape {
			s.Area(1)
		}
		for range eachNone {
			var s Shape = Pair{1, 2}
			s.Area(1)
		}
		for w := range eachWriter {
			w.Write(nil)
		}
	}
	{
		var a any
		for a = range 3 {
		}
		a = Pair{1, 2}
		a.(Shape).Area(1)
	}
	{
		var a any = Pair{1, 2}
		switch s := a.(type) {
		case Named:
			s.Area(1)
		case Shape:
			s.Area(2)
		case nil, int:
			s.(Shape).Area(3)
		default:
			s.(Shape).Area(4)
		}
		switch a := a.(type) {
		case Pair:
			Shape(a).Area(5)
		}
	}
}

// What the compiler has left out before it looks.
func Never(start int) {
	{
		var s, t, u, v, w, x Shape = Pair{1, 2}, Pair{1, 2}, Pair{1, 2}, Pair{1, 2}, Pair{1, 2}, Pair{1, 2}
		if off {
			s = Num(1)
		}
		if k > 5 && off {
			t = Num(1)
		} else if off || !off {
		} else {
			t = Num(1)
		}
		if k > 5 || !off {
		} else {
			u = Num(1)
		}
		for off {
			v = Num(1)
		}
		for ; off; w = Num(1) {
		}
		if off {
			_ = &x
		}
		s.Area(1)
		t.Area(2)
		u.Area(3)
		v.Area(4)
		w.Area(5)
		x.Area(6)
	}
	{
		var s, t, u, v, w Shape = Pair{1, 2}, Pair{1, 2}, Pair{1, 2}, Pair{1, 2}, Pair{1, 2}
		switch one {
		case 2:
			s = Num(1)
		case 1:
		default:
			s = Num(1)
		}
		switch one {
		case 1:
			fallthrough
		case 2:
			t = Num(1)
		}
		switch {
		case off:
			u = Num(1)
		}
		switch one {
		case k:
		case 2:
			v = Num(1)
		}
		switch one {
		case 2, 3:
		default:
			w = Num(1)
		}
		s.Area(1)
		t.Area(2)
		u.Area(3)
		v.Area(4)
		w.Area(5)
	}
	{
		var s, t, u, v, w, x Shape = Pair{1, 2}, Pair{1, 2}, Pair{1, 2}, Pair{1, 2}, Pair{1, 2}, Pair{1, 2}
		func() {
			if k > 5 {
				panic("a")
				s = Num(1)
			}
			if k > 6 {
				return
			} else {
				panic("b")
			}
			t = Num(1)
		}()
		for {
			break
			u = Num(1)
		}
		func() {
			goto end
			v = Num(1)
		end:
			w = Num(1)
		}()
		func() {
			goto end
		end:
			if k > 5 {
				{
					return
				}
			} else if !off {
				return
			}
			x = Num(1)
		}()
		s.Area(1)
		t.Area(2)
		u.Area(3)
		v.Area(4)
		w.Area(5)
		x.Area(6)
	}
	{
		var s, t Shape = Pair{1, 2}, Pair{1, 2}
		_ = off && func() bool { s = Num(1); return true }()
		_ = k > 5 || !off || func() bool { t = Num(1); return true }()
		s.Area(1)
		t.Area(2)
	}
}
