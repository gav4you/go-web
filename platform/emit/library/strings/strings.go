//go:build goweb

// Package strings has what page code doesn't take from the source of Go: functions that
// a browser does faster and with less code, and a Builder without unsafe. The texts of a
// browser never hold half a letter, so looking for one in another works without looking
// at bytes. The functions without a body are in ../../texts.go.
package strings

import (
	"internal/bytealg"
	"unicode/utf8"
)

func Contains(s, substr string) bool
func HasPrefix(s, prefix string) bool
func HasSuffix(s, suffix string) bool

func Clone(s string) string { return s }
func Compare(a, b string) int

func ContainsAny(s, chars string) bool { return IndexAny(s, chars) >= 0 }

func ContainsRune(s string, r rune) bool { return utf8.ValidRune(r) && Contains(s, string(r)) }

func Count(s, substr string) int
func Index(s, substr string) int
func LastIndex(s, substr string) int

func IndexByte(s string, c byte) int {
	if c < utf8.RuneSelf {
		return Index(s, string(rune(c)))
	}
	return bytealg.IndexByte([]byte(s), c)
}

func LastIndexByte(s string, c byte) int {
	if c < utf8.RuneSelf {
		return LastIndex(s, string(rune(c)))
	}
	return bytealg.LastIndexByte([]byte(s), c)
}

func IndexRune(s string, r rune) int {
	if !utf8.ValidRune(r) {
		return -1
	}
	return Index(s, string(r))
}

func IndexAny(s, chars string) int {
	for i, r := range s {
		if Contains(chars, string(r)) {
			return i
		}
	}
	return -1
}

func LastIndexAny(s, chars string) int {
	return lastIndexFunc(s, func(r rune) bool { return Contains(chars, string(r)) }, true)
}

func Cut(s, sep string) (before, after string, found bool)
func CutLast(s, sep string) (before, after string, found bool)
func CutPrefix(s, prefix string) (after string, found bool)
func CutSuffix(s, suffix string) (before string, found bool)
func TrimPrefix(s, prefix string) string
func TrimSuffix(s, suffix string) string

func Trim(s, cutset string) string { return TrimRight(TrimLeft(s, cutset), cutset) }
func TrimLeft(s, cutset string) string
func TrimRight(s, cutset string) string
func TrimSpace(s string) string

func Split(s, sep string) []string
func SplitN(s, sep string, n int) []string      { return splits(s, sep, "", n) }
func SplitAfter(s, sep string) []string         { return splits(s, sep, sep, -1) }
func SplitAfterN(s, sep string, n int) []string { return splits(s, sep, sep, n) }

// parts splits s at sep into up to n parts, and puts end behind each but the last one.
// The list has as much room as Go gives it.
func splits(s, sep, end string, n int) []string

func Fields(s string) []string

func FieldsFunc(s string, f func(rune) bool) []string {
	list, word := []string{}, ""
	for _, r := range s {
		if !f(r) {
			word += string(r)
		} else if word != "" {
			list = append(list, word)
			word = ""
		}
	}
	if word != "" {
		list = append(list, word)
	}
	return list[:len(list):len(list)]
}

func Join(elems []string, sep string) string
func Repeat(s string, count int) string
func Replace(s, old, new string, n int) string
func ReplaceAll(s, old, new string) string

func Map(mapping func(rune) rune, s string) string {
	t := ""
	for _, r := range s {
		if r = mapping(r); r >= 0 {
			t += string(r)
		}
	}
	return t
}

func ToLower(s string) string
func ToUpper(s string) string

func ToValidUTF8(s, replacement string) string { return s }

func EqualFold(s, t string) bool
