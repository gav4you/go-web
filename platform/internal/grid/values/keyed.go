package values

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"strconv"
	"unique"
)

// Types that are only keys of maps.
type (
	Cell    struct{ X, Y int }
	Cube    struct{ X, Y, Z int32 }
	Hidden  struct{ A, _, B int } // the second field doesn't count
	Weighed struct {
		F float64
		N int
	}
	Damped struct {
		Z complex64
		N int
	}
	Mixture struct {
		A any
		S string
		B bool
	}
	Nested struct {
		Two  [2]Cell
		In   struct{ T, U string }
		P    *Pair
		Face Shape
	}
)

// Keys for maps of each type. Some of them are equal, and others nearly are.
var (
	KeyBools   = []bool{false, true}
	KeyInt8s   = []int8{-128, -1, 0, 1, 127}
	KeyInts    = []int{0, 1, -1, 1 << 53, 1<<53 + 1, -1 << 53, math.MaxInt64, math.MinInt64}
	KeyUints   = []uint64{0, 1, 1 << 53, 1<<53 + 1, math.MaxUint64}
	KeyTexts   = []string{"", "0", "a", "ab", "é", "\xc3", "\xc3\xa9", "\xff", "1:a"}
	KeyFloats  = []float64{0, -zero, 1, 1.5, zero / zero, -1 / zero, 5e-324, 0.1, 1 << 60}
	KeyHalves  = []float32{0, float32(-zero), 1, 0.1, float32(zero / zero), 16777216}
	KeyDegs    = []Deg{0, Deg(-zero), 1, Deg(zero / zero)}
	KeyWaves   = []complex128{0, complex(-zero, -zero), complex(zero, -zero), 1, 1i, complex(zero/zero, zero), complex(zero, zero/zero), complex(1/zero, -1/zero), 1.5 + 2i, 1.2 + 1i, 1 + 2i, 12 + 1i}
	KeyRipples = []complex64{0, complex64(complex(-zero, zero)), 1, 0.1i, complex64(complex(zero/zero, 1)), 16777216}
	KeyDampeds = []Damped{{0, 1}, {complex64(complex(-zero, -zero)), 1}, {1i, 2}, {complex64(complex(1, zero/zero)), 1}, {1, 52}, {1i, 2}, {15 + 2i, 1}, {1 + 52i, 1}}
	KeyPonds   = [][1]Wave{{0}, {1i}, {Wave(complex(-zero, zero))}, {Wave(complex(zero/zero, zero))}, {1}}
	KeyPairs   = []Pair{{}, {1, "a"}, {1, "1"}, {11, "a"}, {1, "1a"}, {-1, ""}, {1 << 60, "a"}, {1<<60 + 1, "a"}, {1, "a"}}
	KeyCells   = []Cell{{}, {1, 2}, {2, 1}, {-1, 0}, {0, -1}, {1, -1}, {0, 524287}, {0, 524288}, {1, -524288}, {1, -524287}, {1 << 32, 0}, {1<<32 - 1, 5}, {-1 << 32, 5}, {1 << 53, 1}, {1<<53 + 1, 1},
		{0, 1 << 20}, {1, 0}, {0, -1 << 20}, {1 << 40, 0}, {1 << 40, 1}, {-1 << 40, 0}, {-1 << 40, 1}}
	KeyCubes = []Cube{{}, {1, 2, 3}, {3, 2, 1}, {0, 0, -1}, {0, -1, 0}, {-1, 0, 0}, {65535, -65535, 65535}, {65536, 0, 0}, {0, 65536, 0}, {0, 0, 65536}, {1, -65536, 1}, {0, 65535, -65535},
		{1 << 30, 0, 0}, {1 << 30, 0, 1}, {-1 << 30, 0, 0}, {-1 << 30, 0, 1}, {0, 1 << 30, 0}, {8192, 0, 0}, {0, -1 << 30, 0}, {-8192, 0, 0}, {0, 0, 1 << 17}, {0, 1, 0}, {0, 0, -1 << 17}}
	KeyHiddens = []Hidden{{A: 1, B: 2}, {A: 2, B: 1}, {}, {A: 1, B: 2}}
	KeyTwos    = [][2]string{{"a", "b"}, {"ab", ""}, {"", "ab"}, {"a:b", ""}, {"a", ":b"}, {"1:a", "b"}, {"1", ":a,1:b"}, {"é", "\xa9"}, {"\xc3", "\xa9"}}
	KeyReals   = [][2]float64{{0, 0}, {-zero, 0}, {0, -zero}, {zero / zero, 1}, {1, 2}, {1.2, 1}}
	KeyEmpties = [][0]int{{}, {}}
	KeyNones   = []None{{}, {}}
	KeyWeights = []Weighed{{0, 1}, {-zero, 1}, {zero / zero, 1}, {1.5, 2}, {1, 52}, {1 / zero, 1}}
	KeyLeads   = []*Pair{nil, pair, {1, "a"}, {1, "a"}}
	KeyInners  = []Inner{{}, {pair}, {&Pair{1, "a"}}}
	KeyOuters  = []Outer{{Pair{2, "b"}, 1.5}, {}, {Pair{2, "b"}, -zero}, {Pair{2, "b"}, zero}, {Pair{2, "b"}, zero / zero}}
	KeyFaults  = []error{nil, first, errors.New("first"), io.EOF, unread, Tag("a"), Tag("b"), Long(1), Loose{}, Outer{}, Shell{}, Shell{Make(double)}, &Boxed{}}
	KeyOnes    = [][1]any{{}, {1}, {int8(1)}, {1.0}, {"1"}, {Tag("1")}, {list}, {[1]any{1}}, {[1]any{list}}, {zero / zero}}
	KeyBoxes   = []Boxed{{}, {In: 1}, {In: 1, Two: [2]any{"a", nil}}, {In: 1, Two: [2]any{nil, "a"}}, {In: list}, {Two: [2]any{1, list}}, {In: Boxed{In: 1}}}
	KeyMixes   = []Mixture{{1, "a", true}, {1, "a", false}, {"1", "a", true}, {nil, "a", true}, {map[string]int{}, "a", true}, {Pair{1, "a"}, "a", true}, {Pair{1, "a"}, "a", true}}
	KeyNests   = []Nested{{}, {Two: [2]Cell{{1, 2}, {3, 4}}}, {Two: [2]Cell{{1, 2}, {3, 5}}}, {In: struct{ T, U string }{"a", "b"}}, {In: struct{ T, U string }{"ab", ""}}, {P: pair}, {P: &Pair{1, "a"}}, {Face: Num(1)}, {Face: Num(1)}, {Face: Table{}}}
	// Values in interfaces that are all of one type, because Go has an order for them.
	KeyNumbers = []any{3, nil, 1, -1, 1 << 60, 1<<60 + 1}
	KeyWords   = []any{"b", "a", "", "\xff", "é", nil, "ab", "a"}
	KeyParts   = []any{zero / zero, 1.5, -zero, zero, nil, -1 / zero}
	KeySeas    = []any{2i, 1 + 1i, nil, 1i, complex(zero/zero, 1), complex(1, zero/zero), complex(-zero, 1), 1i, complex(1, -1/zero)}
	KeyTruths  = []any{true, nil, false}
	KeyThings  = []any{Pair{2, "a"}, Pair{1, "b"}, nil, Pair{1, "a"}, Pair{2, ""}, Pair{2, "a"}}
	KeyTuples  = [][2]any{{nil, 1}, {nil, 2}, {1, nil}, {}, {2, nil}, {1, 5}, {1, 4}}
	KeyRights  = []Shape{Num(2), Num(1), nil, Num(-1), Num(2)}
	KeyHandles = []unique.Handle[string]{unique.Make("a"), unique.Make("b"), {}, unique.Make("a")}
	KeyMarks   = []unique.Handle[any]{unique.Make[any](1), unique.Make[any](1.0), {}, unique.Make[any](1), unique.Make[any](zero / zero), unique.Make[any](zero / zero), unique.Make[any](nil)}
)

