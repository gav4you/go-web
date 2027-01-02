package emit

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// Each piece that has other code on a page with loose bytes exists, and gets that code. An
// edit whose old text isn't in the piece would do nothing, without a word.
func TestLoosePieces(t *testing.T) {
	ways := map[string]int{}
	for name := range withLoose {
		ways[name]++
	}
	for name, edits := range looseEdits {
		ways[name]++
		for i := 0; i < len(edits); i += 2 {
			if !strings.Contains(runtime[name], edits[i]) {
				t.Errorf("%s doesn't have the text %s", name, edits[i])
			}
		}
	}
	for name := range looseEither {
		ways[name]++
	}
	for name, n := range ways {
		if n > 1 {
			t.Errorf("%s gets its code in %d ways", name, n)
		}
		if runtime[name] == "" {
			t.Errorf("the runtime has no piece %s", name)
		} else if loosened(name) == runtime[name] {
			t.Errorf("%s stays the same", name)
		}
	}
}

// Texts that are put together get their loose bytes joined if anything can be there to join.
func TestBorders(t *testing.T) {
	// units gives the form that a text has in page code.
	units := func(s string) (list []rune) {
		for i := 0; i < len(s); {
			r, n := utf8.DecodeRuneInString(s[i:])
			if r == utf8.RuneError && n == 1 {
				r = 0xdc00 + rune(s[i])
			}
			list = append(list, r)
			i += n
		}
		return list
	}
	parts := []string{"", "a", "é", "\xc3", "\xa9", "\xa9\xa9", "\xa9\xa9\xa9", "a\xe2", "\xe2\x82", "\xf0\x9f\x92", "\xf0", "\x92", "\xffé\xa9", "\xa9\xc3", "\xa9\xa9\xe2\x82", "é\xf0\x9f"}
	joined, needless := 0, 0
	var try func(n int, bytes string, code []rune, b border)
	try = func(n int, bytes string, code []rune, b border) {
		if want := units(bytes); !slices.Equal(code, want) {
			t.Fatalf("%q becomes %x, want %x", bytes, code, want)
		}
		if n == 0 {
			return
		}
		for _, part := range parts {
			// It can also be a text of which nothing is known.
			for _, c := range []border{borderOf(part), anyBorder} {
				together := append(slices.Clone(code), units(part)...)
				if b.ends && c.begins {
					joined++
					if slices.Equal(units(bytes+part), together) {
						needless++
					}
					together = units(bytes + part)
				}
				try(n-1, bytes+part, together, b.then(c))
			}
		}
	}
	try(4, "", nil, border{empty: true, open: true})
	if joined == 0 || needless == joined {
		t.Errorf("%d of %d times, nothing had to be joined", needless, joined)
	}
}

