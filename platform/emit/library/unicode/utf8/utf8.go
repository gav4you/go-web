//go:build goweb

// Package utf8 has the functions for texts, Valid without unsafe, and RuneCount, which Go
// writes with a text. The texts of a browser are always valid.
package utf8

func DecodeRuneInString(s string) (rune, int)
func DecodeLastRuneInString(s string) (rune, int)
func FullRuneInString(s string) bool { return s != "" }
func RuneCountInString(s string) int
func ValidString(s string) bool { return true }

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
