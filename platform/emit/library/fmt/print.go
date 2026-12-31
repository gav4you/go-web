//go:build goweb

package fmt

// pp prints with a format that isn't known when the page is built, and with flags. It
// has the name that it has in Go, because %T shows that.
type pp struct {
	buf     string
	f, w, p int32 // see format.go

	reordered bool // the format says which argument it wants, and good says that there is one
	good      bool
	again     bool // it prints what a method panicked with
	erroring  bool // the verb is wrong, and methods don't count
	wrapping  bool // the verb w is allowed
	wrapped   []int
}

func (p *pp) Width() (int, bool)     { return known(p.w) }
func (p *pp) Precision() (int, bool) { return known(p.p) }

func known(n int32) (int, bool) { return int(max(n, 0)), n >= 0 }

func (p *pp) Flag(b int) bool {
	switch b {
	case '-':
		return p.f&minus != 0
	case '+':
		return p.f&(plus|plusV) != 0
	case '#':
		return p.f&(sharp|sharpV) != 0
	case ' ':
		return p.f&space != 0
	case '0':
		return p.f&zero != 0
	}
	return false
}

func (p *pp) Write(b []byte) (int, error) {
	p.buf += string(b)
	return len(b), nil
}

func (p *pp) WriteString(s string) (int, error) {
	p.buf += s
	return len(s), nil
}

func (p *pp) add(s string) { p.buf += s }

func (p *pp) clear() { p.f, p.w, p.p = 0, -1, -1 }

func FormatString(state State, verb rune) string {
	s := "%"
	for _, c := range " +-#0" {
		if state.Flag(int(c)) {
			s += string(c)
		}
	}
	if w, ok := state.Width(); ok {
		s += based10(w)
	}
	if p, ok := state.Precision(); ok {
		s += "." + based10(p)
	}
	return s + string(verb)
}

func based10(n int) string { return based(int64(n), 10) }

func Sprintf(format string, a ...any) string {
	p := &pp{w: -1, p: -1}
	p.printf(format, a)
	return p.buf
}

// nameOf is for the verb T.
func nameOf(x any) string {
	if x == nil {
		return "<nil>"
	}
	return typeOf(x)
}

// format prints x with one verb of a format that is known, but not simple.
func format(x any, verb rune, f, w, prec int32) string {
	p := &pp{f: f, w: w, p: prec, wrapping: true} // of others than Errorf, w is no known format
	p.arg(x, verb)
	return p.buf
}