// Only pages that can have loose bytes get the code for them.
func TestLoosePages(t *testing.T) {
	const page = `package site

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"` + WebPath + `"
)

type S struct {
	N int
	T string
	L []string
	B []byte
}

var (
	_ = fmt.Sprint
	_ = strconv.Itoa
	_ = strings.ToUpper
	_ = utf8.RuneLen
	_ = json.Valid
	_ = errors.New
	_ = time.UTC

	// Nobody can miss what these are, unless something uses them.
	odd  = append([]string{"a\xff"}, "b")
	line = strings.Repeat("\xc3", 5)

	last []byte
)

func parameter(data []byte) string {
	t := string(data)
	data, _ = json.Marshal(1)
	return t + string(data)
}

type list []byte

func (data list) receiver() string {
	t := string(data)
	data, _ = json.Marshal(1)
	return t + string(data)
}

func result(l []byte) (data []byte, t string) {
	defer func() { t = string(data) }()
	data, _ = json.Marshal(1)
	return l, ""
}

var Page = web.Page[S]{Open: Open}

func Open(s *S, b *web.Browser, start web.Start) {
	`
	for _, c := range []struct {
		name, code string
		loose      bool
	}{
		{"nothing", ``, false},
		{"whole letters", `s.T += "é" + string(rune(s.N)) + s.L[0]; for i, r := range s.T { s.N += i + int(r) }`, false},
		{"functions for texts", `s.L = strings.Split(strings.ToUpper(strings.TrimSpace(s.T)), ","); s.T = strings.Join(s.L, "é") + strings.ReplaceAll(s.T, "a", s.L[0])`, false},
		{"bytes of a text", `s.N = len(s.T) + int(s.T[0]); s.B = append([]byte(s.T), s.T...)`, false},
		{"numbers", `s.T = strconv.Itoa(s.N) + strconv.Quote(s.T) + fmt.Sprintf("%5d|%q|%-9s|%.3s", s.N, s.T, s.T, s.T)`, false},
		{"JSON", `json.Unmarshal([]byte(s.T), &s.L)`, false},
		{"JSON as a text", `data, err := json.Marshal(s.L); if err == nil { s.T = string(data) }`, false},
		{"JSON as a text in a function literal", `var data []byte; f := func() { data, _ = json.Marshal(s.L) }; f(); s.T = string(data)`, false},
		{"runes", `s.T = string([]rune(s.T))`, false},
		{"a replacer", `s.T = strings.NewReplacer("<", "&lt;", ">", s.T).Replace(s.T)`, false},
		{"a builder", `var w strings.Builder; w.WriteString(s.T); w.WriteRune('é'); s.T = w.String()`, false},

		{"a time", `t, err := time.Parse(time.RFC3339, s.T); if err != nil { s.T = err.Error() }; s.N = t.Hour()`, false},
		{"what is left of a time", `_, err := time.Parse(time.RFC3339, s.T); var e *time.ParseError; if errors.As(err, &e) { s.T = e.ValueElem }`, true},
		{"an error about a time with all its fields", `_, err := time.Parse(time.RFC3339, s.T); s.T = fmt.Sprintf("%#v", err)`, true},

		{"a part", `s.T = s.T[:s.N]`, true},
		{"JSON that somebody changes", `data, _ := json.Marshal(s.L); data[0] = 0xff; s.T = string(data)`, true},
		{"JSON in a list that is somebody else's", `data, _ := json.Marshal(s.L); s.B = data; s.B[0] = 0xff; s.T = string(data)`, true},
		{"JSON or something else", `data, _ := json.Marshal(s.L); if s.N > 0 { data = s.B }; s.T = string(data)`, true},
		{"JSON in a list for all", `s.B, _ = json.Marshal(s.L); s.T = string(s.B)`, true},
		{"JSON in a parameter", `s.T = parameter(s.B)`, true},
		{"JSON in a receiver", `s.T = list(s.B).receiver()`, true},
		{"JSON in a result", `_, s.T = result(s.B)`, true},
		{"JSON in a variable of the package", `s.T = string(last); last, _ = json.Marshal(s.L)`, true},
		{"JSON in the variable of a type switch", `switch data := any(s.B).(type) { case []byte: s.T = string(data); data, _ = json.Marshal(s.L); s.T += string(data) }`, true},
		{"a text from bytes", `s.T = string(s.B)`, true},
		{"JSON from bytes", `json.Unmarshal(s.B, &s.L)`, true},
		{"a constant", `s.T = "\xff"`, true},
		{"a constant in a longer one", `s.T += "é\xc3"`, true},
		{"a constant to look for", `s.N = strings.Index(s.T, "\xa9")`, true},
		{"a constant in a format", `s.T = fmt.Sprintf("%s\xa9", s.T)`, true},
		{"a list that something uses", `s.L = odd`, true},
		{"a text that something uses", `s.T = line`, true},
		{"a replacer that isn't known", `s.T = strings.NewReplacer(s.L...).Replace(s.T)`, true},
		{"a replacer for an empty string", `s.T = strings.NewReplacer("", "-").Replace(s.T)`, true},
		{"a replacer as a value", `f := strings.NewReplacer; s.T = f(s.L...).Replace(s.T)`, true},
		{"Unquote", `s.T, _ = strconv.Unquote(s.T)`, true},
		{"a builder that gets bytes", `var w strings.Builder; w.Write(s.B); s.T = w.String()`, true},
		{"a builder that gets a byte", `var w strings.Builder; w.WriteByte(s.T[0]); s.T = w.String()`, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			// Something else in each page cuts letters, see TestCuts.
			checkLoose(t, page+c.code+"\n\tb.SetText(\"x\", s.T)\n\ts.B = append(s.B, 0xff)\n}\n", c.loose)
		})
	}
}

