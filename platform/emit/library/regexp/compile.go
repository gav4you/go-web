//go:build goweb

package regexp

import (
	"regexp/syntax"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func Compile(expr string) (*Regexp, error)      { return compile(expr, syntax.Perl, false) }
func CompilePOSIX(expr string) (*Regexp, error) { return compile(expr, syntax.POSIX, true) }

func MustCompile(str string) *Regexp      { return must("Compile", str, syntax.Perl, false) }
func MustCompilePOSIX(str string) *Regexp { return must("CompilePOSIX", str, syntax.POSIX, true) }

func must(name, str string, mode syntax.Flags, longest bool) *Regexp {
	re, err := compile(str, mode, longest)
	if err != nil {
		quoted := strconv.Quote(str)
		if strconv.CanBackquote(str) {
			quoted = "`" + str + "`"
		}
		panic("regexp: " + name + "(" + quoted + "): " + err.Error())
	}
	return re
}

func MatchString(pattern string, s string) (matched bool, err error) {
	re, err := Compile(pattern)
	if err != nil {
		return false, err
	}
	return re.MatchString(s), nil
}

func Match(pattern string, b []byte) (matched bool, err error) {
	re, err := Compile(pattern)
	if err != nil {
		return false, err
	}
	return re.Match(b), nil
}

func (re *Regexp) UnmarshalText(text []byte) error {
	other, err := Compile(string(text))
	if err != nil {
		return err
	}
	*re = *other
	return nil
}

func compile(expr string, mode syntax.Flags, longest bool) (*Regexp, error) {
	re, err := syntax.Parse(expr, mode)
	if err != nil {
		return nil, err
	}
	names := re.CapNames()
	prog, err := syntax.Compile(re.Simplify())
	if err != nil {
		return nil, err
	}
	return &Regexp{expr, translated(prog), names, longest}, nil
}

// A step is an element of a program, see ../../patterns.go.
type step func()

func oneOf(ends []rune) step // a letter of a class, which has the first and the last one of each part
func ways(x, y int) step     // go on x steps further, or y
func note(n int) step        // a place, a condition or a match
func together(l []step, ahead string) program

// translated makes two steps of each instruction. The second one leads to the next instruction.
func translated(p *syntax.Prog) program {
	var list []step
	first := 1 // the place of the first instruction
	to := func(pc uint32) int { return first + 2*int(pc) - len(list) }
	both := func(x, y uint32) { list = append(list, ways(to(x), to(y))) }
	if p.StartCond()&syntax.EmptyBeginText != 0 {
		list = append(list, note(-1))
		first = 2
	}
	both(uint32(p.Start), uint32(p.Start))
	for _, in := range p.Inst {
		next := in.Out
		switch in.Op {
		case syntax.InstAlt, syntax.InstAltMatch:
			both(in.Out, in.Arg)
		case syntax.InstCapture:
			list = append(list, note(int(in.Arg)))
		case syntax.InstEmptyWidth:
			list = append(list, note(condition(syntax.EmptyOp(in.Arg))))
		case syntax.InstMatch:
			list = append(list, note(0))
		case syntax.InstNop:
			both(in.Out, in.Out)
		case syntax.InstRuneAny:
			list = append(list, oneOf([]rune{0, unicode.MaxRune}))
		case syntax.InstRuneAnyNotNL:
			list = append(list, oneOf([]rune{0, '\n' - 1, '\n' + 1, unicode.MaxRune}))
		default: // also for InstFail, which has no letters
			list = append(list, oneOf(letters(&in)))
		}
		both(next, next)
	}
	return together(list, ahead(p))
}

func condition(op syntax.EmptyOp) int {
	switch op {
	case syntax.EmptyBeginText:
		return -1
	case syntax.EmptyEndText:
		return -2
	case syntax.EmptyBeginLine:
		return -3
	case syntax.EmptyEndLine:
		return -4
	case syntax.EmptyWordBoundary:
		return -5
	}
	return -6
}

// These four are the same in ../../patterns.go, which says what they are for.
func ahead(p *syntax.Prog) string {
	if p.StartCond()&syntax.EmptyBeginText != 0 {
		return "" // only the first place counts
	}
	if text, _ := p.Prefix(); text != "" {
		return QuoteMeta(text)
	}
	var sets [2]string // the first letters of a match, and those that only count at the beginning of a line
	usual := 0
	seen := make([]bool, 2*len(p.Inst))
	for open := []int{2 * p.Start}; len(open) > 0; {
		at := open[len(open)-1]
		open = open[:len(open)-1]
		if seen[at] {
			continue
		}
		seen[at] = true
		in, line := p.Inst[at/2], at%2
		switch in.Op {
		case syntax.InstMatch, syntax.InstRuneAny, syntax.InstRuneAnyNotNL:
			return ""
		case syntax.InstAlt, syntax.InstAltMatch:
			open = append(open, 2*int(in.Arg)+line)
		case syntax.InstEmptyWidth:
			if syntax.EmptyOp(in.Arg)&(syntax.EmptyBeginText|syntax.EmptyBeginLine) != 0 {
				line = 1
			}
		case syntax.InstRune, syntax.InstRune1:
			list := letters(&in)
			for i := 0; i < len(list); i += 2 {
				sets[line] += firstUnits(list[i], list[i+1])
				if line == 0 {
					usual += max(0, int(min(list[i+1], 'z')-max(list[i], 'a'))+1)
				}
			}
			continue
		case syntax.InstFail:
			continue
		}
		open = append(open, 2*int(in.Out)+line)
	}
	if usual > 13 {
		return "" // more than half of the small letters
	}
	var list []string
	if sets[0] != "" {
		list = append(list, "["+sets[0]+"]")
	}
	if !strings.Contains(sets[0], sets[1]) {
		list = append(list, "^["+sets[1]+"]")
	}
	return strings.Join(list, "|")
}

func firstUnits(from, to rune) string {
	list := ""
	if to >= utf8.RuneError {
		list = `\ud800-\udfff`
	}
	to = min(to, 0xffff)
	if from>>11 == 27 { // the program takes no halves, see classText
		from = 0xe000
	}
	if to>>11 == 27 {
		to = 0xd7ff
	}
	if from < to {
		list += unit(from) + "-"
	}
	if from <= to {
		list += unit(to)
	}
	return list
}

func unit(c rune) string {
	if c == '-' {
		return `\-`
	}
	return QuoteMeta(string(c))
}

func letters(in *syntax.Inst) []rune {
	if len(in.Rune) != 1 {
		return in.Rune
	}
	r := in.Rune[0]
	list := []rune{r, r}
	if syntax.Flags(in.Arg)&syntax.FoldCase != 0 {
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			list = append(list, f, f)
		}
		slices.Sort(list)
	}
	return list
}
