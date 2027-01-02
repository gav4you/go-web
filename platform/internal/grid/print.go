package main

import (
	"fmt"
	"strings"
)

// prints has the types whose values are printed with a format that is known when the
// page is built, in lists X and the name.
var prints = []string{
	"bool", "int", "int8", "Num", "int16", "int32", "int64", "uint8", "uint16", "uint32", "Word", "uint64", "uint", "Long", "uintptr", "float64", "float32", "Deg", "complex128", "complex64", "Wave", "string", "Tag",
	"error", "Pair", "pPair", "Text", "pText", "Point", "pPoint", "Code", "Form", "pForm", "Echo", "Both2", "Wrong", "Sides", "Hold", "Names", "Bytes", "Table", "Make", "Shape",
	"ints", "texts", "bytes", "three", "map", "rows", "anys", "errors", "func", "empty", "deep", "pints", "pmap", "ptwo", "pNames",
}

// how and verbs are the same as in package values.
var (
	how   = strings.Split(`,+,-,#, ,0,+#,# ,-0,+0,0 ,#0,+ ,8,-8,08,+8,+08, 08,#8,#08,#-8,20,-20,020,+-020,#020,# 020,1,.,.0,.1,.3,.8,.12,+.0,#.0,#.3,+.3, .3,8.3,-8.3,08.3,#8.3,+08.3,#+08.3,20.1,020.12,8.0,08.0,3.8`, ",")
	verbs = []rune("vdboOxXcqUeEfFgGstTwzyé!")
)

