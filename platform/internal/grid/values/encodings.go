package values

import (
	"encoding/base64"
	"errors"
	"io"
	"slices"
	"strings"
)

// encodings are those of package base64 and some that a page makes itself.
var encodings = []*base64.Encoding{
	base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding,
	base64.StdEncoding.Strict(), base64.RawURLEncoding.Strict(), base64.StdEncoding.WithPadding('.'), base64.URLEncoding.WithPadding(base64.NoPadding),
	base64.NewEncoding("./0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"),
}

// inBits is a Reader that never gives much at once.
type inBits struct {
	rest []byte
	roll func(int) int
}

func (r *inBits) Read(p []byte) (int, error) {
	if len(r.rest) == 0 {
		return 0, io.EOF
	}
	n := min(len(p), len(r.rest), r.roll(7))
	copy(p, r.rest[:n])
	if r.rest = r.rest[n:]; len(r.rest) == 0 && r.roll(2) == 0 {
		return n, io.EOF
	}
	return n, nil
}

// Encodings writes bytes as text, and reads this text again, which often isn't whole any more.
func Encodings(s *State, roll func(int) int) {
	e := encodings[roll(len(encodings))]
	data := make([]byte, roll(roll(90)+1))
	for i := range data {
		data[i] = byte(roll(256))
	}
	text := e.EncodeToString(data)
	s.T(text)
	s.I(e.EncodedLen(len(data)))
	s.I(e.DecodedLen(len(text)))
	out := make([]byte, e.EncodedLen(len(data)))
	e.Encode(out, data)
	s.B(string(out) == text)
	s.T(string(e.AppendEncode([]byte("x"), data)))
	var parts strings.Builder
	w := base64.NewEncoder(e, &parts)
	for rest := data; len(rest) > 0; {
		n, err := w.Write(rest[:1+roll(len(rest))])
		s.I(n)
		s.E(err)
		rest = rest[n:]
	}
	s.E(w.Close())
	s.B(parts.String() == text)

	read := []byte(text)
	for range roll(3) {
		i := roll(len(read) + 1)
		switch what := roll(6); {
		case what == 0:
			read = slices.Insert(read, i, '\n')
		case what == 1:
			read = slices.Insert(read, i, '\r', '\n')
		case what == 2:
			read = slices.Insert(read, i, "=.A \xff"[roll(5)])
		case what == 3:
			read = read[:i]
		case i == len(read):
			read = append(read, '=')
		case what == 4:
			read = slices.Delete(read, i, i+1)
		default:
			read[i] = byte(roll(256))
		}
	}
	wrong := func(err error) {
		s.E(err)
		var at base64.CorruptInputError
		if errors.As(err, &at) {
			s.I(int(at))
		}
	}
	back, err := e.DecodeString(string(read))
	s.A(back)
	wrong(err)
	back = make([]byte, e.DecodedLen(len(read)))
	n, err := e.Decode(back, read)
	s.A(back[:n])
	wrong(err)
	back, err = e.AppendDecode([]byte("x"), read)
	s.A(back)
	wrong(err)
	back, err = io.ReadAll(base64.NewDecoder(e, &inBits{read, roll}))
	s.A(back)
	wrong(err)
}

// Alphabets are texts for NewEncoding. Most of them are none.
var Alphabets = []string{
	"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/", "", "abc",
	"AACDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/", "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+\n",
	"\xffBCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/", "éCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/",
}

// Paddings are runes for WithPadding. Some of them are none.
var Paddings = []rune{base64.StdPadding, base64.NoPadding, '*', 'A', '\n', '\r', 0, 0xff, 0x100, -2}

// WithAlphabet writes a text with this alphabet and this padding, or says why it can't.
func WithAlphabet(s *State, letters string, padding rune) {
	defer func() { s.Found(recover()) }()
	e := base64.NewEncoding(letters)
	s.T(e.EncodeToString([]byte("\x00any?>~")))
	e = e.WithPadding(padding)
	text := e.EncodeToString([]byte("\x00any?>~"))
	s.T(text)
	back, err := e.DecodeString(text)
	s.A(back)
	s.E(err)
}
