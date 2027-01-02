package values

import (
	"fmt"
	"math"
)

// What package encoding/binary writes and reads: values of a fixed size, and some that have none.

type Shade uint8

type Spot struct{ X, Y int16 }

type Header struct {
	Magic  [4]byte
	Size   uint32
	Shades [3]Shade
	_      [5]byte
	Spots  [2]Spot
	F      float32
	G      float64
	OK     bool
	Big    uint64
	Neg    int64
	Spot
	None  struct{}
	Zero  [0]uint16
	Flags [2]bool
	Deep  [2][3]struct {
		A int8
		_ uint16
		B [2]int32
	}
}

// Closed has a field that another package can't set.
type Closed struct {
	A int16
	b uint16
	C int8
}

// Shut has the first such field deeper, and Hollow one without anything that could be set.
type Shut struct {
	A int8
	b struct {
		C [2]float32
		D int8
	}
}

type Hollow struct {
	a struct{}
	b [0]int32
	_ int16
	C uint8
}

type Tides struct {
	A complex64
	B [2]complex128
	C [1]complex64
}

// Sized has no fixed size, and Listed neither. What Go says about a list of Sized depends on
// whether somebody has asked it for a Sized alone before.
type Sized struct {
	A int32
	N int
}

type Listed Sized

// AnyRecord returns a value with this number, one that nobody else has, or false behind the last one.
func AnyRecord(i int) (any, bool) {
	h := Header{Magic: [4]byte{'G', 'O', 'W', 'B'}, Size: 0xdeadbeef, Shades: [3]Shade{1, 2, 255}, Spots: [2]Spot{{1, -2}, {-32768, 32767}}, F: 1.5, G: -2.25, OK: true,
		Big: 1<<64 - 2, Neg: -1 << 63, Spot: Spot{7, 8}, Flags: [2]bool{true, false}}
	h.Deep[1][2].A, h.Deep[1][2].B[1], h.Deep[0][0].B[0] = -1, math.MinInt32, 77
	c := Closed{A: 1, C: 3}
	c.b = 2
	t := Shut{A: 1}
	t.b.C[1] = -2
	list := []any{
		true, int8(-5), uint8(200), int16(-300), uint16(60000), int32(-70000), uint32(4e9), int64(-5e15), int64(math.MinInt64), uint64(1<<63 + 5), float32(1.5), math.Pi,
		complex64(1 - 2i), complex(math.Inf(1), -0.5), Shade(9), struct{}{}, h, c, t, Hollow{C: 5}, Tides{1 + 2i, [2]complex128{3, -4i}, [1]complex64{5i}},
		new(bool), new(int8), new(uint8), new(int16), new(uint16), new(int32), new(uint32), new(int64), new(uint64), new(float32), new(float64), new(complex64), new(complex128), new(Shade),
		&struct{}{}, &h, &c, &t, &Hollow{}, &Tides{A: 1i}, new(Header), new(Spot),
		[]bool{true, false}, []int8{1, -2}, []uint8{1, 2, 3}, []int16{-1, 2}, []uint16{1, 65535}, []int32{-1, 2}, []uint32{1, 1 << 31}, []int64{-1, 1 << 62}, []uint64{1, 1 << 63}, []float32{1, -0.1}, []float64{1, 1e300},
		[]complex64{1, 2i}, []complex128{3, 4i}, []Shade{4, 5}, []Spot{{1, 2}, {-3, 4}}, []Closed{c}, []struct{}{{}, {}}, [][2]Spot{{{1, 2}}, {{3, 4}}}, []Tides{{A: 1}}, []Header{h},
		[3]int8{1, -2, 3}, [2][2]uint8{{1, 2}, {3, 4}}, [0]uint32{}, [2]Spot{{1, 2}, {3, 4}}, [1]complex64{2i}, [2]Shade{1, 2}, [2]bool{false, true},
		&[3]int8{}, &[2][2]uint16{}, &[0]uint32{}, &[2]Spot{}, &[1]complex128{}, &[2]Shade{}, &[2]Closed{},
		&[]uint16{1, 2}, &[]bool{true}, &[]Shade{1}, &[]Spot{{1, 2}, {3, 4}}, &[]complex64{1}, []uint16{}, []Spot{}, &[]Spot{}, []uint16(nil), []Spot(nil), (*[]uint16)(nil), (*uint16)(nil), (*Shade)(nil), (*Header)(nil), (*[2]int8)(nil),
		nil, 1, uint(1), uintptr(1), "text", new(string), new(int), []int{1}, []string{"a"}, [2]int{}, Sized{}, &Sized{}, []Listed{{}}, []Listed{}, map[int8]int8{}, func() {}, make(chan int8), []*int8{}, new(*Spot), [][]int8{{1}}, fmt.Errorf("x"), []any{int8(1)},
	}
	if i >= len(list) {
		return nil, false
	}
	return list[i], true
}

// ShowRecord writes what is in x, also if that is a pointer to a plain value.
func ShowRecord(x any) string {
	switch p := x.(type) {
	case *bool:
		return told(p)
	case *int8:
		return told(p)
	case *uint8:
		return told(p)
	case *int16:
		return told(p)
	case *uint16:
		return told(p)
	case *int32:
		return told(p)
	case *uint32:
		return told(p)
	case *int64:
		return told(p)
	case *uint64:
		return told(p)
	case *float32:
		return told(p)
	case *float64:
		return told(p)
	case *complex64:
		return told(p)
	case *complex128:
		return told(p)
	case *Shade:
		return told(p)
	case *int, *string, func(), chan int8, **Spot:
		return ""
	}
	return fmt.Sprintf("%+v", x)
}

func told[T any](p *T) string {
	if p == nil {
		return "nil"
	}
	return fmt.Sprint(*p)
}
