// Package marshal has types, texts and functions for the page json of package grid. They are
// not in package values, because page code copies a type in another way if JSON is read into it,
// and the other pages should stay as they are.
package marshal

import (
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Types with a name of their own.
type (
	Bool  bool
	Num   int8
	Word  uint32
	Long  uint64
	Real  float64
	Deg   float32
	Tag   string
	Byte  byte
	Bytes []byte
	Row   [2]int
	Names []string
	Table map[string]int
	Empty interface{}
	Nest  []Nest
	Loop  map[string]Loop
)

// Structs, from simple ones to those that Go's rules for names are made for.
type (
	Plain struct {
		A int
		B string
		C bool
		D float64
	}
	Tagged struct {
		One    int            `json:"one"`
		Two    int            `json:"-"`
		Three  int            `json:"-,"`
		Four   string         `json:",omitempty"`
		Five   uint8          `json:"five,omitempty,string"`
		Six    float64        `json:",string"`
		Seven  bool           `json:"seven,string"`
		Eight  string         `json:"eight,string,omitempty"`
		Nine   *int           `json:"nine,string"`
		Ten    any            `json:"ten,string"`
		Eleven []int          `json:"eleven,string,omitempty"`
		Time   time.Time      `json:"time,omitzero"`
		Same   int            `json:"SaMe,case:strict"`
		Every  int            `json:"every_one,case:ignore"`
		É      int            `json:"é<&>"`
		Table  map[string]int `json:"table,omitempty"`
		hidden int            //lint:ignore U1000 JSON leaves it out
	}
	// Two names that only differ in their letters' case, and one that a letter from another
	// alphabet means, too: the Kelvin sign is a k.
	Cases struct {
		Name  int `json:"name"`
		Upper int `json:"NAME"`
		Key   int `json:"key"`
		Under int `json:"key_word"`
	}
	inner struct {
		X int
		Y string `json:"y,omitempty"`
	}
	Inner struct {
		X int
		Z []int `json:",omitempty"`
	}
	Other struct {
		X int `json:"x"`
		W int
	}
	Embeds struct {
		Inner
		Other `json:"other"`
		inner
		Tag
		V int
	}
	Pointed struct {
		*Inner
		*Other
		V int
	}
	// An embedded pointer to a type with a small letter can't be filled.
	Closed struct {
		*inner
		V int
	}
	// X is there twice on the same level, so there is none, and Y is the one with a tag.
	Clash struct {
		Left
		Right
	}
	Left struct {
		X, L int
		Y    int `json:"Y"`
	}
	Right struct{ X, R, Y int }
	// Outer has an X that hides the one of Inner.
	Outer struct {
		Inner
		X string
	}
	Tree struct {
		Name string
		Kids []Tree           `json:",omitempty"`
		Up   *Tree            `json:"up,omitempty"`
		More map[string]*Tree `json:",omitzero"`
	}
	Funcs struct {
		A int
		F func() `json:",omitempty"`
	}
	// A struct gets the methods of what it embeds, and these decide about its JSON.
	Dated struct {
		time.Time
		N int
	}
	Placed struct {
		Point
		N int
	}
	Upped struct {
		Upper
		N int
	}
)

// Frame has a T at every place where JSON can have one.
type Frame[T any] struct {
	Plain  T
	Ptr    *T
	Any    any
	Empty  T  `json:",omitempty"`
	Zero   T  `json:",omitzero"`
	Quoted T  `json:",string"`
	Both   *T `json:",string,omitempty"`
	List   []T
	Fixed  [2]T
	Table  map[string]T
}

// FrameKeys are its names.
var FrameKeys = []string{"Plain", "Ptr", "Any", "Empty", "Zero", "Quoted", "Both", "List", "Fixed", "Table"}

// Upper is a text that is written in capital letters. It can also be the key of a map.
type Upper string

func (u Upper) MarshalText() ([]byte, error) {
	if u == "bad" {
		return nil, errors.New("a bad text")
	}
	return []byte(strings.ToUpper(string(u))), nil
}

func (u *Upper) UnmarshalText(b []byte) error {
	if strings.Contains(string(b), "x") {
		return fmt.Errorf("an x in %q", b)
	}
	*u = Upper("<" + string(b) + ">")
	return nil
}

// Hex is a number that is written as a text.
type Hex int

func (h Hex) MarshalText() ([]byte, error) { return strconv.AppendInt(nil, int64(h), 16), nil }

func (h *Hex) UnmarshalText(b []byte) error {
	n, err := strconv.ParseInt(string(b), 16, 32)
	*h = Hex(n)
	return err
}

// Point has JSON of its own, with blanks in it.
type Point struct{ X, Y int }

func (p Point) MarshalJSON() ([]byte, error) { return fmt.Appendf(nil, " [%d, %d ] ", p.X, p.Y), nil }

func (p *Point) UnmarshalJSON(b []byte) error {
	var l []int
	if err := json.Unmarshal(b, &l); err != nil {
		return err
	}
	if len(l) != 2 {
		return fmt.Errorf("%d numbers in %s", len(l), b)
	}
	*p = Point{l[0], l[1]}
	return nil
}

// Temp only has methods for its pointer.
type Temp struct{ N int }

func (t *Temp) MarshalJSON() ([]byte, error) { return []byte(`"` + strconv.Itoa(t.N) + ` °C"`), nil }

func (t *Temp) UnmarshalJSON(b []byte) error {
	t.N += len(b)
	return nil
}

// Heat has the same for texts.
type Heat struct{ N int }

func (h *Heat) MarshalText() ([]byte, error) { return []byte(strconv.Itoa(h.N) + "°"), nil }

func (h *Heat) UnmarshalText(b []byte) error {
	h.N += len(b)
	return nil
}

// Literal says itself what its JSON is, right or wrong.
type Literal string

func (l Literal) MarshalJSON() ([]byte, error) {
	if l == "nil" {
		return nil, nil
	}
	return []byte(l), nil
}

func (l *Literal) UnmarshalJSON(b []byte) error {
	*l = Literal(b)
	return nil
}

// Fails has methods that fail.
type Fails struct{ N int }

func (f Fails) MarshalJSON() ([]byte, error) { return []byte("1"), fmt.Errorf("no %d", f.N) }

func (f *Fails) UnmarshalJSON(b []byte) error {
	f.N++
	return errors.New("can't take " + string(b))
}

// Unsure says with some values that others should do its work.
type Unsure int

func (u Unsure) MarshalText() ([]byte, error) {
	if u == 0 {
		return nil, errors.ErrUnsupported
	}
	return []byte("sure " + strconv.Itoa(int(u))), nil
}

func (u *Unsure) UnmarshalText(b []byte) error {
	if len(b) == 0 {
		return fmt.Errorf("nothing: %w", errors.ErrUnsupported)
	}
	*u = Unsure(len(b))
	return nil
}

// Adds has the method that Go asks for since 1.27.
type Adds struct{ N int }

func (a Adds) AppendText(b []byte) ([]byte, error) {
	if a.N < 0 {
		return b, errors.New("less than nothing")
	}
	return append(b, strings.Repeat("a\xff", a.N)...), nil
}

// Zeroed says itself whether it is nothing.
type Zeroed struct{ N int }

func (z Zeroed) IsZero() bool { return z.N == 5 }

// Zeroing asks for its address to say so.
type Zeroing struct{ N int }

func (z *Zeroing) IsZero() bool { return z != nil && z.N == 5 }

// JSON has no complex numbers. Go only complains when it comes to one.
type (
	Wave  complex64
	Waved struct {
		A int
		Z complex128 `json:",omitzero"`
		L []Wave     `json:"l,omitempty"`
		P *complex64
		K map[complex128]int
		S map[string]Wave `json:",omitempty"`
	}
)

// Several has all methods, and JSON takes MarshalJSON and UnmarshalJSON.
type Several struct{ N int }

func (s Several) MarshalJSON() ([]byte, error) { return []byte(strconv.Itoa(s.N)), nil }
func (s Several) MarshalText() ([]byte, error) { return []byte("text"), nil }
func (s *Several) UnmarshalJSON(b []byte) error {
	s.N = len(b)
	return nil
}
func (s *Several) UnmarshalText(b []byte) error {
	s.N = -len(b)
	return nil
}

// Half can be read and not written, so its fields are what is written.
type Half struct{ N int }

func (h *Half) UnmarshalJSON(b []byte) error {
	h.N = len(b)
	return nil
}

// Wrong has methods with these names that JSON doesn't take.
type Wrong struct{ N int }

func (w Wrong) MarshalText() string     { return "wrong" }
func (w *Wrong) UnmarshalText(s string) { w.N = len(s) }
func (w Wrong) String() string          { return "a Wrong" }
func (w *Wrong) IsZero(sure bool) bool  { return true }

// Dressed reads and writes itself with the help of a second type that has no methods, which is the
// usual way, and has one field that looks different in JSON.
type Dressed struct {
	X int
	Y string `json:"other,omitempty"`
	A Deg
	L []int
	N *Inner
}

func (d Dressed) MarshalJSON() ([]byte, error) {
	type plain Dressed
	return json.Marshal(struct {
		plain
		A string
	}{plain(d), fmt.Sprint(d.A, "°")})
}

func (d *Dressed) UnmarshalJSON(b []byte) error {
	type plain Dressed
	more := struct {
		*plain
		A string
	}{plain: (*plain)(d)}
	if err := json.Unmarshal(b, &more); err != nil {
		return err
	}
	if more.A != "" {
		d.A = Deg(len(more.A))
	}
	return nil
}

// Ready has values already where the text has none.
type Ready struct {
	X int
	L []string
	N *Inner
}

func (r *Ready) UnmarshalJSON(b []byte) error {
	type plain Ready
	*r = Ready{X: 3, L: []string{"begin"}, N: &Inner{X: 4}}
	return json.Unmarshal(b, (*plain)(r))
}

// Renamed has other names in JSON, by a type whose tags are different.
type Renamed struct {
	X int
	Y string
	L []struct{ X int }
}

func (r *Renamed) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, (*struct {
		X int    `json:"N"`
		Y string `json:"other"`
		L []struct {
			X int `json:"Y"`
		} `json:"X"`
	})(r))
}

func (r Renamed) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		X int    `json:"n"`
		Y string `json:"y,omitempty"`
		L []struct {
			X int `json:",string"`
		} `json:"l"`
	}(r))
}

// Interfaces that values are read into.
type (
	Reads interface{ UnmarshalJSON(b []byte) error }
	Says  interface{ String() string }
	// Go calls the method of the first of these also for a nil pointer, and panics for the others.
	Writes = json.Marshaler
	Texts  = encoding.TextMarshaler
	Own    interface{ MarshalJSON() ([]byte, error) }
	Adding interface {
		AppendText(b []byte) ([]byte, error)
	}
)
