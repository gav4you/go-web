//go:build goweb

// Package binary has the functions of encoding/binary that take a value of any type of a fixed
// size. Go looks into it by reflection. Here its class knows what is in it, see ../../../layout.go.
// Everything else is Go's own code.
package binary

import (
	"errors"
	"io"
	"math"
)

// sizeOf returns how many bytes x takes, or -1 if its type has no fixed size, x is a nil pointer,
// or it can't be read into although it should.
func sizeOf(x any, read bool) int

// leavesOf returns pointers to the plain values in x, such as *uint16, in their order, and slices
// such as []uint16 for arrays of them. Between them are what blank gives for a blank field, and
// what hidden gives for a field that nobody else can set, if x is read into.
func leavesOf(x any, read bool) []any

func blank(size int) any       { return size }
func hidden(method string) any { return method }

// complexes reports whether the page has complex numbers.
func complexes() bool

func typeOf(x any) string

func noSize(what string, x any) error {
	if x == nil {
		panic(*(*error)(nil)) // like in Go, which asks the type for its name
	}
	return errors.New("binary." + what + " type " + typeOf(x))
}

func Read(r io.Reader, order ByteOrder, data any) error {
	n, _ := intDataSize(data)
	if n != 0 {
		bs := make([]byte, n)
		if _, err := io.ReadFull(r, bs); err != nil {
			return err
		}
		if decodeFast(bs, order, data) {
			return nil
		}
	}
	if n = sizeOf(data, true); n < 0 {
		return noSize("Read: invalid", data)
	}
	bs := make([]byte, n)
	if _, err := io.ReadFull(r, bs); err != nil {
		return err
	}
	load(bs, order, data)
	return nil
}

func Decode(buf []byte, order ByteOrder, data any) (int, error) {
	n, _ := intDataSize(data)
	if n != 0 {
		if len(buf) < n {
			return 0, errBufferTooSmall
		}
		if decodeFast(buf, order, data) {
			return n, nil
		}
	}
	if n = sizeOf(data, true); n < 0 {
		return 0, noSize("Decode: invalid", data)
	}
	if len(buf) < n {
		return 0, errBufferTooSmall
	}
	load(buf, order, data)
	return n, nil
}

func Write(w io.Writer, order ByteOrder, data any) error {
	n, bs := intDataSize(data)
	if n == 0 {
		if n = sizeOf(data, false); n < 0 {
			return noSize("Write: some values are not fixed-sized in", data)
		}
		bs = make([]byte, n)
		store(bs, order, data)
	} else if bs == nil {
		bs = make([]byte, n)
		encodeFast(bs, order, data)
	}
	_, err := w.Write(bs)
	return err
}

func Encode(buf []byte, order ByteOrder, data any) (int, error) {
	n, _ := intDataSize(data)
	fast := n != 0
	if !fast {
		if n = sizeOf(data, false); n < 0 {
			return 0, noSize("Encode: some values are not fixed-sized in", data)
		}
	}
	if len(buf) < n {
		return 0, errBufferTooSmall
	}
	if fast {
		encodeFast(buf, order, data)
	} else {
		store(buf, order, data)
	}
	return n, nil
}

func Append(buf []byte, order ByteOrder, data any) ([]byte, error) {
	n, _ := intDataSize(data)
	if n != 0 {
		buf, pos := ensure(buf, n)
		encodeFast(pos, order, data)
		return buf, nil
	}
	if n = sizeOf(data, false); n < 0 {
		return nil, noSize("Append: some values are not fixed-sized in", data)
	}
	buf, pos := ensure(buf, n)
	store(pos, order, data)
	return buf, nil
}

func Size(v any) int { return sizeOf(v, false) }

// store writes the bytes of x.
func store(bs []byte, order ByteOrder, x any) {
	for _, x := range leavesOf(x, false) {
		n, skip := x.(int)
		if skip {
			clear(bs[:n])
		} else {
			n, _ = intDataSize(x)
			encodeFast(bs[:n], order, x)
			if complexes() {
				switch x := x.(type) {
				case *complex64:
					n = 8
					order.PutUint32(bs[:4], math.Float32bits(real(*x)))
					order.PutUint32(bs[4:8], math.Float32bits(imag(*x)))
				case *complex128:
					n = 16
					order.PutUint64(bs[:8], math.Float64bits(real(*x)))
					order.PutUint64(bs[8:16], math.Float64bits(imag(*x)))
				}
			}
		}
		bs = bs[n:]
	}
}

// load reads x from its bytes.
func load(bs []byte, order ByteOrder, x any) {
	for _, x := range leavesOf(x, true) {
		n, skip := x.(int)
		if !skip {
			if method, ok := x.(string); ok {
				panic("reflect: reflect.Value." + method + " using value obtained using unexported field")
			}
			n, _ = intDataSize(x)
			decodeFast(bs[:n], order, x)
			if complexes() {
				switch x := x.(type) {
				case *complex64:
					n = 8
					*x = complex(math.Float32frombits(order.Uint32(bs[:4])), math.Float32frombits(order.Uint32(bs[4:8])))
				case *complex128:
					n = 16
					*x = complex(math.Float64frombits(order.Uint64(bs[:8])), math.Float64frombits(order.Uint64(bs[8:16])))
				}
			}
		}
		bs = bs[n:]
	}
}
