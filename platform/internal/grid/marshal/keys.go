package marshal

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gav4you/go-web/platform/internal/grid/values"
)

// Spot is a struct that can be the key of a map and says itself what its name is.
type Spot struct{ X, Y int }

func (p Spot) MarshalText() ([]byte, error) {
	if p.X < 0 {
		return nil, errors.New("left of everything")
	}
	return fmt.Appendf(nil, "%d/%d", p.X, p.Y), nil
}

func (p *Spot) UnmarshalText(b []byte) error {
	x, y, _ := strings.Cut(string(b), "/")
	n, err := strconv.Atoi(x)
	p.X += n
	p.Y = len(y)
	return err
}

// Cold only has a method for its pointer, and Mild has two.
type (
	Cold struct{ N int }
	Mild struct{ N int }
)

func (c *Cold) AppendText(b []byte) ([]byte, error) { return fmt.Append(b, "cold ", c == nil), nil }
func (m *Mild) MarshalJSON() ([]byte, error)        { return fmt.Appendf(nil, `"mild %t"`, m == nil), nil }
func (m *Mild) MarshalText() ([]byte, error)        { return fmt.Append(nil, "mild text ", m == nil), nil }

// Anys isn't any, and Named isn't encoding.TextMarshaler.
type (
	Anys   interface{}
	Names2 interface{ MarshalText() ([]byte, error) }
	Two    struct{ A, B any }
)

// Twins reads names into a map that can have the same key more than once, such as NaN or a
// pointer. All its elements are the same, because Go has them in any order.
func Twins[K comparable](s *values.State, key, other string) {
	twins(s, key, other, func(k K) string { return Shown(k) })
}

// Aimed does the same with pointers as keys.
func Aimed[T any](s *values.State, key, other string) {
	twins(s, key, other, func(k *T) string { return Shown(*k) })
}

func twins[K comparable](s *values.State, key, other string, say func(K) string) {
	noted(s, func(b *strings.Builder) {
		var m map[K]int
		step := func(name, text string) {
			read(b, name, text, &m)
			list := []string{}
			for k, v := range m {
				list = append(list, say(k)+"="+strconv.Itoa(v))
			}
			slices.Sort(list)
			fmt.Fprintln(b, m == nil, len(m), strings.Join(list, " "))
			write(b, "written", m)
		}
		step("read", `{"`+key+`":1}`)
		step("read again", `{"`+other+`":1,"`+key+`":1}`)
		m = nil
		step("with a mistake", `{"`+key+`":true,"`+other+`":true}`)
		clear(m)
		step("nothing", `{}`)
	})
}

var (
	three   = 333
	text3   = "333 letters"
	real3   = 3.5
	deg3    = Deg(333.5)
	bytes3  = []byte("ab?>")
	noBytes []byte
	list3   = []int{3}
	any3    = any(3.5)
	many3   = Anys(3.5)
	call3   = func() {}
	table3  = map[string]int{"a": 1}
	heat3   = &Heat{3}
	upper3  = Upper("three")
	time3   = time.Date(2024, 2, 29, 10, 0, 0, 5, time.UTC)
	time4   = time3.Add(time.Hour)
	key3    *int
)

