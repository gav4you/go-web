package kit

import "iter"

// What follows gives its values to the body of a loop, as packages do since Go 1.23.

// Items gives the items with their places. The loop may push more.
func (s *Stack[T]) Items() iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		for i := 0; i < len(s.items); i++ {
			if !yield(i, s.items[i]) {
				return
			}
		}
	}
}

// Popped empties the stack.
func (s *Stack[T]) Popped() iter.Seq[T] {
	return func(yield func(T) bool) {
		for x, ok := s.Pop(); ok && yield(x); x, ok = s.Pop() {
		}
	}
}

// All goes through the tree in the order of its keys.
func (t *Tree[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) { t.Walk(yield) }
}

// Links is itself what a loop goes over. The loop may remove the link that it has.
func (c *Chain[T]) Links(yield func(*Link[T]) bool) {
	for l := c.first; l != nil; {
		next := l.next
		if !yield(l) {
			return
		}
		l = next
	}
}

// Fibonacci never ends by itself.
func Fibonacci(yield func(int) bool) {
	for a, b := 0, 1; yield(a); a, b = b, a+b {
	}
}

// Upto counts from 0 to below n.
func Upto[T Number](n T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := T(0); i < n; i++ {
			if !yield(i) {
				return
			}
		}
	}
}

func Each[T any](list ...T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, x := range list {
			if !yield(x) {
				return
			}
		}
	}
}

func Where[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for x := range seq {
			if keep(x) && !yield(x) {
				return
			}
		}
	}
}

// Turned calls the other sequence itself.
func Turned[T, U any](seq iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		seq(func(x T) bool { return yield(f(x)) })
	}
}

func First[T any](n int, seq iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		at := 0
		for x := range seq {
			if at++; !yield(x) || at == n {
				break
			}
		}
	}
}

func Numbered[T any](seq iter.Seq[T]) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		i := 0
		for x := range seq {
			if !yield(i, x) {
				return
			}
			i++
		}
	}
}

// Joined goes through one sequence after the other.
func Joined[T any](seqs ...iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, seq := range seqs {
			for x := range seq {
				if !yield(x) {
					return
				}
			}
		}
	}
}

// Beside ends with the shorter one.
func Beside[A, B any](a []A, b iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		if len(a) == 0 {
			return
		}
		for i, y := range Numbered(b) {
			if !yield(a[i], y) || i == len(a)-1 {
				return
			}
		}
	}
}

// Runs gives each value with how often it comes one after the other.
func Runs[T comparable](seq iter.Seq[T]) iter.Seq2[T, int] {
	return func(yield func(T, int) bool) {
		var last T
		n := 0
		for x := range seq {
			if n > 0 && x != last {
				if !yield(last, n) {
					n = 0
					break
				}
				n = 0
			}
			last = x
			n++
		}
		if n > 0 {
			yield(last, n)
		}
	}
}

// Pairs gives two things that change with each round in one struct.
func Pairs[K, V any](seq iter.Seq2[K, V]) iter.Seq[Pair[K, V]] {
	return func(yield func(Pair[K, V]) bool) {
		var p Pair[K, V]
		for p.First, p.Second = range seq {
			if !yield(p) {
				return
			}
		}
	}
}

func Listed[T any](seq iter.Seq[T]) (list []T) {
	for x := range seq {
		list = append(list, x)
	}
	return list
}

func Folded[T, A any](seq iter.Seq[T], a A, f func(A, T) A) A {
	for x := range seq {
		a = f(a, x)
	}
	return a
}

// Search returns from the middle of the loop.
func Search[T any](seq iter.Seq[T], is func(T) bool) (at int, x T, ok bool) {
	for x = range seq {
		if is(x) {
			return at, x, true
		}
		at++
	}
	return -1, *new(T), false
}

// Folder is a tree with any number of branches.
type Folder struct {
	Name  string
	Files []string
	In    []*Folder
}

// All gives the path of each file. The loop over a folder goes on in each folder in there.
func (f *Folder) All() iter.Seq2[string, *Folder] {
	return func(yield func(string, *Folder) bool) {
		for _, name := range f.Files {
			if !yield(f.Name+"/"+name, f) {
				return
			}
		}
		for _, in := range f.In {
			for path, at := range in.All() {
				if !yield(f.Name+"/"+path, at) {
					return
				}
			}
		}
	}
}

// Orders gives all orders of a list. It is the same list each time.
func Orders[T any](list []T) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		var from func(int) bool
		from = func(i int) bool {
			if i == len(list) {
				return yield(list)
			}
			for j := i; j < len(list); j++ {
				list[i], list[j] = list[j], list[i]
				if !from(i + 1) {
					return false
				}
				list[i], list[j] = list[j], list[i]
			}
			return true
		}
		from(0)
	}
}
