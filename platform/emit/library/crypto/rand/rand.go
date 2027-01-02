//go:build goweb

// Package rand has the random bytes of the browser.
package rand

import "io"

type reader struct{}

func (*reader) Read(b []byte) (int, error) { return Read(b) }

var Reader io.Reader = &reader{}

func Read(b []byte) (n int, err error) {
	random(b)
	return len(b), nil
}

func random(b []byte)

func Text() string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	b := make([]byte, 26)
	random(b)
	for i := range b {
		b[i] = letters[b[i]%32]
	}
	return string(b)
}
