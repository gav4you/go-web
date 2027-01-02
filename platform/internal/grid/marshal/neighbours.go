package marshal

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gav4you/go-web/platform/internal/grid/values"
)

// Neighbours looks at two neighbours in every way in which page code asks what is a letter and
// what isn't. It isn't in package values, because each page has that one. JSON for any type
// can change whatever a pointer leads to, so no page would have structs that nobody changes.
func Neighbours(s *values.State, letter, next string) {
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