func (p *pp) printf(format string, a []any) {
	end := size(format)
	n := 0         // the next argument
	after := false // an index such as [3] was just there
	for i := int32(0); i < end; {
		p.good = true
		from := i
		for i < end && unitAt(format, i) != '%' {
			i++
		}
		p.add(portion(format, from, i))
		if i >= end {
			break
		}
		i++
		p.clear()
	flags:
		for ; i < end; i++ {
			switch unitAt(format, i) {
			case '#':
				p.f |= sharp
			case '0':
				p.f |= zero
			case '+':
				p.f |= plus
			case '-':
				p.f |= minus
			case ' ':
				p.f |= space
			default:
				break flags
			}
		}
		n, i, after = p.index(n, format, i, len(a))
		if i < end && unitAt(format, i) == '*' {
			i++
			ok := false
			p.w, ok, n = amount(a, n)
			if !ok {
				p.buf += "%!(BADWIDTH)"
			} else if p.w < 0 {
				p.w = -p.w
				p.f = p.f&^zero | minus
			}
			after = false
		} else {
			p.w, i = number(format, i, end)
			if after && p.w >= 0 {
				p.good = false
			}
		}
		if i+1 < end && unitAt(format, i) == '.' {
			i++
			if after {
				p.good = false
			}
			n, i, after = p.index(n, format, i, len(a))
			if i < end && unitAt(format, i) == '*' {
				i++
				ok := false
				p.p, ok, n = amount(a, n)
				if !ok || p.p < 0 {
					p.p = -1
					p.buf += "%!(BADPREC)"
				}
				after = false
			} else {
				p.p, i = number(format, i, end)
				p.p = max(p.p, 0)
			}
		}
		if !after {
			n, i, after = p.index(n, format, i, len(a))
		}
		if i >= end {
			p.buf += "%!(NOVERB)"
			break
		}
		verb := pointAt(format, i)
		i++
		if verb > 0xffff {
			i++
		}
		switch {
		case verb == '%':
			p.buf += "%"
		case !p.good:
			p.buf += "%!" + string(verb) + "(BADINDEX)"
		case n >= len(a):
			p.buf += "%!" + string(verb) + "(MISSING)"
		default:
			switch verb {
			case 'w':
				p.wrapped = append(p.wrapped, n)
				fallthrough
			case 'v':
				p.f = p.f&^(sharp|plus) | p.f&(sharp|plus)<<4 // to sharpV and plusV
			}
			p.arg(a[n], verb)
			n++
		}
	}
	if !p.reordered && n < len(a) {
		p.clear()
		p.buf += "%!(EXTRA "
		for i, x := range a[n:] {
			if i > 0 {
				p.buf += ", "
			}
			if x == nil {
				p.buf += "<nil>"
			} else {
				p.buf += typeOf(x) + "="
				p.arg(x, 'v')
			}
		}
		p.buf += ")"
	}
}

// number reads digits, and gives -1 if there are none.
func number(s string, i, end int32) (int32, int32) {
	n := int32(-1)
	for i < end {
		c := unitAt(s, i)
		if c < '0' || c > '9' {
			break
		}
		if n > 1e6 {
			return -1, end
		}
		n = max(n, 0)*10 + int32(c-'0')
		i++
	}
	return n, i
}

// amount gives argument n for a width or a precision.
func amount(a []any, n int) (int32, bool, int) {
	if n >= len(a) {
		return -1, false, n
	}
	if x := a[n]; x != nil && (kindOf(x) == anInt || kindOf(x) == aUint) {
		if i := asInt(x); i >= -1e6 && i <= 1e6 {
			return int32(i), true, n + 1
		}
	}
	return -1, false, n + 1
}

// index reads the number of an argument in square brackets, if there is one.
func (p *pp) index(n int, format string, i int32, args int) (int, int32, bool) {
	end := size(format)
	if i >= end || unitAt(format, i) != '[' {
		return n, i, false
	}
	p.reordered = true
	for j := i + 1; j < end && end-i >= 3; j++ {
		if unitAt(format, j) != ']' {
			continue
		}
		k, next := number(format, i+1, j)
		ok := k >= 0 && next == j
		if ok && k > 0 && int(k) <= args {
			return int(k) - 1, j + 1, true
		}
		p.good = false
		return n, j + 1, ok
	}
	p.good = false
	return n, i + 1, false
}

func typeOf(x any) string

func (p *pp) arg(x any, verb rune) {
	switch {
	case x == nil:
		if verb == 'T' || verb == 'v' {
			p.pad("<nil>")
		} else {
			p.bad(nil, verb)
		}
	case verb == 'T':
		p.pad(first(typeOf(x), p.p))
	case verb == 'p':
		p.pointer(x, verb)
	case !p.methods(x, verb):
		p.value(x, verb, false, open)
	}
}

func (p *pp) pad(s string) { p.add(pad(s, p.f, p.w)) }

// bad says that verb is wrong for x.
func (p *pp) bad(x any, verb rune) {
	p.erroring = true
	p.buf += "%!" + string(verb) + "("
	if x == nil {
		p.buf += "<nil>"
	} else {
		p.buf += typeOf(x) + "="
		p.value(x, 'v', false, open)
	}
	p.buf += ")"
	p.erroring = false
}

