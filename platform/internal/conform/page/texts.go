package page

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

var samples = []string{"", "a", "Go", "héllo wörld", "שלום, עולם", "a😀b", "\u0000\t\n\"\\'<&>", "\u2028é\u0301", "Ⅷ ǅ İ ß ſ K", "日本語 テスト", "\uffff\U00010000", "\u0085 x\u00a0\u3000", "a,b,,c", "  two  words  "}

func texts(s *conform.State, b *web.Browser, e web.Event) {
	for _, t := range samples {
		s.Int(len(t), utf8.RuneCountInString(t))
		for i, r := range t {
			s.Int(i, int(r))
			s.Text(t[:i], t[i:], string(r))
		}
		for i := range len(t) {
			s.Int(int(t[i]))
			// The parts can begin and end in the middle of a letter.
			first, second := t[:i], t[i:]
			s.Text(first, second, first+second, second+first)
			s.Bool(first+second == t, second == string([]byte(t)[i:]))
			for k, r := range second + first {
				s.Int(k, int(r))
			}
		}
		for range t {
			s.Count++
		}
		for _, u := range samples {
			s.Bool(t < u, t <= u, t == u, t != u, t > u, t >= u)
		}
		s.Text(t+"|"+t, string([]byte(t)), string([]rune(t)))
		t += "!"
		s.Text(t)
	}
	// What stands to the right of a call is read after it.
	word := ""
	set := func(to string) string { word = to; return "b" }
	for _, to := range []string{"a", "b", "c"} {
		s.Bool(set(to) < word)
		s.Bool(set(to) <= word)
		s.Bool(set(to) > word)
		s.Bool(set(to) >= word)
	}
	order := ""
	say := func(name string) string { order += name; return name }
	s.Bool(say("a") > say("b"), say("d") <= say("c"), say("e") < say("f"), say("h") >= say("g"))
	s.Text(order)

	bytes := []byte("abc")
	bytes[1] = 'X'
	bytes = append(bytes, "déf"...)
	n := copy(bytes, "zz")
	s.Text(string(bytes))
	s.Int(n, len(bytes))
	runes := []rune("a😀b")
	runes[0] = 'ה'
	s.Text(string(runes), string(runes[1:]))
	s.Int(len(runes))
	const c = "constant é"
	s.Int(len(c), int(c[0]))
	s.Text(c[:4], c[9:])
	s.Text(string(rune(0xd800)), string(rune(-1)), string(rune(0x10ffff)), string(rune(0x110000)))
}

func library(s *conform.State, b *web.Browser, e web.Event) {
	parts := []string{"", ",", "a", "é", "o", "l", " ", "😀", "ll", "ם"}
	for _, t := range samples {
		s.Text(strings.TrimSpace(t), strings.ToLower(t), strings.ToUpper(t), strings.Repeat(t, 2))
		s.Text(strings.Fields(t)...)
		for _, p := range parts {
			s.Bool(strings.Contains(t, p), strings.HasPrefix(t, p), strings.HasSuffix(t, p))
			s.Int(strings.Index(t, p))
			list := strings.Split(t, p)
			s.Int(len(list))
			s.Text(strings.Join(list, "/"), strings.ReplaceAll(t, p, "·"))
		}
	}
	for _, t := range []string{"0", "7", "-12", "+5", "007", "9007199254740991", "", " 1", "1 ", "1.0", "0x10", "1_000", "--1", "+", "٣", "a"} {
		n, err := strconv.Atoi(t)
		s.Int(n)
		s.Bool(err == nil, err != nil)
	}
	for _, t := range []string{"9223372036854775808", "-99999999999999999999999999"} {
		n, err := strconv.Atoi(t)
		s.Bool(err == nil, n > 1<<50, n < -(1<<50))
		s.Text(err.Error())
	}
	s.Text(strconv.Itoa(-45), strconv.Itoa(0))
	err := errors.New("broken")
	var none error
	s.Text(err.Error())
	s.Bool(err == nil, none == nil, err == none, err != errors.New("broken"), err == err)
	if _, err := half(3); err != nil {
		s.Text(err.Error())
	}
	n, err := half(8)
	s.Int(n)
	s.Bool(err == nil)
}

var errOdd = errors.New("odd")

func half(n int) (int, error) {
	if n%2 != 0 {
		return 0, errOdd
	}
	return n / 2, nil
}

func order(s *conform.State, b *web.Browser, e web.Event) {
	// Go orders text by its bytes. JavaScript would put these the other way.
	s.Bool("\uffff" < "\U00010000", "\uffff" > "\U00010000", "a" < "B", "" < "a", "a" < "aa")
	log := func(n int) int {
		s.Int(n)
		return n
	}
	s.Int(log(1)*log(2) + log(3))
	if log(4) > 5 && log(6) > 0 || log(7) > 0 {
		s.Int(log(8))
	}
	list := []int{log(9), log(10)}
	list[log(1)] = log(11)
	p := conform.Point{Y: log(12), X: log(13)}
	s.Int(list[1], p.X, p.Y)
	switch log(14) {
	case log(15), log(14), log(16):
		s.Int(17)
	case log(18):
	}
}