func checkLoose(t *testing.T, page string, want bool) {
	t.Helper()
	out, err := build(module(t, "1.26", "page.go", page))
	if err != nil {
		t.Fatal(err)
	}
	code := ""
	for _, m := range out.Modules {
		code += m.Code
	}
	makes := strings.Contains(code, "=56320;")          // $stray
	repairs := strings.Contains(code, "e.Name = text(") // what leaves page code, see step in web.js
	if makes != want || repairs != want {
		t.Errorf("the page can make loose bytes: %v, and repairs them where they leave it: %v, want %v", makes, repairs, want)
	}
}

// A page that makes texts of lists of bytes needs the code for loose bytes only if it can cut a
// letter in such a list.
func TestCuts(t *testing.T) {
	const page = `package site

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"` + WebPath + `"
)

type S struct {
	N int
	T string
	L []string
	B []byte
	A [4]byte
	V any
}

var (
	_ = bytes.ToUpper
	_ = rand.Text
	_ = base64.NewEncoding
	_ = json.Valid
	_ = fmt.Sprint
	_ io.Reader
	_ url.URL
	_ = slices.Max[[]int]
	_ = sort.Ints
	_ = strconv.Itoa
	_ = strings.ToUpper
	_ = utf8.RuneLen
)

type letter uint8
type letters []letter

type own struct{ b []byte }

func (o *own) Read(p []byte) (int, error) { return 0, io.EOF }
func (o *own) Write(p []byte) (int, error) { return 1, nil }
func (o *own) MarshalJSON() ([]byte, error) { return o.b, nil }
func (o *own) MarshalText() ([]byte, error) { return o.b, nil }
func (o *own) Name() []byte { return o.b }

func put[T any](l []T, x T) { l[0] = x }
func list[T any](l ...T) []T { return l }
func all(l ...byte) []byte { return l }
func two() (byte, byte) { return 0xc3, 'a' }

var raw struct{ R json.RawMessage }

type reader interface{ Next(n int) []byte }
type namer interface{ Name() []byte }

var Page = web.Page[S]{Open: Open}

func Open(s *S, b *web.Browser, start web.Start) {
	`
	const text, cut = "s.T = string(s.B)", "s.B[0] = 'x'"
	for _, c := range []struct {
		name, code string
		loose      bool
	}{
		// What goes into a list as a whole.
		{"nothing", text, false},
		{"a text", `s.B = append([]byte(s.T), s.T...); ` + text, false},
		{"parts that are all", `s.B = append(s.B, s.B[0:]...); s.B = append(s.B, s.T[:]...); ` + text, false},
		{"known letters", `s.B = append(s.B, ',', 0x7f); s.B = []byte{'a', '\n', 3: 'b'}; ` + text, false},
		{"room", `s.B = make([]byte, 0, len(s.T)); ` + text, false},
		{"a letter that somebody reads", `for i, c := range s.B { s.N += i + int(c) + int(s.B[0]) }; ` + text, false},
		{"lists of something else", `s.L[0] = "a"; s.L = append(s.L[1:], s.L[:1]...); copy(s.L, s.L); sort.Slice(s.L, func(i, j int) bool { return i < j }); ` + text, false},
		{"functions for lists", `s.B = bytes.Join(bytes.Split(bytes.TrimSpace(s.B), []byte(",")), nil); s.B = slices.Clone(bytes.ToUpper(s.B)); ` + text, false},
		{"numbers", `s.B = strconv.AppendInt(s.B, 5, 10); s.B = fmt.Appendf(s.B, "%d", s.N); s.B = utf8.AppendRune(s.B, 'é'); ` + text, false},
		{"JSON", `s.B, _ = json.Marshal(s.L); json.Unmarshal(s.B, &s.L); ` + text, false},
		{"a buffer", `var w bytes.Buffer; w.WriteString(s.T); w.WriteByte('\n'); w.Write(s.B); s.T = w.String(); s.B = w.Bytes(); ` + text, false},
		{"a builder", `var w strings.Builder; w.Write(s.B); w.WriteByte(','); fmt.Fprint(&w, s.N); s.T = w.String()`, false},
		{"a reader", `s.B, _ = io.ReadAll(strings.NewReader(s.T)); ` + text, false},
		{"base64", `s.T = base64.StdEncoding.EncodeToString(s.B); s.T += rand.Text() + url.PathEscape(s.T)`, false},
		{"base64 with other signs", `s.T = base64.StdEncoding.WithPadding(base64.NoPadding).WithPadding('*').EncodeToString(s.B)`, false},
		{"a float", `s.T = strconv.FormatFloat(1.5, 'f', 2, 64); s.B = strconv.AppendFloat(s.B, 1.5, 'x', 2, 64); ` + text, false},
		{"a method of one's own", `s.B = namer(&own{}).Name(); ` + text, false},

		// A list that gets longer, and no other one in its place does.
		{"a variable that gets longer", `l := []byte(s.T); for range 3 { l = append(l, s.T...); l = strconv.AppendInt(l, 5, 10) }; s.B = l; ` + text, false},
		{"a variable that begins with room", `l := make([]byte, 0, 9); l = append(append(l, s.T...), ','); s.T = string(l)`, false},
		{"a variable that begins with nothing", `var l []byte; f := func() { l = append(l, s.T...) }; f(); s.T = string(l)`, false},
		{"a variable that gets another new list", `l, err := json.Marshal(s.L); l = append(l, ','); l = bytes.ToUpper(l); if err != nil { l = nil }; s.T = string(l)`, false},
		{"text of a longer list", `l := []byte(s.T); s.T = string(append(l, ',')); s.T += string(append(l, '.'))`, false},
		{"a result that gets longer", `f := func() []byte { l := []byte{'a'}; return append(l, s.T...) }; s.T = string(f())`, false},
		{"a result with a name", `f := func() (l []byte) { l = append(l, s.T...); return }; s.T = string(f())`, false},
		{"a new copy", `s.B = append([]byte(nil), s.B...); s.B = append(s.B[:0:0], s.B...); s.B = append(fmt.Append(nil, s.T), s.B...); ` + text, false},
		{"a field of one's own", `o := &own{b: []byte(s.T)}; o.b = append(o.b, s.T...); o.b = slices.Grow(o.b, 9); s.T = string(o.b)`, false},
		{"JSON as it is, read once", `var r json.RawMessage; json.Unmarshal([]byte(s.T), &r); s.T = string(r)`, false},
		{"a buffer that begins again", `var w bytes.Buffer; w.WriteString(s.T); s.T = w.String(); w.Reset(); w.WriteString(s.T); s.T = w.String()`, false},

		// A list that overwrites a part of another one.
		{"a list that begins again", `s.B = append(s.B[:0], s.T...); ` + text, true},
		{"a list that begins again later", `s.B = s.B[:0]; ` + text, true},
		{"an array that begins again", `var a [9]byte; l := append(a[:0], s.T...); s.T = string(l)`, true},
		{"two longer lists", `l := make([]byte, 0, 9); m := append(l, s.T...); l = append(l, 'a'); s.T = string(m)`, true},
		{"two longer lists of numbers", `l := make([]byte, 0, 9); m := append(l, s.T...); strconv.AppendInt(l, 5, 10); s.T = string(m)`, true},
		{"two variables", `l := make([]byte, 0, 9); m := l; l = append(l, s.T...); m = append(m, 'a'); s.T = string(l)`, true},
		{"two variables in one line", `l := make([]byte, 0, 9); m := l; l, m = append(m, s.T...), append(l, 'a'); s.T = string(l)`, true},
		{"a pointer to a list", `l := make([]byte, 0, 9); p := &l; m := *p; *p = append(*p, s.T...); m = append(m, 'a'); ` + text, true},
		{"a list of lists", `l := [][]byte{make([]byte, 0, 9)}; l[0] = append(l[0], s.T...); ` + text, true},
		{"a copy of a struct", `o := own{}; o.b = append(o.b, s.T...); p := o; p.b = append(p.b, 'a'); s.T = string(o.b)`, true},
		{"copies of a list of structs", `for _, o := range []own{{}} { o.b = append(o.b, s.T...); s.T = string(o.b) }`, true},
		{"a copy of a list of structs", `l := []own{{}}; m := slices.Clone(l); l[0].b = append(l[0].b, s.T...); m[0].b = append(m[0].b, 'a'); s.T = string(l[0].b)`, true},
		{"structs behind others", `l := []own{{}}; m := append([]own{}, l...); l[0].b = append(l[0].b, s.T...); m[0].b = append(m[0].b, 'a'); s.T = string(l[0].b)`, true},
		{"a list of pointers with the list of somebody else", `l := []*own{{b: s.B}}; l[0].b = append(l[0].b, s.T...); ` + text, true},
		{"a list of pointers", `l := []*own{{b: []byte(s.T)}, {}}; l[0].b = append(l[0].b, s.T...); s.T = string(l[0].b)`, false},
		{"JSON as it is, read with a function", `var r json.RawMessage; read := json.Unmarshal; read([]byte(s.T), &r); s.T = string(r)`, true},
		{"a struct with a list of somebody else", `o := &own{b: s.B}; o.b = append(o.b, s.T...); ` + text, true},
		{"what a function gets", `f := func(l []byte) []byte { return append(l, s.T...) }; s.T = string(f(s.B))`, true},
		{"a function that others call again", `l := make([]byte, 0, 9); f := func() []byte { return append(l, s.T...) }; s.T = string(f())`, true},
		{"a loop with a list", `for l := []byte(s.T); len(l) < 9; l = append(l, 'a') { s.T = string(l) }`, true},
		{"a part with room behind it", `l := append(bytes.TrimSpace(s.B), 'a'); s.T = string(l)`, true},
		{"a function that makes lists longer", `f := strconv.AppendInt; f(s.B, 5, 10); ` + text, true},
		{"a buffer in the place of a list", `w := bytes.NewBuffer(s.B); w.WriteString(s.T); ` + text, true},
		{"a buffer that begins again, with its list", `var w bytes.Buffer; w.WriteString(s.T); s.B = w.Bytes(); w.Reset(); w.WriteString("a"); ` + text, true},
		{"a copy of a buffer", `var w bytes.Buffer; w.WriteString(s.T); v := w; v.WriteString("a"); s.T = w.String()`, true},
		{"the room of a buffer", `var w bytes.Buffer; l := append(w.AvailableBuffer(), s.T...); s.T = string(l)`, true},
		{"JSON as it is, read twice", `var r json.RawMessage; json.Unmarshal([]byte(s.T), &r); q := r; json.Unmarshal([]byte("1"), &r); s.T = string(q)`, true},
		{"JSON as it is, read in a loop", `var r json.RawMessage; for range 3 { json.Unmarshal([]byte(s.T), &r); s.L = append(s.L, string(r)) }`, true},
		{"JSON as it is, read over another one", `r := json.RawMessage(s.B); json.Unmarshal([]byte(s.T), &r); ` + text, true},
		{"JSON as it is, read over a field", `var o struct{ R json.RawMessage }; o.R = s.B; json.Unmarshal([]byte(s.T), &o); ` + text, true},
		{"JSON as it is in a field, read once", `var o struct{ R json.RawMessage }; json.Unmarshal([]byte(s.T), &o); s.T = string(o.R)`, false},
		{"JSON as it is in a field of the page", `json.Unmarshal([]byte(s.T), &raw); s.T = string(raw.R)`, true},
		{"JSON as it is, read by itself", `r := json.RawMessage(s.B); r.UnmarshalJSON([]byte(s.T)); ` + text, true},

		// What can cut a letter.
		{"an element", `s.B[s.N] = 'a'; ` + text, true},
		{"an element of two", `s.N, s.B[0] = 1, 'a'; ` + text, true},
		{"an operator", `s.B[0] |= 1; ` + text, true},
		{"one more", `s.B[0]++; ` + text, true},
		{"a loop", `for _, s.B[0] = range s.B {}; ` + text, true},
		{"a pointer", `p := &s.B[0]; *p = 1; ` + text, true},
		{"an array", `s.A[0] = 1; s.B = append(s.B, s.A[:]...); ` + text, true},
		{"a pointer to an array", `p := &s.A; p[0] = 1; s.B = p[:]; ` + text, true},
		{"a type of one's own", `l := make(letters, 0); l[0] = 5; s.T = string(l)`, true},
		{"a letter of a text", `s.B = append(s.B, s.T[0]); ` + text, true},
		{"a byte that is no letter", `s.B = append(s.B, 0xc3); ` + text, true},
		{"a literal", `s.B = []byte{0xc3}; ` + text, true},
		{"the last arguments", `s.B = all('a', 0xc3); ` + text, true},
		{"the last arguments, which are letters", `s.B = all('a', ','); ` + text, false},
		{"a list instead of the last arguments", `s.B = all(s.B...); ` + text, false},
		{"the results of a function as the last arguments", `s.B = all(two()); ` + text, true},
		{"the last arguments of a function literal", `f := func(n int, l ...byte) { s.B = l }; f(0xc3, byte(s.N)); ` + text, true},
		{"the last arguments of something generic", `s.B = list[byte](0xc3); ` + text, true},
		{"a literal with a variable", `s.B = []byte{'a', byte(s.N)}; ` + text, true},
		{"a literal of an array", `a := [2]byte{1: 0xc3}; s.B = a[:]; ` + text, true},
		{"the end", `s.B = s.B[1:]; ` + text, true},
		{"the beginning", `s.B = s.B[:s.N]; ` + text, true},
		{"a part of a text", `s.B = []byte(s.T[1:]); ` + text, true},
		{"a part of a text behind a list", `s.B = append(s.B, s.T[:s.N]...); ` + text, true},
		{"copy", `copy(s.B, s.T); ` + text, true},
		{"an array of a list", `s.A = [4]byte(s.B); s.B = s.A[:]; ` + text, true},
		{"something generic", `put(s.B, 1); ` + text, true},
		{"sort", `slices.Sort(s.B); ` + text, true},
		{"sort by place", `sort.Slice(s.B, func(i, j int) bool { return i < j }); ` + text, true},
		{"sort something", `sort.Slice(s.V, func(i, j int) bool { return i < j }); ` + text, true},
		{"a function that sorts", `f := sort.Slice; f(s.B, func(i, j int) bool { return i < j }); ` + text, true},
		{"parts", `for l := range slices.Chunk(s.B, 3) { s.T += string(l) }`, true},
		{"a letter into a list", `utf8.EncodeRune(s.B, 'é'); ` + text, true},
		{"read", `strings.NewReader(s.T).Read(s.B); ` + text, true},
		{"read in full", `io.ReadFull(strings.NewReader(s.T), s.B); ` + text, true},
		{"a limit", `s.B, _ = io.ReadAll(io.LimitReader(strings.NewReader(s.T), 3)); ` + text, true},
		{"a copy of some bytes", `var w bytes.Buffer; io.CopyN(&w, strings.NewReader(s.T), 3); s.T = w.String()`, true},
		{"a part of a buffer", `var w bytes.Buffer; w.WriteString(s.T); w.Truncate(1); s.T = w.String()`, true},
		{"the next bytes", `var w bytes.Buffer; w.WriteString(s.T); s.B = w.Next(1); ` + text, true},
		{"the next bytes of an interface", `var r reader = bytes.NewBufferString(s.T); s.B = r.Next(1); ` + text, true},
		{"a byte into a buffer", `var w bytes.Buffer; w.WriteByte(s.T[0]); s.T = w.String()`, true},
		{"a byte into an interface", `var w strings.Builder; io.ByteWriter(&w).WriteByte(s.T[0]); s.T = w.String()`, true},
		{"a byte with a function", `var w strings.Builder; f := w.WriteByte; f(s.T[0]); s.T = w.String()`, true},
		{"a buffer for somebody who takes only a part", `w := bytes.NewBufferString(s.T); w.WriteTo(&own{}); s.T = w.String()`, true},
		{"a reader for somebody who takes only a part", `r := bytes.NewReader(s.B); r.WriteTo(&own{}); s.B, _ = io.ReadAll(r); ` + text, true},
		{"an interface for somebody who takes only a part", `var r io.WriterTo = bytes.NewReader(s.B); r.WriteTo(&own{}); ` + text, true},
		{"base64 to bytes", `s.B, _ = base64.StdEncoding.DecodeString(s.T); ` + text, true},
		{"base64 with a sign that is no letter", `s.T = base64.StdEncoding.WithPadding('é').EncodeToString(s.B)`, true},
		{"base64 with a sign that nobody knows", `s.T = base64.StdEncoding.WithPadding(rune(s.N)).EncodeToString(s.B)`, true},
		{"base64 with other letters", `s.T = base64.NewEncoding(s.T).EncodeToString(s.B)`, true},
		{"JSON to bytes", `json.Unmarshal([]byte(s.T), &s.B); ` + text, true},
		{"JSON to an array", `json.Unmarshal([]byte(s.T), &s.A); s.T = string(s.A[:])`, true},
		{"chance", `rand.Read(s.B); ` + text, true},
		{"a format that isn't known", `s.T = strconv.FormatFloat(1.5, s.T[0], 2, 64)`, true},
		{"an odd format", `s.B = strconv.AppendFloat(s.B, 1.5, 0xc3, 2, 64); ` + text, true},
		{"a format for a function", `f := strconv.FormatFloat; s.T = f(1.5, 'f', 2, 64)`, true},
		{"a part of an address", `s.T, _ = url.PathUnescape(s.T)`, true},

		// What makes a text of a list.
		{"no text", cut, false},
		{"Sprintf", cut + `; s.T = fmt.Sprintf("%s", s.B)`, true},
		{"Sprintf with quotes", cut + `; s.T = fmt.Sprintf("%q", s.B)`, true},
		{"Sprintf with a format in a variable", cut + `; s.T = fmt.Sprintf(s.T, s.B)`, true},
		{"Sprintf in hexadecimal", cut + `; s.T = fmt.Sprintf("%x", s.B)`, true}, // the same function
		{"a buffer of it", cut + `; s.T = bytes.NewBuffer(s.B).String()`, true},
		{"a builder of it", cut + `; var w strings.Builder; w.Write(s.B); s.T = w.String()`, true},
		{"JSON of it", cut + `; json.Unmarshal(s.B, &s.L)`, true},
		{"JSON of it, with a function", cut + `; read := json.Unmarshal; read(s.B, &s.L)`, true},
		{"JSON without blanks", cut + `; var w bytes.Buffer; json.Compact(&w, s.B); s.N = w.Len()`, true},
		{"JSON as it is", cut + `; s.B, _ = json.Marshal(json.RawMessage(s.B))`, true},
		{"JSON of one's own", cut + `; s.B, _ = json.Marshal(&own{s.B})`, true},
		{"a key", cut + `; m := map[string]int{string(s.B): 1}; for k := range m { s.T = k }`, true},
		{"compared", cut + `; if string(s.B) == s.T { s.N++ }`, false}, // byte by byte
		{"in a switch", cut + `; switch string(s.B) { case s.T: s.N++ }`, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			checkLoose(t, page+strings.ReplaceAll(c.code, "; ", "\n\t")+"\n\tb.SetText(\"x\", s.T)\n}\n", c.loose)
		})
	}
}

// WebKit 2.50 to 2.52, the engine of Safari, takes two letters for one when a pattern has the flag
// u, the first letter lies between U+F800 and U+FBFF or is the first half of a pair, and the second
// one lies above U+FBFF. So only patterns have the flag that give the right answer all the same.
func TestPatterns(t *testing.T) {
	fine := map[string]string{
		"$broad": "looks at a single letter",
		"$burst": "hands on what it finds, one letter or two",
		"$hexed": "hands on what it finds, one letter or two",
		"$str":   "looks at nothing but halves of pairs",
	}
	flag := regexp.MustCompile(`/[dgimsvy]*u[dgimsvy]*[.,;:)]`)
	for name, code := range runtime {
		found := flag.FindString(code + loosened(name))
		if found != "" && fine[name] == "" {
			t.Errorf("%s has a pattern with the flag u: %s", name, found)
		}
		if found == "" && fine[name] != "" {
			t.Errorf("%s has no pattern with the flag u any more", name)
		}
	}
}