func init() {
	key3 = &three
	Unusual = append(Unusual, []func() any{
		func() any {
			return map[float64]int{1e21: 1, 1e-7: 2, -1: 3, 100: 4, 0.1: 5, 123456789.125: 6, -zero: 7}
		},
		func() any { return map[float64]int{math.Copysign(0, -1): 1} },
		func() any { return map[float64]int{math.NaN(): 1, 2: 1} },
		func() any { return map[float32]int{0.1: 1, 1e21: 2, 1e-7: 3, 16777216: 4} },
		func() any { return map[float32]int{float32(math.Inf(-1)): 1} },
		func() any { return map[Real]Real{1.5: 2.5, 2: 3} },
		func() any { return map[Deg]Deg{0.3: 0.7} },
		func() any { return map[Spot]string{{1, 2}: "<b>", {0, 9}: "c", {11, 0}: "d"} },
		func() any { return map[Spot]string{{1, 2}: "<b>", {-1, 9}: "c", {3, 4}: "d"} },
		func() any { return map[Adds]int{{1}: 1, {2}: 2} },
		func() any { return map[Adds]int{{1}: 1, {-1}: 2} },
		func() any { return map[Heat]int{{1}: 1} },
		func() any { return map[Point]int{{1, 2}: 1} },
		func() any { return map[Several]int{{1}: 1} },
		func() any { return map[[2]int]string{{1, 2}: "a"} },
		func() any { return map[[2]int]string{} },
		func() any { return map[struct{}]string{{}: "a"} },
		func() any { return map[time.Time]int{time3: 1, time4: 2} },
		func() any { return map[time.Time]int{time3.AddDate(10000, 0, 0): 1} },
		func() any {
			return map[any]int{"a": 1, 5: 2, uint8(7): 3, float32(0.1): 4, Real(1.5): 5, Deg(1.6): 6, 'x': 7}
		},
		func() any {
			return map[any]int{"<&>": 1, Upper("up"): 2, Hex(255): 3, Spot{1, 2}: 4, Adds{1}: 5, time3: 6, time.Second: 7}
		},
		func() any { return map[any]int{2.5: 1} },
		func() any { return map[any]int{math.NaN(): 1} },
		func() any { return map[any]int{math.Inf(-1): 1, "a": 2} },
		func() any { return map[any]int{true: 1, "a": 2} },
		func() any { return map[any]int{nil: 1} },
		func() any { return map[any]int{Spot{-1, 0}: 1, 7: 2} },
		func() any { return map[any]int{Two{1, "a"}: 1} },
		func() any { return map[any]int{[1]int{1}: 1} },
		func() any { return map[any]int{Point{1, 2}: 1} },
		func() any { return map[any]int{Mild{1}: 1} },
		func() any { return map[any]int{json.Number("5"): 1, Literal("[1]"): 2, Tag("t"): 3, time.March: 4} },
		func() any {
			return map[any]int{&three: 1, &text3: 2, &deg3: 3, &bytes3: 4, heat3: 5, &upper3: 6, &time3: 7, &real3: 8}
		},
		func() any { return map[any]int{&key3: 1, &many3: 2} },
		func() any { return map[any]int{&any3: 1} },
		func() any { return map[any]int{&noBytes: 1} },
		func() any { return map[any]int{&list3: 1} },
		func() any { return map[any]int{&table3: 1} },
		func() any { return map[any]int{&call3: 1} },
		func() any { return map[any]int{(*int)(nil): 1} },
		func() any { return map[any]int{(*Heat)(nil): 1} },
		func() any { return map[any]int{(*Spot)(nil): 1} },
		func() any { return map[Anys]int{2.5: 1, "a": 2, float32(7.5): 3} },
		func() any { return map[Anys]int{math.NaN(): 1} },
		func() any { return map[*Anys]int{&many3: 1} },
		func() any { return map[*any]int{&any3: 1} },
		func() any { return map[*any]int{nil: 1} },
		func() any { return map[*int]int{&three: 1} },
		func() any { return map[*int]int{nil: 1} },
		func() any { return map[**int]int{&key3: 1} },
		func() any { return map[*Heat]int{heat3: 1, nil: 2} },
		func() any { return map[**Heat]int{&heat3: 1} },
		func() any { return map[*Spot]int{nil: 1, {1, 2}: 2} },
		func() any { return map[*Upper]int{&upper3: 1} },
		func() any { return map[*Tag]int{nil: 1} },
		func() any { return map[*[]byte]int{&bytes3: 1} },
		func() any { return map[*[]byte]int{&noBytes: 1} },
		func() any { return map[*[]int]int{&list3: 1} },
		func() any { return map[*func()]int{&call3: 1} },
		func() any { return map[Texts]int{Spot{1, 2}: 1, Upper("up"): 2, heat3: 3, Hex(17): 4} },
		func() any { return map[Texts]int{nil: 1} },
		func() any { return map[Texts]int{(*Mild)(nil): 1, &Mild{1}: 2} },
		func() any { return map[Texts]int{Spot{-1, 2}: 1, Upper("bad"): 2} },
		func() any { return map[Adding]int{Adds{1}: 1, &Cold{1}: 2} },
		func() any { return map[Adding]int{(*Cold)(nil): 1} },
		func() any { return map[Names2]int{heat3: 1, Spot{1, 2}: 2} },
		func() any { return map[Names2]int{(*Mild)(nil): 1} },
		func() any { return map[Writes]int{&Mild{1}: 1, Several{1}: 2} },
		func() any { return map[Writes]int{(*Mild)(nil): 1} },
		func() any { return map[Writes]int{Point{1, 2}: 1} },
		func() any { return map[Own]int{(*Mild)(nil): 1} },
		func() any { return map[Says]int{Wrong{1}: 1} },
		func() any { return map[Says]int{time.Second: 1, time.May: 2} },
		func() any { return map[error]int{nil: 1} },
	}...)
}

// Mixed writes a map with keys of many types.
func Mixed(s *values.State, roll func(int) int) {
	noted(s, func(b *strings.Builder) {
		m, l := map[any]any{}, map[Anys]int{}
		for range roll(9) {
			var k any
			n := roll(10)
			switch roll(16) {
			case 0, 1:
				k = n
			case 2:
				k = uint16(100 + n)
			case 3:
				k = strings.Repeat("a", n)
			case 4:
				k = Upper(strings.Repeat("b", 1+n))
			case 5:
				k = float32(n) + 0.1
			case 6:
				k = Real(n) + 0.25
			case 7:
				k = Hex(-1 - n)
			case 8:
				k = Spot{n, roll(3)}
			case 9:
				k = Adds{1 + n}
			case 10:
				k = time3.AddDate(n, 0, 0)
			case 11:
				k = []any{&three, &text3, &deg3, &bytes3, heat3, &upper3}[n%6]
			case 12:
				k = 1000 + n
			case 13:
				k = time.Duration(2000 + n)
			case 14:
				k = Tag(strings.Repeat("c", 1+n))
			case 15:
				if len(m) > 0 || n > 4 {
					continue // what comes first of two mistakes is chance
				}
				k = []any{2.5, true, nil, [1]int{1}, Spot{-1, 0}}[n]
			}
			if roll(4) == 0 {
				m[k] = map[any]any{k: n}
			} else {
				m[k] = n
			}
			l[k] = n
		}
		write(b, "any", m)
		write(b, "within", []any{1, map[string]any{"a": m}})
		write(b, "Anys", l)
	})
}
