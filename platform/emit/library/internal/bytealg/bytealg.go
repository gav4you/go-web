//go:build goweb

// Package bytealg has what Go does in assembly, and what needs the bytes of a text.
package bytealg

func MakeNoZero(n int) []byte { return make([]byte, n) }

func Compare(a, b []byte) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return 0
}

func CompareString(a, b string) int { return Compare([]byte(a), []byte(b)) }

func Equal(a, b []byte) bool { return len(a) == len(b) && Compare(a, b) == 0 }

func Count(b []byte, c byte) int {
	n := 0
	for _, x := range b {
		if x == c {
			n++
		}
	}
	return n
}

func CountString(s string, c byte) int { return Count([]byte(s), c) }

func IndexByte(b []byte, c byte) int {
	for i, x := range b {
		if x == c {
			return i
		}
	}
	return -1
}

func IndexByteString(s string, c byte) int { return IndexByte([]byte(s), c) }

func LastIndexByteString(s string, c byte) int { return LastIndexByte([]byte(s), c) }
