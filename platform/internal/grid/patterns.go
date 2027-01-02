package main

// listPatterns lists the functions for package regexp: every method with every pattern and every
// text. Those whose names begin with pattern_ are in the page letters, too, with the texts that have
// no loose bytes. The others take texts apart by bytes, or need code that does.
func listPatterns() {
	patterns := []string{"p", "Patterns", "x", "Subjects"}
	add("pattern_find", patterns, `
		s.B(p.MatchString(x))
		s.T(p.FindString(x))
		s.T(ShowPlaces(p.FindStringIndex(x)))
		s.T(ShowTexts(p.FindStringSubmatch(x)))
		s.T(ShowPlaces(p.FindStringSubmatchIndex(x)))`)
	add("pattern_all", patterns, `
		for _, n := range []int{-1, 0, 1, 2, 3, 1 << 62, -1 << 63} {
			s.L(ShowTexts(p.FindAllString(x, n)) + ShowAll(p.FindAllStringIndex(x, n), ShowPlaces) + ShowTexts(p.Split(x, n)))
			s.L(ShowAll(p.FindAllStringSubmatch(x, n), ShowTexts) + ShowAll(p.FindAllStringSubmatchIndex(x, n), ShowPlaces))
		}`)
	add("regexp_replace", patterns, `
		for _, t := range Templates {
			s.L(p.ReplaceAllString(x, t))
		}
		s.T((*regexp.Regexp).ReplaceAllString(p, x, "$1."))
		s.T(p.ReplaceAllLiteralString(x, "$1$$"))
		s.T(p.ReplaceAllLiteralString(x, ""))`)
	add("pattern_template", patterns, `
		s.L(p.ReplaceAllString(x, "") + p.ReplaceAllString(x, "-") + p.ReplaceAllString(x, "$") + p.ReplaceAllString(x, "$$") + p.ReplaceAllString(x, "[$0]"))
		s.L(p.ReplaceAllString(x, "$1$2") + p.ReplaceAllString(x, "$2$1x") + p.ReplaceAllString(x, "${1}x") + p.ReplaceAllString(x, "${2}$${1}") + p.ReplaceAllString(x, "$one$two"))
		s.L(p.ReplaceAllString(x, "${one}é$two-") + p.ReplaceAllString(x, "$e_1") + p.ReplaceAllString(x, "$e_1é") + p.ReplaceAllString(x, "${e_1}é") + p.ReplaceAllString(x, "$01${01}"))
		s.L(p.ReplaceAllString(x, "$10") + p.ReplaceAllString(x, "$999999999") + p.ReplaceAllString(x, "$1000000000") + p.ReplaceAllString(x, "$ 1") + p.ReplaceAllString(x, "${1"))
		s.L(p.ReplaceAllString(x, "${}") + p.ReplaceAllString(x, "$}") + p.ReplaceAllString(x, "${ 1}") + p.ReplaceAllString(x, "$-") + p.ReplaceAllString(x, "$1$") + p.ReplaceAllString(x, "日$1本"))
		s.L(p.ReplaceAllString(x, "$1日") + p.ReplaceAllString(x, "$year/$month") + p.ReplaceAllString(x, "<b>$1</b>\n\"`+"`"+`\\"))`)
	add("pattern_func", patterns, `
		count := 0
		s.T(p.ReplaceAllStringFunc(x, func(m string) string {
			count++
			return "<" + strings.ToUpper(m) + "$1>"
		}))
		s.I(count)
		s.T(p.ReplaceAllStringFunc(x, func(string) string { return "" }))
		q := p.Copy()
		s.T(q.ReplaceAllStringFunc(x, func(m string) string {
			q.Longest()
			return m + "|"
		}))
		defer func() {
			s.B(recover() != nil)
			s.I(count)
		}()
		p.ReplaceAllStringFunc(x, func(m string) string {
			count--
			if count < 1 {
				panic(m)
			}
			return m
		})`)
	add("pattern_longest", patterns, `
		q := p.Copy()
		q.Longest()
		s.B(q.MatchString(x))
		s.T(q.FindString(x) + ShowPlaces(q.FindStringSubmatchIndex(x)))
		s.L(ShowTexts(q.FindAllString(x, -1)) + ShowAll(q.FindAllStringSubmatchIndex(x, -1), ShowPlaces) + ShowTexts(q.Split(x, -1)) + ShowAll(q.FindAllStringIndex(x, 2), ShowPlaces))
		s.T(q.ReplaceAllString(x, "<$1>"))
		s.T(p.FindString(x))`)
	add("pattern_about", []string{"p", "Patterns"}, `
		s.T(p.String())
		s.T(ShowTexts(p.SubexpNames()) + ShowPlaces([]int{p.NumSubexp(), p.SubexpIndex("one"), p.SubexpIndex("two"), p.SubexpIndex("e_1"), p.SubexpIndex("")}))
		s.B(p.Copy().String() == p.String() && p.Copy() != p)`)
	add("regexp_quote", []string{"x", "Subjects"}, `
		s.T(regexp.QuoteMeta(x))
		re, err := regexp.Compile("^(?:" + regexp.QuoteMeta(x) + ")$")
		s.B(err == nil && re.MatchString(x) && !re.MatchString(x+"x"))`)
	add("regexp_compiled", []string{"t", "PatternTexts", "x", "FewSubjects"}, `
		re, err := regexp.Compile(t)
		if err != nil {
			var wrong *syntax.Error
			s.B(errors.As(err, &wrong))
			s.T(err.Error() + "\n" + wrong.Code.String() + "\n" + wrong.Expr)
			ok, err := regexp.MatchString(t, x)
			s.T(fmt.Sprint(ok, err))
			ok, err = regexp.Match(t, []byte(x))
			s.T(fmt.Sprint(ok, err))
		} else {
			s.T(fmt.Sprintf("%v %d %q", re, re.NumSubexp(), re.SubexpNames()))
			s.L(fmt.Sprintf("%v %q %v %q %q", re.MatchString(x), re.FindAllStringSubmatch(x, -1), re.FindAllStringSubmatchIndex(x, -1), re.ReplaceAllString(x, "<$n$1>"), re.Split(x, 3)))
			re.Longest()
			s.L(fmt.Sprintf("%v %q %v", re, re.FindAllStringSubmatch(x, -1), re.FindStringSubmatchIndex(x)))
			ok, err := regexp.MatchString(t, x)
			s.T(fmt.Sprint(ok, err))
		}
		if re, err := regexp.CompilePOSIX(t); err != nil {
			s.T(err.Error())
		} else {
			s.L(fmt.Sprintf("%v %q %v", re, re.FindAllStringSubmatch(x, -1), re.FindAllStringSubmatchIndex(x, -1)))
		}
		if x == "" {
			other := regexp.MustCompile("x")
			s.T(fmt.Sprint(other.UnmarshalText([]byte(t)), other))
			for _, must := range []func(string) *regexp.Regexp{regexp.MustCompile, regexp.MustCompilePOSIX} {
				func() {
					defer func() { s.T(fmt.Sprint(recover())) }()
					s.T(must(t).String())
				}()
			}
		}`)
	add("pattern_known", []string{"x", "Subjects"}, `
		say := func(ok bool, err error) {
			s.B(ok)
			if wrong, ok := err.(*syntax.Error); ok {
				s.T(err.Error() + string(wrong.Code) + wrong.Expr)
			} else {
				s.B(err == nil)
			}
		}
		say(regexp.MatchString("^a", x))
		say(regexp.MatchString("(?i)É|k$", x))
		say(regexp.MatchString("a(b", x))
		say(regexp.Match("b$|^$", []byte(x)))
		say(regexp.Match("[z-a]", []byte(x)))
		for _, f := range []func() (*regexp.Regexp, error){
			func() (*regexp.Regexp, error) { return regexp.Compile("(a)|b") },
			func() (*regexp.Regexp, error) { return regexp.Compile("(?P<x>a)\\8") },
			func() (*regexp.Regexp, error) { return regexp.CompilePOSIX("a|ab|(b)") },
			func() (*regexp.Regexp, error) { return regexp.CompilePOSIX("\\d") },
			func() (*regexp.Regexp, error) { return regexp.Compile("a{1001}") },
			func() (*regexp.Regexp, error) { return regexp.Compile("(?P<x>a)(?P<y>b)") },
		} {
			re, err := f()
			say(re == nil, err)
			if err == nil {
				s.T(re.String() + ShowTexts(re.SubexpNames()) + ShowAll(re.FindAllStringSubmatch(x, -1), ShowTexts))
			}
		}`)

	add("regexp_shown", []string{"p", "Patterns"}, `
		s.T(fmt.Sprint(p, []*regexp.Regexp{p}))
		text, err := p.MarshalText()
		more, _ := p.AppendText([]byte("x"))
		s.T(fmt.Sprintf("%s %s %v", text, more, err))
		data, err := json.Marshal(map[string]any{"p": p, "q": *p, "r": struct{ R *regexp.Regexp }{p}})
		s.T(string(data) + fmt.Sprint(err))
		var q struct{ R *regexp.Regexp }
		s.T(fmt.Sprint(json.Unmarshal([]byte("{\"R\":"+strconv.Quote(p.String())+"}"), &q), q.R))`)

	add("regexp_bytes", patterns, `
		b := []byte(x + "\xa9\x80\x80")[:len(x)]
		s.B(p.Match(b))
		s.T(fmt.Sprintf("%q %v %q %v", p.Find(b), p.FindIndex(b), p.FindSubmatch(b), p.FindSubmatchIndex(b)))
		s.B(p.Find(b) == nil)
		s.B(p.FindIndex(b) == nil)
		s.B(p.FindSubmatch(b) == nil)
		for _, m := range p.FindSubmatch(b) {
			s.B(m == nil)
		}`)
	add("regexp_all_bytes", patterns, `
		for _, n := range []int{-1, 0, 1, 2, 3, 1 << 62} {
			b := []byte(x)
			c, d, e, f := p.FindAll(b, n), p.FindAllIndex(b, n), p.FindAllSubmatch(b, n), p.FindAllSubmatchIndex(b, n)
			s.L(fmt.Sprintf("%q %v %q %v %t %t %t %t", c, d, e, f, c == nil, d == nil, e == nil, f == nil))
			for i := range c {
				c[i] = append(c[i], '+')
				if len(c[i]) > 1 {
					c[i][0] = '-'
				}
			}
			s.L(fmt.Sprintf("%q %q %q", b, c, e))
		}`)
	add("regexp_replace_bytes", patterns, `
		b := []byte(x)
		for _, t := range Templates {
			s.L(fmt.Sprintf("%q", p.ReplaceAll(b, []byte(t))))
		}
		s.T(fmt.Sprintf("%q %q", p.ReplaceAllLiteral(b, []byte("$1$$")), p.ReplaceAllLiteral(b, nil)))
		s.B(p.ReplaceAllLiteral(b, nil) == nil)
		s.B(p.ReplaceAll(nil, b) == nil)`)
	add("regexp_func_bytes", patterns, `
		b := []byte(x)
		s.T(fmt.Sprintf("%q", p.ReplaceAllFunc(b, func(m []byte) []byte { return append([]byte{'<'}, m...) })))
		s.T(fmt.Sprintf("%q %q", p.ReplaceAllFunc(b, func(m []byte) []byte { return append(m, "ab"...) }), b))
		count := 0
		s.T(fmt.Sprintf("%q %q", p.ReplaceAllFunc(b, func(m []byte) []byte {
			if count++; count < len(b) {
				b[count] = "ab\xff\n"[count%4]
			}
			return m
		}), b))`)
	add("regexp_room", []string{"k", "1400", "i", "2"}, `
		if k > 45 && k%64 > 1 && k%53 > 2 {
			return
		}
		p := []*regexp.Regexp{regexp.MustCompile("a"), regexp.MustCompile("(a)(b)?")}[i]
		x := strings.Repeat("ab", k)
		b := []byte(x)
		s.T(fmt.Sprint(Free(p.FindAllString(x, -1)), Free(p.FindAllStringIndex(x, -1)), Free(p.FindAllStringSubmatch(x, -1)), Free(p.FindAllStringSubmatchIndex(x, -1))))
		s.T(fmt.Sprint(Free(p.FindAll(b, -1)), Free(p.FindAllIndex(b, -1)), Free(p.FindAllSubmatch(b, -1)), Free(p.FindAllSubmatchIndex(b, -1))))
		s.T(fmt.Sprint(Free(p.Split(x, -1)), Free(p.Split(x+"a", -1)), Free(p.Split(x, k/2)), Free(p.Split("b"+x, k))))`)
	add("regexp_room_groups", []string{"k", "40"}, `
		p := regexp.MustCompile("a" + strings.Repeat("(b?)", k))
		x := "aa" + strings.Repeat("b", k/2)
		s.T(fmt.Sprint(Free(p.FindStringSubmatchIndex(x)), Free(p.FindSubmatchIndex([]byte(x))), Free(p.FindStringSubmatch(x)), Free(p.FindSubmatch([]byte(x)))))
		m := p.FindAllStringSubmatchIndex(x, -1)
		s.T(fmt.Sprint(Free(m[0]), Free(m[1]), Free(p.SubexpNames())))`)
	add("regexp_expand", []string{"p", "Patterns", "x", "FewSubjects", "t", "Templates"}, `
		s.T(fmt.Sprintf("%q", p.Expand([]byte("^"), []byte(t), []byte(x), p.FindSubmatchIndex([]byte(x)))))
		s.T(fmt.Sprintf("%q", p.ExpandString(nil, t, x, p.FindStringSubmatchIndex(x))))`)
	add("regexp_expand_wrong", []string{"i", "12", "t", "Templates"}, `
		p := regexp.MustCompile("(?P<one>a)(?P<two>b)?")
		m := [][]int{nil, {}, {1}, {0, 1}, {0, 1, 1, 2, 0, 2}, {-1, 5, -1, -1}, {0, 1, 0, 9, 9, 9}, {1, 0, 1, 0}, {0, 3, -1, 3, 2, 3, 1, 1}, {0, 1, 2, 9}, {0, 0, 0, 0, 0, 0}, {0, 1, 7, 7}}[i]
		func() {
			defer func() { s.T(fmt.Sprint(recover())) }()
			s.T(fmt.Sprintf("%q", p.Expand(nil, []byte(t), []byte("aé"), m)))
		}()
		func() {
			defer func() { s.T(fmt.Sprint(recover())) }()
			s.T(fmt.Sprintf("%q", p.Expand(nil, []byte(t), nil, m)))
		}()
		s.T(fmt.Sprintf("%q", p.ExpandString([]byte{1}, t, "aé", m)))`)
	// Go looks at the number of matches first, and so finds none with a nil Regexp and the number 0.
	// And one without a pattern can stop with other words.
	add("regexp_nothing", []string{"i", "22", "k", "3"}, `
		p := []*regexp.Regexp{nil, new(regexp.Regexp), new(regexp.Regexp).Copy()}[k]
		if k == 0 && (i == 7 || i == 9) || k > 0 && (i == 6 || i == 8 || i == 10) {
			return
		}
		switch i {
		case 0:
			s.T(p.String())
		case 1:
			s.I(p.NumSubexp())
		case 2:
			s.I(len(p.SubexpNames()))
		case 3:
			s.I(p.SubexpIndex("a"))
		case 4:
			s.B(p.MatchString("a"))
		case 5:
			s.B(p.Match(nil))
		case 6:
			s.T(p.FindString("a"))
		case 7:
			s.I(len(p.FindAllString("a", 0)))
		case 8:
			s.I(len(p.FindAllString("a", 1)))
		case 9:
			s.I(len(p.Split("a", 0)))
		case 10:
			s.I(len(p.Split("a", -1)))
		case 11:
			s.T(p.ReplaceAllString("a", "b"))
		case 12:
			s.T(p.ReplaceAllLiteralString("", "b"))
		case 13:
			s.T(p.ReplaceAllStringFunc("a", strings.ToUpper))
		case 14:
			s.T(string(p.ReplaceAll([]byte("a"), nil)))
		case 15:
			p.Longest()
			s.T(p.String())
		case 16:
			s.T(p.Copy().String())
		case 17:
			s.I(len(p.FindStringSubmatch("a")))
		case 18:
			s.I(len(p.FindSubmatch(nil)))
		case 19:
			s.T(string(p.Expand(nil, []byte("$1x"), nil, nil)))
		case 20:
			s.T(fmt.Sprint(p.UnmarshalText([]byte("a+"))))
			s.T(p.FindString("aab"))
		case 21:
			s.T(fmt.Sprint(p))
		}`)
}