// methods prints x with a method that it has for that, if there is one.
func (p *pp) methods(x any, verb rune) bool {
	if p.erroring {
		return false
	}
	if verb == 'w' {
		if typeOf(x) == "[]uint8" {
			return false // Go looks at each byte
		}
		if _, ok := x.(error); !ok || !p.wrapping {
			p.bad(x, verb)
			return true
		}
		verb = 'v'
	}
	if formats() {
		if y, ok := x.(Formatter); ok {
			s, _ := p.call(x, verb, "Format", func() string {
				y.Format(p, verb)
				return ""
			})
			p.buf += s
			return true
		}
	}
	if p.f&sharpV != 0 {
		if y, ok := x.(GoStringer); ok {
			s, ok := p.call(x, verb, "GoString", y.GoString)
			if ok {
				p.pad(first(s, p.p))
			} else {
				p.buf += s
			}
			return true
		}
		return false
	}
	switch verb {
	case 'v', 's', 'x', 'X', 'q':
		var s string
		var ok bool
		switch y := x.(type) {
		case error:
			s, ok = p.call(x, verb, "Error", y.Error)
		case Stringer:
			s, ok = p.call(x, verb, "String", y.String)
		default:
			return false
		}
		if ok {
			p.text(x, s, verb)
		} else {
			p.buf += s
		}
		return true
	}
	return false
}

func (p *pp) call(x any, verb rune, method string, f func() string) (string, bool) {
	s, ok := call(x, verb, method, false, func(x any) string {
		return plain(x, 'v', nil, false, open, true)
	}, f)
	if !ok && !isNilPointer(x) {
		// After a panic, Go still knows that there was a width, but takes it for 0.
		p.w, p.p = min(p.w, 0), min(p.p, 0)
	}
	return s, ok
}

// value prints x without its methods, unless it is inside something else.
func (p *pp) value(x any, verb rune, deep bool, access int32) {
	if deep && access == open && p.methods(x, verb) {
		return
	}
	kind := kindOf(x)
	if complexes() {
		if kind > aByteSlice {
			p.float(x, kind, verb)
			return
		}
	}
	switch kind {
	case aBool:
		if verb == 't' || verb == 'v' {
			p.pad(word(x))
		} else {
			p.bad(x, verb)
		}
	case anInt, aUint:
		p.integer(x, verb, kind == aUint)
	case aFloat32, aFloat64:
		p.float(x, kind, verb)
	case aString:
		p.text(x, asText(x), verb)
	case aPointer:
		if !deep && !isNilPointer(x) {
			if to := leadsTo(x); to != nil {
				p.buf += "&"
				p.value(to, verb, true, access)
				return
			}
		}
		p.pointer(x, verb)
	case aFunc:
		p.pointer(x, verb)
	default:
		p.list(x, kind, verb, deep, access)
	}
}

func (p *pp) integer(x any, verb rune, unsigned bool) {
	i := asInt(x)
	switch verb {
	case 'v':
		if p.f&sharpV != 0 && unsigned {
			p.hexadecimal(i, true)
			return
		}
		fallthrough
	case 'd', 'b', 'o', 'O', 'x', 'X':
		p.add(integer(i, verb, p.f, p.w, p.p))
	case 'c':
		p.pad(letter(i))
	case 'q':
		p.add(quotedLetter(i, p.f, p.w))
	case 'U':
		p.add(unicode(i, p.f, p.w, p.p))
	default:
		p.bad(x, verb)
	}
}

// hexadecimal prints an address or a number of a type without a sign.
func (p *pp) hexadecimal(i int64, before bool) {
	f := p.f &^ sharp
	if before {
		f |= sharp
	}
	p.add(integer(i, 'x', f, p.w, p.p))
}

