//go:build goweb

package slog

import (
	"encoding/json"
	"log"
	"log/slog/internal/buffer"
	"sync/atomic"
)

func firstLogger() (p atomic.Pointer[Logger]) {
	p.Store(New(newDefaultHandler(func(_ uintptr, line []byte) error { return log.Output(2, string(line)) })))
	return
}

func isNilPointer(x any) bool

// The kinds of package fmt, see there.
func kindOf(x any) int32
func asBytes(x any) []byte

const aByteSlice = 14

func byteSlice(x any) ([]byte, bool) {
	if x == nil || kindOf(x) != aByteSlice {
		return nil, false
	}
	return asBytes(x), true
}

// writesJSON is whether the page's code calls NewJSONHandler.
func writesJSON() bool

// appendJSONValue brings package encoding/json into the page.
func appendJSONValue(s *handleState, v Value) error {
	if writesJSON() {
		return appendJSONValueOfGo(s, v)
	}
	return nil
}

// A jsonText takes what an Encoder writes. It is no struct with a list, because a Handler could write to
// that, too, as far as the translator knows, see alone in jobs.go.
type jsonText func(p []byte)

func (f jsonText) Write(p []byte) (int, error) {
	f(p)
	return len(p), nil
}

func appendJSONMarshal(buf *buffer.Buffer, v any) error {
	e := json.NewEncoder(jsonText(func(p []byte) { buf.Write(p[:len(p)-1]) })) // without the newline at its end
	e.SetEscapeHTML(false)
	return e.Encode(v)
}

// noSource stops the page.
func noSource()

func source() *Source {
	noSource()
	return nil
}

// stack says what Go says where it can't find out which functions called this one.
func stack(skip, nFrames int) string { return "(no stack)" }
