package emit

import (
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
	"fmt"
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
}

var (
	_ = fmt.Sprint
	_ = strconv.Itoa
	_ = strings.ToUpper
	_ = utf8.RuneLen
	_ = json.Valid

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
		{"JSON", `s.B, _ = json.Marshal(s.L); json.Unmarshal(s.B, &s.L); json.Unmarshal([]byte(s.T), &s.L)`, false},
		{"JSON as a text", `data, err := json.Marshal(s.L); if err == nil { s.T = string(data) }`, false},
		{"JSON as a text in a function literal", `var data []byte; f := func() { data, _ = json.Marshal(s.L) }; f(); s.T = string(data)`, false},
		{"runes", `s.T = string([]rune(s.T))`, false},
		{"a replacer", `s.T = strings.NewReplacer("<", "&lt;", ">", s.T).Replace(s.T)`, false},
		{"a builder", `var w strings.Builder; w.WriteString(s.T); w.WriteRune('é'); s.T = w.String()`, false},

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
			out, err := build(module(t, "1.26", "page.go", page+c.code+"\n\tb.SetText(\"x\", s.T)\n}\n"))
			if err != nil {
				t.Fatal(err)
			}
			code := ""
			for _, m := range out.Modules {
				code += m.Code
			}
			makes := strings.Contains(code, "=56320;")          // $stray
			repairs := strings.Contains(code, "e.Name = text(") // what leaves page code, see step in web.js
			if makes != c.loose || repairs != c.loose {
				t.Errorf("the page can make loose bytes: %v, and repairs them where they leave it: %v, want %v", makes, repairs, c.loose)
			}
		})
	}
}
