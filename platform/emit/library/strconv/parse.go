//go:build goweb

package strconv

import "errors"

// What is wrong with a text that isn't a number, or not one that fits.
const (
	fine = iota
	tooLarge
	noNumber
	wrongBase
	wrongSize
)

func failed(fn, s string, what int) error {
	switch what {
	case fine:
		return nil
	case tooLarge:
		return rangeError(fn, s)
	}
	return syntaxError(fn, s)
}

func failedInt(fn, s string, base, bitSize, what int) error {
	switch what {
	case wrongBase:
		return &NumError{fn, s, errors.New("invalid base " + Itoa(base))}
	case wrongSize:
		return &NumError{fn, s, errors.New("invalid bit size " + Itoa(bitSize))}
	}
	return failed(fn, s, what)
}

func ParseBool(str string) (bool, error) {
	switch str {
	case "1", "t", "T", "true", "TRUE", "True":
		return true, nil
	case "0", "f", "F", "false", "FALSE", "False":
		return false, nil
	}
	return false, syntaxError("ParseBool", str)
}

func ParseUint(s string, base int, bitSize int) (uint64, error) {
	n, what := unsigned(s, base, bitSize)
	return n, failedInt("ParseUint", s, base, bitSize, what)
}

// Code that names the base 10 and the size 64 calls the same function as Atoi instead, see
// ../../print.go.
func ParseInt(s string, base int, bitSize int) (int64, error) {
	n, what := signedInt(s, base, bitSize)
	return n, failedInt("ParseInt", s, base, bitSize, what)
}

func signedInt(s string, base int, bitSize int) (int64, int) {
	digits, neg := CutPrefix(s, "-")
	if !neg {
		digits, _ = CutPrefix(s, "+")
	}
	n, what := unsigned(digits, base, bitSize)
	if what > tooLarge {
		return 0, what
	}
	if bitSize == 0 {
		bitSize = 64
	}
	limit := uint64(1) << (bitSize - 1)
	if neg {
		if n > limit {
			return -int64(limit), tooLarge
		}
		return -int64(n), fine
	}
	if n >= limit {
		return int64(limit - 1), tooLarge
	}
	return int64(n), fine
}

// unsigned reads one digit after the other, as Go does. So a number that is too large
// is found before a letter behind it that is no digit.
func unsigned(s string, base int, bitSize int) (uint64, int) {
	if s == "" {
		return 0, noNumber
	}
	free := base == 0 // The text says itself which base it has, and can have underscores.
	digits := s
	if free {
		base, digits = prefixed(s)
	} else if base < 2 || base > 36 {
		return 0, wrongBase
	}
	if bitSize == 0 {
		bitSize = 64
	} else if bitSize < 0 || bitSize > 64 {
		return 0, wrongSize
	}
	var n uint64
	largest := uint64(1)<<bitSize - 1
	before := largest / uint64(base) // the largest n that can have another digit
	for _, r := range digits {
		if r == '_' && free {
			continue
		}
		d := digit(r)
		if d >= base {
			return 0, noNumber
		}
		if n > before || uint64(d) > largest-n*uint64(base) {
			return largest, tooLarge
		}
		n = n*uint64(base) + uint64(d)
	}
	if free && !underscored(s) {
		return 0, noNumber
	}
	return n, fine
}

// digit gives what r stands for as a digit, and a large number if it is none.
func digit(r rune) int {
	switch {
	case '0' <= r && r <= '9':
		return int(r - '0')
	case 'a' <= r|32 && r|32 <= 'z':
		return int(r | 32 - 'a' + 10)
	}
	return 99
}

// prefixed gives the base that a text begins with, and the text behind it.
func prefixed(s string) (base int, digits string)

// underscored reports whether every underscore stands between two digits, or between the
// base and a digit.
func underscored(s string) bool

func ParseFloat(s string, bitSize int) (float64, error) {
	f, what := readFloat(s, bitSize == 32)
	return f, failed("ParseFloat", s, what)
}

// readFloat gives the float64 or, if single is true, the float32 that is nearest to s.
func readFloat(s string, single bool) (f float64, what int)

// ParseComplex goes the same way as Go's own, and so does readComplex.
func ParseComplex(s string, bitSize int) (complex128, error) {
	z, what := readComplex(s, bitSize == 64)
	return z, failed("ParseComplex", s, what)
}

func readComplex(s string, single bool) (complex128, int) {
	if t, ok := CutPrefix(s, "("); ok {
		if t, ok = CutSuffix(t, ")"); ok {
			s = t
		}
	}
	part := beginning(s)
	s, _ = CutPrefix(s, part)
	re, what := readFloat(part, single)
	switch {
	case what > tooLarge:
		return 0, noNumber
	case s == "":
		return complex(re, 0), what
	case s == "i":
		return complex(0, re), what
	}
	// The plus can have another sign behind it, but not another plus.
	next, plus := CutPrefix(s, "+")
	_, minus := CutPrefix(s, "-")
	_, wrong := CutPrefix(next, "+")
	part = beginning(next)
	next, _ = CutPrefix(next, part)
	im, more := readFloat(part, single)
	if !plus && !minus || wrong || next != "i" || more > tooLarge {
		return 0, noNumber
	}
	return complex(re, im), max(what, more)
}

// beginning gives the number that s begins with, if there is one.
func beginning(s string) string

func CutPrefix(s, prefix string) (string, bool)
func CutSuffix(s, suffix string) (string, bool)

func Unquote(s string) (string, error) {
	if out, ok := unquote(s); ok {
		return out, nil
	}
	return "", ErrSyntax
}

func QuotedPrefix(s string) (string, error) {
	if out := quotation(s); out != "" {
		return out, nil
	}
	return "", ErrSyntax
}

func UnquoteChar(s string, quote byte) (value rune, multibyte bool, tail string, err error) {
	value, multibyte, tail = unescape(s, quote)
	if value < 0 {
		return 0, false, "", ErrSyntax
	}
	return value, multibyte, tail, nil
}

// unquote gives what a quoted text stands for, quotation the quoted text that s begins
// with, and unescape the first letter of one. It is below zero if there is none.
func unquote(s string) (string, bool)
func quotation(s string) string
func unescape(s string, quote byte) (value rune, multibyte bool, tail string)