// safely runs f and takes a note if it fails.
func safely(s *State, f func()) {
	defer func() {
		if r := recover(); r != nil {
			s.Found(r)
		}
	}()
	f()
}

// Steps does things with maps in any order. It prints them if shown isn't 0, and if it is 2, the
// order of the printed keys is always the same.
func Steps[K comparable](s *State, keys []K, roll func(int) int, shown int) {
	var m map[K]int
	other, lists, inside := map[K]int{}, map[K][]int{}, map[K]Pair{}
	lost := func(m map[K]int) (n int) { // entries that nobody can find
		for k := range m {
			if _, ok := m[k]; !ok {
				n++
			}
		}
		return n
	}
	for step := range 24 {
		i, j := roll(len(keys)), roll(len(keys))
		k := keys[i]
		what := roll(24)
		if m == nil && step > 3 {
			what = roll(2) * 2
		}
		safely(s, func() {
			switch what {
			case 0:
				m = map[K]int{}
			case 1:
				m = nil
			case 2:
				m = map[K]int{k: 1, keys[j]: 2, keys[0]: 3}
			case 3, 4, 5:
				m[k] = roll(100)
			case 6:
				m[k]++
			case 7:
				m[k] += 5
			case 8:
				m[k] /= roll(3)
			case 9:
				m[k], m[keys[j]] = 7, m[k]
			case 10:
				n, ok := m[k]
				s.I(n)
				s.B(ok)
			case 11:
				delete(m, k)
			case 12:
				lists[k] = append(lists[k], step)
				s.I(len(lists[k]))
			case 13:
				other = maps.Clone(m)
			case 14:
				maps.Copy(other, m)
			case 15:
				if other != nil {
					m, other = other, m
				}
			case 16:
				if roll(3) == 0 {
					clear(m)
				}
			case 17:
				maps.DeleteFunc(m, func(_ K, n int) bool { return n%2 == 0 })
			case 18:
				at := &k
				m[*at] = 9
				*at = keys[j]
				n, ok := m[k]
				s.I(n)
				s.B(ok)
			case 19:
				s.B(maps.Equal(m, other))
			case 20:
				p := inside[k]
				p.X++
				inside[k] = p
				s.I(inside[k].X)
				s.I(len(inside))
			case 21:
				if lost(m) == 0 { // otherwise the loop finds new entries by chance
					for k, n := range m {
						m[k] = n + 1
					}
				}
			case 22:
				for k := range m {
					delete(m, k)
				}
			case 23:
				h, i := unique.Make(k), unique.Make(keys[j])
				s.B(h == h)
				s.B(h == i)
				s.B(any(h) == any(i))
				s.B(h.Value() == k) // 0 or -0, which depends on what Go has forgotten already
			}
		})
		sum := 0
		for _, n := range m {
			sum += n
		}
		s.I(len(m))
		s.I(sum)
		s.I(lost(m))
		if lost(m) < 2 && shown > 0 {
			if t := fmt.Sprint(m); shown == 2 {
				s.T(t)
			} else {
				s.B(len(t) > len("map[")+2*len(m))
			}
		}
	}
	for _, k := range keys {
		safely(s, func() {
			n, ok := m[k]
			s.T(strconv.Itoa(n) + strconv.FormatBool(ok))
		})
	}
}

// Shown prints maps with the key k in every way, also with an element that is nil.
func Shown[K comparable](s *State, k K) {
	for _, f := range []func() any{
		func() any { return map[K]int{k: 1} },
		func() any { return map[K]error{k: nil} },
		func() any { return map[K]any{k: k} },
		func() any { return map[K]map[K]Shape{k: {k: nil}} },
		func() any { return []map[K][]any{{k: {nil, k}}, nil, {}} },
		func() any { return struct{ M map[K]any }{map[K]any{k: nil}} },
	} {
		safely(s, func() {
			m := f()
			for _, verb := range []string{"%v", "%+v", "%#v", "%q", "%t", "%5s", "%T"} {
				s.T(bare(fmt.Sprintf(verb, m)))
			}
		})
	}
}

// Finds looks for y in a map that has x.
func Finds[K comparable](s *State, x, y K) {
	m := map[K]int{x: 1}
	n, ok := m[y]
	s.I(n)
	s.B(ok)
	m[y] += 2
	s.I(len(m))
	s.I(m[x])
	delete(m, y)
	s.I(len(m))
}
