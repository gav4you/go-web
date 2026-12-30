//go:build goweb

// Package bytes has what doesn't work with the bytes of a text that a browser can't have,
// and what Go does with goto and recover.
package bytes

import (
	"internal/bytealg"
	"unicode/utf8"
)

func Equal(a, b []byte) bool { return bytealg.Equal(a, b) }

func EqualFold(s, t []byte) bool {
	for len(s) > 0 && len(t) > 0 {
		x, n := utf8.DecodeRune(s)
		y, m := utf8.DecodeRune(t)
		if folded(x) != folded(y) {
			return false
		}
		s, t = s[n:], t[m:]
	}
	return len(s) == len(t)
}

// folded returns the letter that stands for all that EqualFold takes for the same as r.
func folded(r rune) rune

func IndexRune(s []byte, r rune) int {
	switch {
	case r >= 0 && r < utf8.RuneSelf:
		return bytealg.IndexByte(s, byte(r))
	case r == utf8.RuneError: // also for bytes that are no letter
		for i := 0; i < len(s); {
			x, n := utf8.DecodeRune(s[i:])
			if x == r {
				return i
			}
			i += n
		}
		return -1
	case !utf8.ValidRune(r):
		return -1
	}
	return Index(s, utf8.AppendRune(nil, r))
}

// growSlice returns a longer list with the bytes of b.
func growSlice(b []byte, n int) []byte {
	c := len(b) + n
	if c < 2*cap(b) {
		c = 2 * cap(b)
	}
	b2 := append([]byte(nil), make([]byte, c)...)
	i := copy(b2, b)
	return b2[:i]
}
