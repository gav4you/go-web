//go:build goweb

package strconv

// The functions in this file and in quote.go go the same way as Go's own, see
// ../LICENSE. Only the digits of a number come from the browser, through the functions
// without a body.

func FormatBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func FormatInt(i int64, base int) string {
	if base < 2 || base > 36 {
		panic("strconv: illegal AppendInt/FormatInt base")
	}
	return based(i, base)
}

func FormatUint(i uint64, base int) string {
	if base < 2 || base > 36 {
		panic("strconv: illegal AppendInt/FormatInt base")
	}
	return basedUint(i, base)
}

// The digits of an integer. Both do the same in JavaScript.
func based(i int64, base int) string
func basedUint(i uint64, base int) string

func FormatFloat(f float64, fmt byte, prec, bitSize int) string {
	if bitSize == 32 {
		f = float64(float32(f))
	} else if bitSize != 64 {
		panic("strconv: illegal FormatFloat bitSize")
	}
	switch fmt {
	case 'b':
		return signed(f, func(f float64) string { return binary(f, bitSize) })
	case 'x':
		return signed(f, func(f float64) string { return hexadecimal(f, prec) })
	case 'X':
		return signed(f, func(f float64) string { return capital(hexadecimal(f, prec)) })
	case 'f':
		if prec < 0 {
			return plain(f, bitSize)
		}
		return decimal(f, prec)
	case 'e', 'E':
		return signed(f, func(f float64) string {
			s, e := digits(f, prec+1, bitSize)
			return scientific(s, e, fmt)
		})
	case 'g', 'G':
		return signed(f, func(f float64) string { return general(f, fmt-2, prec, bitSize) })
	}
	if f-f != 0 {
		return float(f)
	}
	if odd() {
		return string([]byte{'%', fmt})
	}
	return "%" + string(rune(fmt))
}

func FormatComplex(c complex128, fmt byte, prec, bitSize int) string {
	if bitSize != 64 && bitSize != 128 {
		panic("invalid bitSize")
	}
	bitSize >>= 1 // complex64 uses float32 internally

	// Check if imaginary part has a sign. If not, add one.
	im := FormatFloat(imag(c), fmt, prec, bitSize)
	if _, minus := CutPrefix(im, "-"); !minus {
		if _, plus := CutPrefix(im, "+"); !plus {
			im = "+" + im
		}
	}
	return "(" + FormatFloat(real(c), fmt, prec, bitSize) + im + "i)"
}

// odd reports whether the page can ask for a format that is no ordinary letter.
func odd() bool

// signed writes the sign of f and leaves the rest to write. NaN and the infinities are
// the same in every format.
func signed(f float64, write func(f float64) string) string {
	if f-f != 0 {
		return float(f)
	}
	if f < 0 || 1/f < 0 {
		return "-" + write(-f)
	}
	return write(f)
}

// decimal and plain are for the format f, with prec digits after the point and with as
// many as f needs. Code that names this format calls them directly, see ../../print.go.
func decimal(f float64, prec int) string {
	return signed(f, func(f float64) string { return fixed(f, prec) })
}

func plain(f float64, bitSize int) string {
	return signed(f, func(f float64) string { return positional(shortest(f, bitSize)) })
}

// general is for the formats g and G. letter is e or E.
func general(f float64, letter byte, prec, bitSize int) string {
	if prec == 0 {
		prec = 1
	}
	s, e := digits(f, prec, bitSize)
	most := 6
	if prec > 0 {
		most = prec
		s = trimmed(s)
		if n := size(s); prec > n && n > e {
			most = n
		}
	}
	if e < -4 || e >= most {
		return scientific(s, e, letter)
	}
	return positional(s, e)
}

// float writes f as short as possible, like the verb %v.
func float(f float64) string

// digits gives the first n digits of f, rounded, without a point. The first of them
// stands for 10 to the power of e. If n is not above zero, it is shortest.
func digits(f float64, n, bitSize int) (s string, e int)

// shortest gives as few digits as f needs to be read as the same number.
func shortest(f float64, bitSize int) (s string, e int)

// fixed gives f with prec digits after the point.
func fixed(f float64, prec int) string

// positional and scientific write digits without and with an exponent.
func positional(s string, e int) string
func scientific(s string, e int, letter byte) string

// For texts in ASCII: size counts the letters, trimmed takes away the zeros at the end,
// but not the first one, and capital makes the letters larger.
func size(s string) int
func trimmed(s string) string
func capital(s string) string

// binary writes f as ddddp±ddd.
func binary(f float64, bitSize int) string {
	top, least, exp := float64(1<<52), -1074, 0
	if bitSize == 32 {
		top, least = 1<<23, -149
	}
	for f < top && exp > least {
		f *= 2
		exp--
	}
	for f >= 2*top {
		f /= 2
		exp++
	}
	s := based(int64(f), 10) + "p"
	if exp >= 0 {
		s += "+"
	}
	return s + based(int64(exp), 10)
}

// hexadecimal writes f as 0x1.yyyyyyyyp±dd, where each y is a hexadecimal digit.
func hexadecimal(f float64, prec int) string {
	mant, exp := uint64(0), 0
	if f != 0 {
		for f >= 2 {
			f /= 2
			exp++
		}
		for f < 1 {
			f *= 2
			exp--
		}
		mant = uint64(f * (1 << 60)) // the first digit is bit 60
	}
	if prec >= 0 && prec < 15 {
		shift := uint(prec * 4)
		extra := (mant << shift) & (1<<60 - 1)
		mant >>= 60 - shift
		if extra|(mant&1) > 1<<59 {
			mant++
		}
		mant <<= 60 - shift
		if mant&(1<<61) != 0 {
			mant >>= 1
			exp++
		}
	}
	s := "0x" + based(int64(mant>>60&1), 10)
	mant <<= 4
	if prec > 0 || prec < 0 && mant != 0 {
		s += "."
		for i := 0; i < prec || prec < 0 && mant != 0; i++ {
			s += based(int64(mant>>60&15), 16)
			mant <<= 4
		}
	}
	s += "p"
	if exp < 0 {
		s += "-"
		exp = -exp
	} else {
		s += "+"
	}
	if exp < 10 {
		s += "0"
	}
	return s + based(int64(exp), 10)
}

func AppendBool(dst []byte, b bool) []byte { return append(dst, FormatBool(b)...) }

func AppendInt(dst []byte, i int64, base int) []byte { return append(dst, FormatInt(i, base)...) }

func AppendUint(dst []byte, i uint64, base int) []byte { return append(dst, FormatUint(i, base)...) }

func AppendFloat(dst []byte, f float64, fmt byte, prec, bitSize int) []byte {
	if bitSize != 32 && bitSize != 64 {
		panic("strconv: illegal AppendFloat bitSize")
	}
	return append(dst, FormatFloat(f, fmt, prec, bitSize)...)
}
