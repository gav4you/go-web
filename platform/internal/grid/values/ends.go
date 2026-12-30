package values

import (
	"fmt"
	"iter"
	"runtime"
	"strconv"
)

// Left runs f and takes notes of how it ends.
func (s *State) Left(f func()) {
	defer func() { s.Found(recover()) }()
	f()
	s.T("returned")
}

// Found takes notes of what recover gave.
func (s *State) Found(r any) {
	_, failed := r.(runtime.Error)
	s.B(failed)
	s.T(fmt.Sprintf("%T", r))
	s.A(r)
}

// Call is a function that says when it runs.
func (s *State) Call(k int) int { s.I(k); return k }

// Functions and methods that call recover.
type (
	Catcher interface{ Catch(s *State, n int) }
	Direct  struct{ N int }
	Behind  struct{ N int }
	Inside  struct {
		Direct
		X int
	}
	Around   struct{ *Behind }
	Holding  struct{ Catcher }
	Catching func(s *State)
)

func (d Direct) Catch(s *State, n int) { s.I(d.N + n); s.Found(recover()) }

func (b *Behind) Catch(s *State, n int) {
	if b != nil {
		s.I(b.N + n)
	}
	s.Found(recover())
}

func (f Catching) Catch(s *State, n int) { f(s); s.Found(recover()) }

func Catch(s *State) { s.Found(recover()) }

func CatchList(s *State, list ...int) { s.I(len(list)); s.Found(recover()) }

func Twice(s *State) (*State, int) { return s, 2 }

func CatchOf[T any](s *State, v T) { s.A(v); s.Found(recover()) }

// Telling is an error that says when somebody asks for its text.
type Telling struct {
	S *State
	N int
}

func (t Telling) Error() string { t.S.I(1000 + t.N); return "telling " + strconv.Itoa(t.N) }

// Guarded gives the numbers below n, and does something at the end in any case.
func Guarded(s *State, n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer s.T("unlocked")
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

// Swallowing recovers when the body of the loop panics. Go doesn't allow that.
func Swallowing(s *State, n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer func() { s.Found(recover()) }()
		for i := range n {
			if !yield(i) {
				return
			}
		}
	}
}

// Ends leaves in one of several ways, with values of every type.
func Ends[T any](s *State, v, w T, how int) (r T, err error) {
	defer func() {
		if x := recover(); x != nil {
			s.Found(x)
			err = Tag("recovered")
		}
	}()
	defer func(x T) {
		if how == 2 {
			r = x
		}
	}(w)
	switch how {
	case 0:
		return v, nil
	case 1:
		r = v
		panic(w)
	case 3:
		r = v
		var p *Keeper[T]
		return p.V, nil
	case 4:
		defer func() { r, w = w, r }()
		r = v
		return
	case 5:
		for range Upto(s, 2) {
			return w, Tag("w")
		}
	}
	return
}

// A Keeper keeps a value of any type.
type Keeper[T any] struct{ V T }

type Shower interface{ Show(s *State) }

func (k *Keeper[T]) Keep(s *State, v T) { s.All(k.V, v); k.V = v }
func (k Keeper[T]) Show(s *State)       { s.A(k.V) }
