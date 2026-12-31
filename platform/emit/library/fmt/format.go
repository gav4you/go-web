//go:build goweb

package fmt

import (
	"strconv"
	"unicode/utf8"
)

// The functions in this file print one value of a basic type. Code with a format that is
// known when the page is built calls them directly, see ../../print.go. f has the flags,
// w is the width and p the precision, or -1.

const (
	minus = 1 << iota
	plus
	sharp
	space
	zero
	plusV // for %+v and %#v, where plus and sharp are not set
	sharpV
)

// pad fills s up to w letters.
func pad(s string, f, w int32) string {
	n := w - letters(s)
	switch {
	case n <= 0:
		return s
	case f&minus != 0:
		return s + repeat(" ", n)
	case f&zero != 0:
		return repeat("0", n) + s
	}
	return repeat(" ", n) + s
}

func repeat(s string, n int32) string

// letters counts the letters of s, and first gives at most p of them, if p is not below
// zero.
func letters(s string) int32
func first(s string, p int32) string

// A browser counts the letters of a text in its own way. unitAt gives one of these units,
// size their number, and portion those from i to j. pointAt gives a whole letter.
func unitAt(s string, i int32) uint16
func size(s string) int32
func portion(s string, i, j int32) string
func pointAt(s string, i int32) rune

// based gives the digits of x. A browser has one form for all integer types, so x can be
// larger than an int64. after leaves out the first n units of a text, and zeros puts
// zeros before it until it has n of them.
func based(x int64, base int) string
func after(s string, n int32) string
func zeros(s string, n int32) string
func capital(s string) string

// integer prints x with one of the verbs v, d, b, o, O, x and X.
func integer(x int64, verb rune, f, w, p int32) string {
	base := 10
	switch verb {
	case 'b':
		base = 2
	case 'o', 'O':
		base = 8
	case 'x', 'X':
		base = 16
	}
	if p == 0 && x == 0 {
		return pad("", f&^zero, w)
	}
	s := based(x, base)
	sign := ""
	if x < 0 {
		sign, s = "-", after(s, 1)
	} else if f&plus != 0 {
		sign = "+"
	} else if f&space != 0 {
		sign = " "
	}
	if p < 0 && f&(zero|minus) == zero {
		p = w
		if sign != "" {
			p--
		}
	}
	s = zeros(s, p)
	if f&sharp != 0 {
		switch base {
		case 2:
			s = "0b" + s
		case 8:
			if unitAt(s, 0) != '0' {
				s = "0" + s
			}
		case 16:
			s = "0x" + s
		}
	}
	switch verb {
	case 'O':
		s = "0o" + s
	case 'X':
		s = capital(s)
	}
	return pad(sign+s, f&^zero, w)
}

// letter gives the character with the number x, or U+FFFD if there is none.
func letter(x int64) string

// quotedLetter is for the verb q, and unicode for U.
func quotedLetter(x int64, f, w int32) string { return pad(quote(letter(x), "'", f), f, w) }

func quote(s, q string, f int32) string {
	if f&plus != 0 {
		return quoted(s, q, func(r rune) bool { return r >= ' ' && r < 0x7f })
	}
	return quoted(s, q, strconv.IsPrint)
}

func unicode(x int64, f, w, p int32) string {
	s := "U+" + zeros(unsigned(x), max(p, 4))
	if f&sharp != 0 && x >= 0 && x <= utf8.MaxRune && strconv.IsPrint(rune(x)) {
		s += " '" + letter(x) + "'"
	}
	return pad(s, f&^zero, w)
}

// unsigned gives the 64 bits of x in hexadecimal digits.
func unsigned(x int64) string

// decimal prints x with one of the verbs of strconv.FormatFloat.
func decimal(x float64, bits int, verb rune, f, w, p int32) string {
	s := strconv.FormatFloat(x, byte(verb), int(p), bits)
	sign := "+"
	if unitAt(s, 0) == '-' {
		sign, s = "-", after(s, 1)
	} else if unitAt(s, 0) == '+' {
		s = after(s, 1)
	}
	if f&(space|plus) == space && sign == "+" {
		sign = " "
	}
	if s == "Inf" || s == "NaN" {
		if s == "NaN" && f&(space|plus) == 0 {
			sign = ""
		}
		return pad(sign+s, f&^zero, w)
	}
	if f&sharp != 0 && verb != 'b' {
		s = pointed(s, verb, p)
	}
	if f&plus == 0 && sign == "+" {
		sign = ""
	}
	if f&(zero|minus) != zero {
		return pad(sign+s, f, w)
	}
	if sign != "" {
		w--
	}
	return sign + pad(s, f, w)
}

// pair prints a complex number. Each part has the width w, and the second one always a sign.
func pair(z complex128, bits int, verb rune, f, w, p int32) string {
	return "(" + decimal(real(z), bits, verb, f, w, p) + decimal(imag(z), bits, verb, f|plus, w, p) + "i)"
}

// pointed makes sure that s has a point, and does not lose the zeros at its end.
func pointed(s string, verb rune, p int32) string {
	digits := int32(0)
	switch verb {
	case 'g', 'G', 'x':
		digits = p
		if p < 0 {
			digits = 6
		}
	}
	head, tail := "", ""
	point, seen := false, false
	for _, c := range s {
		switch {
		case tail != "" || c == 'p' || c == 'P' || (c == 'e' || c == 'E') && verb != 'x' && verb != 'X':
			tail += string(c)
			continue
		case c == '.':
			point = true
		default:
			seen = seen || c != '0'
			if seen {
				digits--
			}
		}
		head += string(c)
	}
	if !point {
		if head == "0" {
			digits--
		}
		head += "."
	}
	for ; digits > 0; digits-- {
		head += "0"
	}
	return head + tail
}

// text is for the verb q, and hexadecimal for x and X.
func text(s string, f, w, p int32) string {
	s = first(s, p)
	if f&sharp != 0 && strconv.CanBackquote(s) {
		return pad("`"+s+"`", f, w)
	}
	return pad(quote(s, `"`, f), f, w)
}

func hexadecimal(b []byte, verb rune, f, w, p int32) string {
	s, before := "", ""
	if f&sharp != 0 {
		before = "0x"
	}
	for i, c := range b {
		if i == int(p) {
			break
		}
		if i == 0 {
			s = before
		} else if f&space != 0 {
			s += " " + before
		}
		s += zeros(based(int64(c), 16), 2)
	}
	if verb == 'X' {
		s = capital(s)
	}
	return pad(s, f, w)
}

func quoted(s, q string, shown func(r rune) bool) string