func listPrint() {
	add("any", []string{"x", "Show", "how", "How"}, `
		var text []string
		for _, verb := range Verbs {
			text = append(text, fmt.Sprintf("%"+how+string(verb), x))
		}
		s.L(strings.Join(text, "\n"))`)
	add("nil", []string{"x", "Nils"}, `
		var text []string
		for _, how := range How {
			text = append(text, fmt.Sprintf("%"+how+"p%"+how+"v%"+how+"x\n", x, x, x))
		}
		s.L(strings.Join(text, "\n"))`)
	add("odd", []string{"f", "Formats", "list", "Lists"}, `
		s.L(fmt.Sprintf(f, list...))
		s.L(string(fmt.Appendf([]byte(f), f, list...)))
		if !strings.Contains(f, "1000001") { // this many spaces
			s.E(fmt.Errorf(f, list...))
		}`)

	// The short way: a function for each type and verb, with all flags.
	for _, t := range prints {
		for i, verb := range verbs {
			var format, operands strings.Builder
			for _, h := range how {
				format.WriteString("%" + h + string(verb) + "\n")
				operands.WriteString(", x")
			}
			add(fmt.Sprintf("%s_%02d", t, i), one(t), fmt.Sprintf("s.L(fmt.Sprintf(%q%s))", format.String(), operands.String()))
		}
		add(t+"_print", append(one(t), "y", "X"+t), `
			s.T(fmt.Sprint(x))
			s.T(fmt.Sprint(x, y))
			s.T(fmt.Sprint(x, "a", y, 1, 2.5, nil, true, Tag("t"), y))
			s.T(fmt.Sprintln(x))
			s.T(fmt.Sprintln(x, y, "a", nil))
			s.T(string(fmt.Append(nil, x, y)))
			s.T(string(fmt.Appendln([]byte("b"), x, y)))
			s.E(fmt.Errorf("%v: %w", x, io.EOF))`)
	}
	// Bytes that are no letter at both ends of what is printed.
	add("torn", []string{"x", "Torn", "y", "Torn"}, `
		n, tag, list := len(x), Tag(y), []string{x, y}
		s.T(fmt.Sprintf("%s%s", x, y))
		s.T(fmt.Sprintf("%s%v%s", x, tag, x))
		s.T(fmt.Sprintf("%s\xa9%s\xc3%s", x, y, x))
		s.T(fmt.Sprintf("\xe6\x97%s\xa5", y))
		s.T(fmt.Sprintf("%d%s%d%s%t", n, x, n, y, n > 1))
		s.T(fmt.Sprintf("%s%q%s%x%s", x, y, x, y, x))
		s.T(fmt.Sprintf("%2s%-3s%.1s%.2s|", x, y, x, y))
		s.T(fmt.Sprintf("%v%s%v", list, x, list))
		s.T(fmt.Sprintf("%s%s%s", "a\xc3", x, "\xa9b"))
		s.T(fmt.Sprintf("%s%c%s", x, 'é', y))
		s.T(fmt.Sprintf(x+"%s%%"+y+"%d%s", y, n, x))
		s.T(fmt.Sprint(x, y, n, n, x))
		s.T(fmt.Sprint(tag, "\xa9", x))
		s.T(fmt.Sprintln(x, y))
		s.T(x + "a" + y + x)
		s.T("\xc3" + x + strconv.Itoa(n) + y + "\xa9")
		s.T(string(fmt.Appendf([]byte(x), "%s%s", y, x)))
		s.E(fmt.Errorf("%s%w", x, errors.New(y)))
		s.T(strconv.Quote(x) + x + strconv.Quote(y) + y)`)
	add("print_any", []string{"x", "Show", "y", "Show"}, "s.T(fmt.Sprint(x, y))\ns.T(fmt.Sprintln(x, y))")
	add("wrap", []string{"x", "Errors", "y", "Errors"}, `
		s.E(fmt.Errorf("a %w", x))
		s.E(fmt.Errorf("%w%w", x, y))
		s.E(fmt.Errorf("%v %w %d", x, y, 5))
		s.E(fmt.Errorf("%[2]w %[1]w", x, y))
		s.E(fmt.Errorf("%w %[1]w %v", x, y))
		s.B(errors.Is(fmt.Errorf("%w %w", x, y), y))
		s.B(errors.Is(fmt.Errorf("%v %w", x, y), x))
		s.E(fmt.Errorf("%5w|%-5w|%05w|%+w|% w|%.1w|%8.3w", x, y, x, y, x, y, x))
		s.B(errors.Is(fmt.Errorf("%5w|", x), x))
		s.E(errors.Unwrap(fmt.Errorf("%5.1w", x)))`)
	add("write", []string{"x", "Show", "room", "12"}, `
		p := &Sheet{Room: room}
		n, err := fmt.Fprint(p, x, room)
		s.I(n)
		s.E(err)
		n, err = fmt.Fprintf(p, "%v|%d", x, room)
		s.I(n)
		s.E(err)
		n, err = fmt.Fprintf(p, "%s", "ab")
		s.I(n)
		s.E(err)
		n, err = fmt.Fprintln(p)
		s.I(n)
		s.E(err)
		s.T(p.Got)`)

	// Numbers as texts, also for package strconv.
	for _, t := range integers {
		to, name := "int64", "Int"
		if !t.signed {
			to, name = "uint64", "Uint"
		}
		fixed := ""
		for _, base := range []int{2, 3, 8, 10, 16, 32, 36} {
			fixed += fmt.Sprintf("text = append(text, strconv.Format%s(%s(x), %d))\n", name, to, base)
		}
		add("base_"+t.name, one(t.name), fmt.Sprintf(`
			var text []string
			for base := 2; base <= 36; base++ {
				text = append(text, strconv.Format%[1]s(%[2]s(x), base))
				text = append(text, string(strconv.Append%[1]s([]byte("a"), %[2]s(x), base)))
			}
			s.T(strings.Join(text, " "))
			text = nil
			%[3]ss.T(strings.Join(text, " "))`, name, to, fixed))
	}
	add("base_odd", []string{"base", "[]int{-1, 0, 1, 2, 36, 37, 1 << 40}"}, "s.T(strconv.FormatInt(5, base))\ns.T(strconv.FormatUint(1<<40, base))")
	for _, bits := range []string{"64", "32"} {
		number := fmt.Sprintf("math.Float%sfrombits(uint%s(Bits(from*50 + k)))", bits, bits)
		add("float"+bits, []string{"from", "100"}, fmt.Sprintf(`
			var text []string
			for k := range 50 {
				x := %s
				for _, verb := range []byte("eEfgGbxX") {
					for _, p := range []int{-1, 0, 1, 2, 3, 6, 15, 16, 17, 18, 25} {
						text = append(text, strconv.FormatFloat(float64(x), verb, p, %s))
					}
				}
				text = append(text, fmt.Sprintln(x, -x, %s))
			}
			s.L(strings.Join(text, "\n"))`, number, bits, bits))
	}
	// Numbers next to a power of two have more room on one side, and halves are in the
	// middle between two texts.
	add("float64_twos", []string{"from", "64"}, `
		var text []string
		for k := range 32 {
			for d := range 3 {
				x := math.Float64frombits(uint64(from*32+k)<<52 + uint64(d) - 1)
				text = append(text, fmt.Sprintln(x, float32(x), strconv.FormatFloat(x, 'e', -1, 32), strconv.FormatFloat(x, 'e', 16, 64), strconv.FormatFloat(x, 'e', 14, 64), strconv.FormatFloat(x, 'f', 2, 64)))
			}
			x := math.Float64frombits(1 << k << (from % 21))
			text = append(text, fmt.Sprintln(x, strconv.FormatFloat(x, 'e', 5, 64)))
		}
		s.L(strings.Join(text, "\n"))`)
	add("float32_twos", []string{"exp", "256"}, `
		var text []string
		for d := range 5 {
			x := math.Float32frombits(uint32(exp)<<23 + uint32(d) - 2)
			text = append(text, fmt.Sprintln(x, strconv.FormatFloat(float64(x), 'e', 8, 32), strconv.FormatFloat(float64(x), 'e', 7, 32), strconv.FormatFloat(float64(x), 'f', -1, 32)))
		}
		s.L(strings.Join(text, "\n"))`)
	add("float_halves", []string{"from", "50", "p", "8"}, `
		var text []string
		for k := range 100 {
			x := float64(from*100+k) / 64
			text = append(text, strconv.FormatFloat(x, 'f', p, 64) + " " + strconv.FormatFloat(-x, 'e', p, 64) + " " + strconv.FormatFloat(x*1e10, 'g', p, 64) + " " + strconv.FormatFloat(x*0x1p60, 'g', p+15, 64))
			text = append(text, fmt.Sprintf("%.0f %.1f %.2f %.3e %.4g %8.2f|\n", x, x, x, x, x, x))
		}
		s.L(strings.Join(text, "\n"))`)
	tens := ""
	for e := -323; e <= 308; e++ {
		tens += fmt.Sprintf("1e%d, ", e)
	}
	add("float_tens", []string{"d", "10"}, `
		var text []string
		for _, x := range []float64{`+tens+`} {
			x *= float64(d + 1)
			text = append(text, fmt.Sprintln(x, strconv.FormatFloat(x, 'f', -1, 64), strconv.FormatFloat(x, 'g', 17, 64), strconv.FormatFloat(x, 'e', d, 64)))
		}
		s.L(strings.Join(text, "\n"))`)
	add("float_odd", []string{"x", "Xfloat64", "bits", "[]int{64, 32, 0, 16, 128}", "verb", "[]byte{'f', 'g', 'q', '%', 0, 255}"}, "s.T(strconv.FormatFloat(x, verb, -1, bits))\ns.T(strconv.FormatFloat(x, verb, 3, bits))\ns.T(string(strconv.AppendFloat([]byte(\"a\"), x, verb, 2, bits)))")
	add("complex", []string{"z", "Waves", "verb", `[]byte("eEfFgGbxXq")`}, "WriteComplex(s, z, verb)")
	add("complex_size", []string{"size", "[]int{128, 64, 0, 32, 127, 256, -1}"}, "s.T(strconv.FormatComplex(1.1-2i, 'g', -1, size))")
	add("bool", []string{"x", "Xbool"}, "s.T(strconv.FormatBool(x))\ns.T(string(strconv.AppendBool([]byte(\"a\"), x)))")

	// Every letter, and texts with several.
	add("letters", []string{"block", "0x111"}, `
		var text []string
		for r := rune(block) << 12; r < rune(block+1)<<12; r++ {
			text = append(text, strconv.QuoteRune(r) + strconv.QuoteRuneToASCII(r) + strconv.QuoteRuneToGraphic(r))
			if strconv.IsPrint(r) {
				text = append(text, "p")
			}
			if strconv.IsGraphic(r) {
				text = append(text, "g")
			}
		}
		s.L(strings.Join(text, "\n"))`)
	add("letters_odd", []string{"r", "Runes"}, `
		s.T(strconv.QuoteRune(r))
		s.T(strconv.QuoteRuneToASCII(r))
		s.T(strconv.QuoteRuneToGraphic(r))
		s.B(strconv.IsPrint(r))
		s.B(strconv.IsGraphic(r))
		s.T(fmt.Sprintf("%c|%q|%+q|%#q|%U|%#U|%#.6U", r, r, r, r, r, r, r))
		s.T(string(strconv.AppendQuoteRune([]byte("a"), r)))
		s.T(string(strconv.AppendQuoteRuneToASCII([]byte("a"), r)))
		s.T(string(strconv.AppendQuoteRuneToGraphic([]byte("a"), r)))`)
	add("quote", []string{"x", "Xstring", "y", "Xstring"}, `
		x += y
		s.T(strconv.Quote(x))
		s.T(strconv.QuoteToASCII(x))
		s.T(strconv.QuoteToGraphic(x))
		s.B(strconv.CanBackquote(x))
		s.T(string(strconv.AppendQuote([]byte("a"), x)))
		s.T(string(strconv.AppendQuoteToASCII([]byte("a"), x)))
		s.T(string(strconv.AppendQuoteToGraphic([]byte("a"), x)))
		s.T(fmt.Sprintf("%q %+q %#q %#+q %x % X %.2q %.3s %6.2s|", x, x, x, x, x, x, x, x, x))`)

	listParse()
}
