package main

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/gav4you/go-web/platform/internal/grid/values"
)

// texts are the lists that functions of the other pages take their texts from. Only those
// without loose bytes go into the page letters. It gets longer words than the other pages, which
// have words with loose bytes, too.
var texts = map[string]any{
	"Xstring": values.Xstring, "XTag": values.XTag, "Texts": values.Texts, "Pieces": values.Pieces, "Elems": values.Elems, "Blocks": values.Blocks, "FewTexts": []string{"", "a", "bé", "😀"},
	"Words()":     slices.Concat(values.AllWords([]string{"a", "b"}, 6), values.AllWords([]string{"a", "é", "😀"}, 3)),
	"Short()":     slices.Concat(values.AllWords([]string{"a", "b"}, 3), values.AllWords([]string{"a", "é", "😀"}, 2)),
	"Misplaced()": values.Misplaced(),
	"Subjects":    values.Subjects,
	"Templates":   values.Templates,
	"Patterns":    values.Patterns,
}

// The functions of the other pages that never cut a text or make one out of bytes. These would
// give the page texts with loose bytes, or code for them at least.
var (
	uncut = regexp.MustCompile(`^((at|byte_at|concat|eq|ne|lt|le|gt|ge|key|minmax|rune_at|rune_from|switch)_(string|Tag)|atoi|case|repeat|strings|trim|unicode|(pattern|strings|utf8)_.*)$`)
	cuts  = regexp.MustCompile(`^strings_(FieldsFuncSeq|FieldsSeq|LastIndexAny|LastIndexFunc|Lines|Split(After)?Seq|Trim(Left|Right)?Func)(_words)?$`)
)

// listLetters lists these functions once more, for texts without loose bytes. The other pages
// have some, and a page without them gets other code for texts, see loose.go in package emit.
func listLetters() {
	for _, list := range []func(){list, listPrint, listPackages, listPatterns} {
		list()
	}
	fns = slices.DeleteFunc(fns, func(f fn) bool { return !uncut.MatchString(f.name) || cuts.MatchString(f.name) })
	add("characters", []string{"x", "Texts"}, `
		s.I(len(x))
		s.I(utf8.RuneCountInString(x))
		for i, r := range x {
			s.Plain(i, r)
		}
		for i := range x {
			s.I(i)
		}
		l := []rune(x)
		s.I(len(l))
		for _, r := range l {
			s.T(string(r) + x)
		}
		s.T(string(l))
		s.Plain([]byte(x))
		b := append(make([]byte, 0, 1000), x...)
		s.I(copy(b[1:], x))
		s.Plain(b)`)
	add("quoted", []string{"x", "Texts", "y", "FewTexts"}, `
		x += y
		s.Plain(strconv.Quote(x), strconv.QuoteToASCII(x), strconv.QuoteToGraphic(x), strconv.CanBackquote(x))
		s.T(fmt.Sprintf("%q|%+q|%#q|%s|%v|%.3s|%6.2s|%-6.1q|%x|% X", x, x, x, x, x, x, x, x, x, x))
		s.T(fmt.Sprintf("%s%d%q%s", x, len(y), y, y))
		s.T(fmt.Sprint(x, 1, y, y, len(x)))
		s.Plain(slices.Sorted(slices.Values([]string{y, "é", x, "\U0001f600", "\uffff", x + y, "\ue000"})))`)
	add("neighbours", []string{"x", "Blocks", "y", "Blocks"}, `
		for _, quoted := range []string{"\"" + x + y + "\"", "\"\\n" + y + x + "\\\"" + y + "\"", "\"\\ud83d" + x + "\"", "\"" + x + "\\udca9" + y + "\""} {
			var text string
			err := json.Unmarshal([]byte(quoted), &text)
			s.Plain(text, err == nil, json.Valid([]byte(quoted)))
		}
		s.Plain(strconv.Quote(x+y), strconv.QuoteToASCII(y+x), strconv.CanBackquote(x+y), utf8.ValidString(x+y))
		data, err := json.Marshal(x + y)
		s.Plain(data, err == nil)`)
	add("replaced", []string{"x", "Texts", "y", "FewTexts", "z", "Pieces"}, `
		s.T(strings.NewReplacer("a", y, "ab", z, "é", "", "<", "&lt;").Replace(x))
		s.T(strings.NewReplacer("é", z, "\U0001f600", y, "aé", "é", ",", "").Replace(x))
		s.T(strings.NewReplacer().Replace(x))`)
	add("json", []string{"x", "Texts", "y", "FewTexts"}, `
		data, err := json.Marshal(struct {
			A string
			B map[string]string
			C []string
		}{x, map[string]string{x: y, y: x, "é": "", "\U0001f600": x, "\uffff": y}, []string{x, y}})
		s.Plain(data, err == nil)
		var v struct {
			A string
			B map[string]string
			C []string
		}
		s.B(json.Unmarshal([]byte("{\"A\":\"" + x + "\",\"C\":[\"" + y + "\",\"\\ud83d\\ude00\"]}"), &v) == nil)
		s.Plain(v.A, v.C)`)
	add("json_broken", []string{"x", "Misplaced()"}, `
		type part struct {
			A []string "json:\"a\u00e9\""
			C map[string]int
		}
		var one any
		var table map[string]any
		var both part
		for _, err := range []error{json.Unmarshal([]byte(x), &one), json.Unmarshal([]byte(x), &table), json.Unmarshal([]byte(x), &both)} {
			if err != nil {
				s.T(err.Error())
			}
			var wrong *json.SyntaxError
			if errors.As(err, &wrong) {
				s.I(int(wrong.Offset))
			}
		}
		s.B(json.Valid([]byte(x)))`)
	for i, f := range fns {
		fns[i].body = strings.NewReplacer("s.Show(", "s.Plain(", "range Templates", "range whole.Templates").Replace(f.body)
		for i := 1; i < len(f.over); i += 2 {
			if texts[f.over[i]] != nil {
				f.over[i] = "whole." + strings.TrimSuffix(f.over[i], "()")
			}
		}
	}
}

// wholeLists writes a package with these lists, but without the texts that have loose bytes.
func wholeLists() string {
	var b strings.Builder
	b.WriteString("// Package whole has lists of package values without loose bytes.\npackage whole\n\nimport (\n\t\"regexp\"\n\n\t\"" + module + "/internal/grid/values\"\n)\n")
	for _, name := range slices.Sorted(maps.Keys(texts)) {
		var list any
		switch l := texts[name].(type) {
		case []*regexp.Regexp:
			fmt.Fprintf(&b, "\nvar %s = []*regexp.Regexp{\n", name)
			for _, p := range l {
				fmt.Fprintf(&b, "\tregexp.MustCompile(%q),\n", p)
			}
			b.WriteString("}\n")
			continue
		case []string:
			list = keep(l)
		case []values.Tag:
			list = keep(l)
		case [][]string:
			for i := range l {
				l[i] = keep(l[i])
			}
			list = l
		}
		fmt.Fprintf(&b, "\nvar %s = %#v\n", strings.TrimSuffix(name, "()"), list)
	}
	return b.String()
}

func keep[T ~string](list []T) []T {
	return slices.DeleteFunc(slices.Clone(list), func(x T) bool { return !utf8.ValidString(string(x)) })
}