// float prints a float or a complex number.
func (p *pp) float(x any, kind int32, verb rune) {
	prec := int32(-1)
	switch verb {
	case 'v':
		verb = 'g'
	case 'b', 'g', 'G', 'x', 'X':
	case 'e', 'E', 'f':
		prec = 6
	case 'F':
		verb, prec = 'f', 6
	default:
		p.bad(x, verb)
		return
	}
	if p.p >= 0 {
		prec = p.p
	}
	bits := 64
	if kind == aFloat32 || kind == aComplex64 {
		bits = 32
	}
	if complexes() {
		if kind > aByteSlice {
			p.add(pair(asComplex(x), bits, verb, p.f, p.w, prec))
			return
		}
	}
	p.add(decimal(asFloat(x), bits, verb, p.f, p.w, prec))
}

// text prints s, which is x or what a method of x returned.
func (p *pp) text(x any, s string, verb rune) {
	switch verb {
	case 'v', 's':
		if p.f&sharpV == 0 {
			p.pad(first(s, p.p))
			return
		}
		fallthrough
	case 'q':
		p.add(text(s, p.f, p.w, p.p))
	case 'x', 'X':
		p.add(hexadecimal([]byte(s), verb, p.f, p.w, p.p))
	default:
		p.bad(x, verb)
	}
}

func (p *pp) pointer(x any, verb rune) {
	switch kindOf(x) {
	case aFunc, aPointer, aMap, aSlice, aByteSlice:
	default:
		p.bad(x, verb)
		return
	}
	at := addressOf(x)
	before := p.f&sharp == 0
	switch verb {
	case 'v':
		if p.f&sharpV != 0 {
			p.buf += "(" + typeOf(x) + ")("
			if at == 0 {
				p.buf += "nil"
			} else {
				p.hexadecimal(at, true)
			}
			p.buf += ")"
		} else if at == 0 {
			p.pad("<nil>")
		} else {
			p.hexadecimal(at, before)
		}
	case 'p':
		p.hexadecimal(at, before)
	case 'b', 'o', 'd', 'x', 'X':
		p.add(integer(at, verb, p.f, p.w, p.p))
	default:
		p.bad(x, verb)
	}
}

// faceName gives the interface type of part i of x, for %#v.
func faceName(x any, i int) string

func (p *pp) list(x any, kind int32, verb rune, deep bool, access int32) {
	if kind == aByteSlice || kind == aByteArray {
		switch verb {
		case 's':
			p.pad(first(string(asBytes(x)), p.p))
			return
		case 'q':
			p.add(text(string(asBytes(x)), p.f, p.w, p.p))
			return
		case 'x', 'X':
			p.add(hexadecimal(asBytes(x), verb, p.f, p.w, p.p))
			return
		}
	}
	code := p.f&sharpV != 0
	between, end := " ", "]"
	switch {
	case code:
		name := typeOf(x)
		if name == "[]uint8" && !deep && verb != 'w' {
			name = "[]byte"
		}
		p.buf += name
		if kind != aStruct && kind != anArray && kind != aByteArray && addressOf(x) == 0 {
			p.buf += "(nil)"
			return
		}
		p.buf += "{"
		between, end = ", ", "}"
	case kind == aStruct:
		p.buf += "{"
		end = "}"
	case kind == aMap:
		p.buf += "map["
	default:
		p.buf += "["
	}
	for i, y := range partsOf(x) {
		if i > 0 {
			if kind == aMap && i%2 == 1 {
				p.buf += ":"
			} else {
				p.buf += between
			}
		}
		inner := access
		if kind == aStruct {
			if p.f&(plusV|sharpV) != 0 {
				p.buf += fieldName(x, i) + ":"
			}
			if access != hidden {
				inner = accessTo(x, i)
			}
		} else if access != open {
			inner = hidden
		}
		if y != nil {
			p.value(y, verb, true, inner)
		} else if code {
			if kind == aMap {
				i %= 2 // a key or a value
			}
			p.buf += faceName(x, i) + "(nil)"
		} else {
			p.buf += "<nil>"
		}
	}
	p.buf += end
}
