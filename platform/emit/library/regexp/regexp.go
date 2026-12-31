//go:build goweb

// Package regexp finds what Go's regexp finds, with much less code. goweb translates the
// patterns that stand in the page's code when it builds the page, see ../../patterns.go. For all
// others, compile.go does the same in the page.
package regexp

import (
	"regexp/syntax"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Regexp struct {
	expr    string
	find    program
	names   []string // of the groups. The first one stands for the whole match, and has none
	longest bool
}

// A program looks for a match. Only the functions without a body know what it is.
type program func()

// known returns the Regexp for a pattern that goweb has translated, and named one that has groups
// with names. groups counts the whole match, too.
func known(expr string, find program, groups int, longest bool) *Regexp {
	return &Regexp{expr, find, make([]string, groups), longest}
}

func named(expr string, find program, names []string, longest bool) *Regexp {
	return &Regexp{expr, find, names, longest}
}

// These three are Compile, MatchString and Match for such a pattern, and wrong is what is wrong with
// one that goweb couldn't translate.
func compiled(re *Regexp) (*Regexp, error)             { return re, nil }
func matchedText(find program, s string) (bool, error) { return matched(find, s), nil }
func matchedBytes(find program, b []byte) (bool, error) {
	return foundIn(find, false, b, 0, 0) != nil, nil
}

func wrong(code, expr string) error {
	return &syntax.Error{Code: syntax.ErrorCode(code), Expr: expr}
}
func notCompiled(err error) (*Regexp, error) { return nil, err }
func notMatched(err error) (bool, error)     { return false, err }

func (re *Regexp) String() string { return re.expr }

func (re *Regexp) Copy() *Regexp {
	other := *re
	return &other
}

func (re *Regexp) Longest() { re.longest = true }

func (re *Regexp) NumSubexp() int { return max(0, len(re.names)-1) }

func (re *Regexp) SubexpNames() []string { return re.names }

func (re *Regexp) SubexpIndex(name string) int {
	if name != "" {
		for i, s := range re.names {
			if s == name {
				return i
			}
		}
	}
	return -1
}

func (re *Regexp) AppendText(b []byte) ([]byte, error) { return append(b, re.expr...), nil }
func (re *Regexp) MarshalText() ([]byte, error)        { return re.AppendText(nil) }

func matched(find program, s string) bool
func foundText(find program, longest bool, s string) string
func foundTexts(find program, longest bool, s string, n int) []string
func foundGroups(find program, longest bool, s string, groups int) []string
func foundAllGroups(find program, longest bool, s string, groups, n int) [][]string
func foundPlaces(find program, longest bool, s string, groups int) []int
func foundAllPlaces(find program, longest bool, s string, groups, n int) [][]int

func (re *Regexp) MatchString(s string) bool { return matched(re.find, s) }

func (re *Regexp) FindString(s string) string { return foundText(re.find, re.longest, s) }

func (re *Regexp) FindAllString(s string, n int) []string {
	return foundTexts(re.find, re.longest, s, n)
}

func (re *Regexp) FindStringSubmatch(s string) []string {
	return foundGroups(re.find, re.longest, s, len(re.names))
}

func (re *Regexp) FindAllStringSubmatch(s string, n int) [][]string {
	return foundAllGroups(re.find, re.longest, s, len(re.names), n)
}

func (re *Regexp) FindStringIndex(s string) []int { return foundPlaces(re.find, re.longest, s, 1) }

func (re *Regexp) FindAllStringIndex(s string, n int) [][]int {
	return foundAllPlaces(re.find, re.longest, s, 1, n)
}

func (re *Regexp) FindStringSubmatchIndex(s string) []int {
	return foundPlaces(re.find, re.longest, s, len(re.names))
}

func (re *Regexp) FindAllStringSubmatchIndex(s string, n int) [][]int {
	return foundAllPlaces(re.find, re.longest, s, len(re.names), n)
}

func (re *Regexp) Split(s string, n int) []string {
	return splitAt(re.find, re.longest, s, n, re.expr == "")
}

func splitAt(find program, longest bool, s string, n int, empty bool) []string

func (re *Regexp) ReplaceAllLiteralString(src, repl string) string {
	return filled(re.find, re.longest, src, []string{repl}, nil)
}

func (re *Regexp) ReplaceAllString(src, repl string) string { return re.fill(src, parts(repl)) }

// fill replaces all matches in src by a template. goweb calls it where the template stands in the
// page's code.
func (re *Regexp) fill(src string, template []string) string {
	return filled(re.find, re.longest, src, template, re.names)
}

// filled needs the names only if the template has groups, see parts.
func filled(find program, longest bool, s string, template, names []string) string

// parts takes a template apart. At each even place of the list is a text, and at the odd ones the
// number of a group, or a $ and its name.
func parts(template string) []string {
	list := []string{""}
	for {
		text, rest, found := strings.Cut(template, "$")
		list[len(list)-1] += text
		if !found {
			return list
		}
		if after, ok := strings.CutPrefix(rest, "$"); ok {
			list[len(list)-1] += "$"
			template = after
		} else if name, num, after, ok := extract(rest); ok {
			if num >= 0 {
				name = strconv.Itoa(num)
			} else {
				name = "$" + name
			}
			list = append(list, name, "")
			template = after
		} else {
			list[len(list)-1] += "$"
			template = rest
		}
	}
}

// extract is Go's own. It reads the name or the number behind a $.
func extract(str string) (name string, num int, rest string, ok bool) {
	if str == "" {
		return
	}
	brace := false
	if str[0] == '{' {
		brace = true
		str = str[1:]
	}
	i := 0
	for i < len(str) {
		rune, size := utf8.DecodeRuneInString(str[i:])
		if !unicode.IsLetter(rune) && !unicode.IsDigit(rune) && rune != '_' {
			break
		}
		i += size
	}
	if i == 0 {
		// empty name is not okay
		return
	}
	name = str[:i]
	if brace {
		if i >= len(str) || str[i] != '}' {
			// missing closing brace
			return
		}
		i++
	}

	// Parse number.
	num = 0
	for i := 0; i < len(name); i++ {
		if name[i] < '0' || '9' < name[i] || num >= 1e8 {
			num = -1
			break
		}
		num = num*10 + int(name[i]) - '0'
	}
	// Disallow leading zeros.
	if name[0] == '0' && len(name) > 1 {
		num = -1
	}

	rest = str[i:]
	ok = true
	return
}

// ReplaceAllStringFunc looks for one match after the other, as repl can do anything in between.
func (re *Regexp) ReplaceAllStringFunc(src string, repl func(string) string) string {
	list, end := "", 0
	for m := foundNext(re.find, re.longest, src, 0); m != nil; m = foundNext(re.find, re.longest, src, m[2]) {
		list += portion(src, end, m[0])
		if m[1] > end || m[0] == 0 {
			list += repl(portion(src, m[0], m[1]))
		}
		end = m[1]
	}
	return list + portion(src, end, 1<<30)
}

// foundNext looks for a match from a place on, which it doesn't count in bytes. Neither does
// portion. The third number in the list is the place from which to look for the next match.
func foundNext(find program, longest bool, s string, at int) []int
func portion(s string, i, j int) string

func QuoteMeta(s string) string
