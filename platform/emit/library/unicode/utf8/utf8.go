//go:build goweb

// Package utf8 has the functions for texts, Valid without unsafe, and RuneCount, which Go
// writes with a text. The functions without a body are in ../../../texts.go.
package utf8

func DecodeRuneInString(s string) (rune, int)
func DecodeLastRuneInString(s string) (rune, int)
func RuneCountInString(s string) int
func ValidString(s string) bool

func FullRuneInString(s string) bool {
	if loose() {
		return FullRune([]byte(s[:min(len(s), UTFMax)]))
	} else {
		return s != ""
	}
}

// loose reports whether a text can have bytes that are no letter, see ../../../loose.go. A
// page only gets one side of an if with it.
func loose() bool

func Valid(p []byte) bool {
	for i := 0; i < len(p); {
		n := 1
		if p[i] >= RuneSelf {
			if _, n = DecodeRune(p[i:]); n == 1 {
				return false
			}
		}
		i += n
	}
	return true
}

func RuneCount(p []byte) int {
	n := 0
	for i := 0; i < len(p); n++ {
		size := 1
		if p[i] >= RuneSelf {
			_, size = DecodeRune(p[i:])
		}
		i += size
	}
	return n
}
