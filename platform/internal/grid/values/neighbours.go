package values

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Blocks has the first and the last letters of blocks with 1,024 letters, and Beside has what can
// stand behind them. With the flag u, patterns in WebKit 2.50 to 2.52 take a letter of the block
// U+F800 and one of the block U+FC00 for a single letter, and also one half of a letter with
// such a neighbour.
var (
	Blocks = []string{"a", "é", "\u2028", "\ud7ff", "\uf7ff", "\uf800", "\uf8ff", "\uf900", "ﬀ", "\ufbff", "\ufc00", "，", "\ufffd", "\uffff", "\U00010000", "💂", "📂", "\U0010ffff"}
	Beside = append([]string{"", "\x80", "\xa9", "\xc3", "\xff", "\xe4\xb8", "\xf0\x9f\x98", "\xed\xa0\x80"}, Blocks...)
)

// Neighbours looks at two neighbours in every way in which page code asks what is a letter and
// what isn't.
func Neighbours(s *State, letter, next string) {
	text := letter + next
	long := strings.Repeat("ab", 50) + text
	s.Show(utf8.ValidString(text), utf8.ValidString(long), []byte(long)[100:], strings.ToValidUTF8(next+text, "?"), strings.ToValidUTF8(long+next, letter))
	s.Show(strconv.Quote(text), strconv.QuoteToASCII(text), strconv.CanBackquote(text), strings.ReplaceAll(text+next, next, letter), strings.Split(text+letter, letter), strings.Repeat(next, 3))
	for i := range len(text) + 1 {
		s.T(text[:i] + text[i:])
		s.T(strings.Join([]string{letter, text[i:], text[:i]}, ""))
	}
	for _, quoted := range []string{`"` + text + `"`, "'" + letter + "'", "'" + text + "'", "`" + text + "`", `"\"` + next + text + `\n"`} {
		s.Show(strconv.Unquote(quoted))
		s.Show(strconv.QuotedPrefix(quoted + text))
	}
	data, err := json.Marshal([]string{text, next + text + "<"})
	s.T(string(data))
	s.E(err)
	for _, code := range []string{string(data), `"` + text + `"`, `["` + next + `", "` + text, `"\ud83d` + text + `"`, `"` + letter + `\udca9` + next + `"`, `{"` + text + `": "` + next + text + `"}`} {
		var v any
		err := json.Unmarshal([]byte(code), &v)
		s.A(v)
		s.E(err)
		if wrong, ok := errors.AsType[*json.SyntaxError](err); ok {
			s.I(int(wrong.Offset))
		}
		for _, size := range []int{1, 2, 5} {
			from := json.NewDecoder(&spoonful{code, size})
			for {
				var part json.RawMessage
				if err := from.Decode(&part); err != nil {
					s.E(err)
					break
				}
				s.T(string(part))
			}
			s.I(int(from.InputOffset()))
		}
	}
}

// spoonful gives a text in parts with size bytes.
type spoonful struct {
	text string
	size int
}

func (r *spoonful) Read(b []byte) (int, error) {
	if r.text == "" {
		return 0, io.EOF
	}
	n := copy(b[:min(len(b), r.size)], r.text)
	r.text = r.text[n:]
	return n, nil
}
