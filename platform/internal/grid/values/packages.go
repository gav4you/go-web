package values

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// What the functions of Go's own packages get, see listPackages in package grid.
var (
	Texts = append([]string{strings.Repeat("ab", 40) + "c", strings.Repeat("aab", 30) + strings.Repeat("aé", 20), "abababab", "one two  three", "a.b.c", "Hello, World", "x=1;y=2;", "\n\n", "a\nb\r\n\nc", "ab\n"}, Xstring...)
	Words = sync.OnceValue(func() []string {
		return slices.Concat(AllWords([]string{"a", "b"}, 4), AllWords([]string{"a", "é", "😀"}, 2), AllWords([]string{"a", "\xc3", "\xa9"}, 4))
	})
	Short = sync.OnceValue(func() []string {
		return slices.Concat(AllWords([]string{"a", "b"}, 2), AllWords([]string{"a", "é", "😀"}, 1), AllWords([]string{"a", "\xc3", "\xa9"}, 2))
	})
	FewTexts = []string{"", "a", "é", "\xa9", "\xc3"}
	Pieces   = []string{"", "a", "b", "ab", "aa", "é", "aé", "日", "😀", "\xc3", "\xa9", "\xa9a", "\xff", "\x9f", "\xa9\xf0", "\xa9é\xc3", ",", " ", "\ufffd", "abc, déf", "0123456789012345678901234567890123456789"}
	OneByte  = []byte{0, 'a', 'b', ',', ' ', 0x7f, 0x80, 0xa9, 0xc3, 0xff}
	Binary   = [][]byte{nil, {}, []byte("a"), []byte("b"), []byte("ab"), []byte("abcabcab"), []byte("a,b,,c"), []byte("aé日😀"), []byte("é"), []byte(" a \t b\n"), []byte("\r\n\n"), []byte("A\u212aßİ ǆ"), []byte("ıſΐ"), {0xff}, {'a', 0xff, 'b'}, {0xe6, 0x97}, {0xe6, 0x97, 'a'}, {0x97, 0xa5}, {0xed, 0xa0, 0x80}, {0xf4, 0x90, 0x80, 0x80}, {0xf0, 0x9f, 0x98}, {0xc0, 0x80}, {0xc3}, {0xa9}, {0x80, 0x80}, {0xff, 0xff, 0xfe, 'a'}, []byte("\ufffd"), []byte("a\u2028b\u0085c"), {0xc2, 'x', 0x85}, bytes.Repeat([]byte("ab"), 40), append(bytes.Repeat([]byte("aab"), 30), 0xe6)}
	Parts    = parts([]byte{'a', 0xc3, 0xa9}, 4)
	FewBins  = [][]byte{nil, []byte("a"), []byte("bé"), {0xc3}}
	Halves   = parts([]byte{'a', 0xc3, 0xa9}, 2)
	Units    = [][]uint16{nil, {}, {'a'}, {0xd83d, 0xde00}, {0xd83d}, {0xde00}, {0xde00, 0xd83d}, {'a', 0xd83d, 'b'}, {0xd83d, 0xd83d, 0xde00}, {0xdbff, 0xdfff, 0xe000}, {0xffff, 0}, {0xd800, 0xdc00}}
	Letters  = [][]rune{nil, {}, []rune("aé日😀"), Runes, {0x10000}, {-1, 'a'}, {0xd83d, 0xde00}}
	Elems    = [][]string{nil, {}, {""}, {"a"}, {"", ""}, {"a", "b", "c"}, {"é", "", "😀"}, {"a,b", ","}, {"\xc3", "\xa9"}, {"a\xe6", "\x97", "\xa5b", "\xff"}}
	ManyBins = [][][]byte{nil, {}, {nil}, {[]byte("a")}, {{}, {}}, {[]byte("a"), []byte("b"), {0xff}}, {[]byte("é"), nil, []byte("😀")}}

	Checks  = []func(rune) bool{unicode.IsSpace, unicode.IsUpper, func(r rune) bool { return r == 'a' }, func(rune) bool { return true }, func(rune) bool { return false }, func(r rune) bool { return r > 0x7f }, func(r rune) bool { return r == utf8.RuneError }}
	Changes = []func(rune) rune{unicode.ToUpper, func(r rune) rune { return r }, func(rune) rune { return -1 }, func(r rune) rune { return r + 1 }, func(r rune) rune { return 'é' }, func(r rune) rune { return 'a' }, func(rune) rune { return 0xd800 }, func(rune) rune { return 1 << 30 }, func(r rune) rune {
		if r == 'a' {
			return -5
		}
		return r
	}}

	latin      = &unicode.RangeTable{R16: []unicode.Range16{{'a', 'e', 2}, {0xc0, 0xd6, 1}, {0x100, 0x200, 0x10}}, LatinOffset: 2}
	above      = &unicode.RangeTable{R32: []unicode.Range32{{0x10000, 0x10010, 3}, {0x1f600, 0x1f64f, 1}}}
	Tables     = []*unicode.RangeTable{unicode.Letter, unicode.White_Space, unicode.Latin, unicode.Han, unicode.So, latin, above, {}, nil}
	TableLists = [][]*unicode.RangeTable{nil, {unicode.Letter}, {unicode.Digit, unicode.White_Space, above}, {latin}}
	Cases      = []unicode.SpecialCase{unicode.TurkishCase, unicode.AzeriCase, nil, {{Lo: 'a', Hi: 'c', Delta: [3]rune{1, 2, 3}}, {Lo: 0xe9, Hi: 0xe9, Delta: [3]rune{-1, 0, 5}}}}
)

// AllWords lists all texts of up to most of the letters.
func AllWords(letters []string, most int) []string {
	list, last := []string{""}, []string{""}
	for range most {
		var next []string
		for _, w := range last {
			for _, x := range letters {
				next = append(next, w+x)
			}
		}
		list, last = append(list, next...), next
	}
	return list
}

// Misplaced puts whole letters into every place of a JSON text, and cuts it off there.
func Misplaced() (list []string) {
	const text = "{\"a\u00e9\":[\"b\\n\",-1.5e3,true,null,\"\\u00e9\\ud83d\\ude00\"],\"c\":{\"d\":2}} "
	for i := range text {
		for _, with := range []string{"", "x", "1", "\u00e9", "\U0001f600", "\u200b", "\\", "\"", "`", "\x01"} {
			list = append(list, text[:i]+with, text[:i]+with+text[i:])
		}
	}
	return list
}

// parts does the same with bytes.
func parts(letters []byte, most int) [][]byte {
	list, last := [][]byte{{}}, [][]byte{{}}
	for range most {
		var next [][]byte
		for _, w := range last {
			for _, x := range letters {
				next = append(next, append(bytes.Clone(w), x))
			}
		}
		list, last = append(list, next...), next
	}
	return list
}

// Own copies a list and puts some more elements behind its end, so that one can see
// whether a function writes there.
func Own[E any](l []E) []E {
	if l == nil {
		return nil
	}
	all := make([]E, len(l)+8)
	copy(all, l)
	return all[:len(l)]
}

// Show takes notes of what a function gives.
func (s *State) Show(list ...any) {
	for _, x := range list {
		switch x := x.(type) {
		case nil:
			s.T("nil")
		case bool:
			s.B(x)
		case int:
			s.I(x)
		case int64:
			s.I(int(x))
		case rune:
			s.I(int(x))
		case uint8:
			s.I(int(x))
		case uint16:
			s.I(int(x))
		case uint32:
			s.I(int(x))
		case uint64:
			s.I(int(x))
		case uint:
			s.I(int(x))
		case uintptr:
			s.I(int(x))
		case string:
			s.T(x)
		case []byte:
			if x == nil {
				s.T("none")
			}
			s.T(fmt.Sprintf("%x", x))
		case error:
			s.T("error " + x.Error())
		case iter.Seq[string]:
			for x := range x {
				s.T(x)
				break
			}
			s.Show(slices.Collect(x), slices.Collect(x))
		case iter.Seq[[]byte]:
			for x := range x {
				s.Show(x)
				Write(x)
				break
			}
			for range 2 {
				for x := range x {
					s.Show(x)
					Write(x)
				}
			}
		default:
			s.T(fmt.Sprintf("%#v", x))
		}
	}
}

// Plain does the same for the page letters. What Show does with lists of bytes would give that
// page texts with loose bytes.
func (s *State) Plain(list ...any) {
	for _, x := range list {
		switch x := x.(type) {
		case nil:
			s.T("nil")
		case bool:
			s.B(x)
		case int:
			s.I(x)
		case rune:
			s.I(int(x))
		case string:
			s.T(x)
		case []string:
			s.B(x == nil)
			for _, x := range x {
				s.T(x)
			}
		case []byte:
			for _, x := range x {
				s.I(int(x))
			}
		default:
			panic("a type that Plain doesn't know")
		}
	}
}

// Write writes into the lists that a function gave back, and behind their ends. That
// also changes what the function got if it gave back a part of that.
func Write(list ...any) {
	for _, x := range list {
		switch x := x.(type) {
		case []byte:
			for i := range x {
				x[i]++
			}
			_ = append(x, '!')
		case [][]byte:
			for _, x := range x {
				Write(x)
			}
		case []uint16:
			_ = append(x, '!')
		}
	}
}

// Block gives all letters between block<<12 and the next one, with and without spaces.
func Block(block int) string {
	var list []string
	for r := rune(block) << 12; r < rune(block+1)<<12; r++ {
		if utf8.ValidRune(r) {
			list = append(list, string(r))
		}
	}
	return strings.Join(list, "") + strings.Join(list, " ")
}

// Each asks a function about the letters of a block, and says where the answer changes.
func Each[T comparable](s *State, block int, f func(rune) T) {
	var list []string
	var last T
	for r := rune(block) << 12; r < rune(block+1)<<12; r++ {
		if x := f(r); x != last {
			list = append(list, strconv.Itoa(int(r))+" "+fmt.Sprint(x))
			last = x
		}
	}
	s.L(strings.Join(list, "\n"))
}

// Folds compares each letter of a block with the next one and with other cases of it.
func Folds(s *State, block int, same func(a, b string) bool) {
	var list []string
	for r := rune(block) << 12; r < rune(block+1)<<12; r++ {
		if !utf8.ValidRune(r) {
			continue
		}
		for _, x := range []rune{r + 1, unicode.SimpleFold(r), unicode.ToUpper(r), unicode.ToLower(r), unicode.ToTitle(r)} {
			if utf8.ValidRune(x) {
				list = append(list, strconv.FormatBool(same("a"+string(r), "A"+string(x))))
			}
		}
	}
	s.L(strings.Join(list, "\n"))
}

// Table1 writes the ranges of a table as a text.
func Table1(t *unicode.RangeTable) string {
	if t == nil {
		return "nil"
	}
	return fmt.Sprintln(t.R16, t.R32, t.LatinOffset)
}

// Named does the same for tables with names.
func Named(tables map[string]*unicode.RangeTable) string {
	text := ""
	for _, name := range slices.Sorted(maps.Keys(tables)) {
		text += name + " " + Table1(tables[name])
	}
	return text
}

// Dice returns a function that gives a number from 0 to n-1, the same ones in Go and in a
// browser.
func Dice(seed int) func(n int) int {
	x := uint32(seed)*2654435761 + 12345
	return func(n int) int {
		x ^= x << 13
		x ^= x >> 17
		x ^= x << 5
		return int(x>>4) % n
	}
}

// Builders writes into a strings.Builder.
func Builders(s *State, roll func(int) int) {
	var b strings.Builder
	for range 6 {
		switch x := Pieces[roll(len(Pieces))]; roll(16) {
		case 0, 1, 2:
			s.Show(b.WriteString(x))
		case 3:
			s.Show(b.Write([]byte(x)))
		case 4:
			s.Show(b.WriteByte("aZ\x00"[roll(3)]))
		case 5: // the bytes of a letter one after the other
			for _, c := range []byte(x) {
				s.Show(b.WriteByte(c), b.Len())
			}
		case 6:
			p := []byte(x)
			i := roll(len(p) + 1)
			s.Show(b.Write(p[:i]))
			s.Show(b.Len())
			s.Show(b.Write(p[i:]))
		case 7, 8:
			s.Show(b.WriteRune(Runes[roll(len(Runes))]))
		case 9:
			b.Grow(roll(100))
		case 10:
			b.Reset()
		case 11:
			s.Show(fmt.Fprintf(&b, "%s|%d", x, roll(5)))
		case 12:
			s.Show(io.WriteString(&b, x))
		case 13: // a copy can be read
			c := b
			s.Show(c.String(), c.Len())
			c.Reset()
			s.Show(c.WriteString("c"))
			s.Show(c.String())
		case 14: // and not written to
			if roll(10) == 0 {
				c := b
				s.Show(c.WriteString("c"))
				s.Show(c.String())
			}
		case 15:
			if roll(20) == 0 {
				b.Grow(-1)
			}
			if roll(20) == 0 {
				b.WriteByte(0xc3) // half a letter
			}
		}
		s.Show(b.Len(), b.String())
	}
}

// Reading reads from x in one of the ways that x knows.
func Reading(s *State, roll func(int) int, x any) {
	p := []byte("......")[:roll(7)]
	switch roll(12) {
	case 0, 1, 2:
		if r, ok := x.(io.Reader); ok {
			n, err := r.Read(p)
			s.Show(n, err, p)
		}
	case 3:
		if r, ok := x.(io.ByteReader); ok {
			s.Show(r.ReadByte())
		}
	case 4:
		if r, ok := x.(io.ByteScanner); ok {
			s.Show(r.UnreadByte())
		}
	case 5, 6:
		if r, ok := x.(io.RuneReader); ok {
			s.Show(r.ReadRune())
		}
	case 7:
		if r, ok := x.(io.RuneScanner); ok {
			s.Show(r.UnreadRune())
		}
	case 8, 9:
		if r, ok := x.(io.Seeker); ok {
			s.Show(r.Seek(int64(roll(14)-5), roll(4)))
		}
	case 10:
		if r, ok := x.(io.ReaderAt); ok {
			n, err := r.ReadAt(p, int64(roll(12)-1))
			s.Show(n, err, p)
		}
	case 11:
		if r, ok := x.(io.WriterTo); ok && roll(3) == 0 {
			w := &Sink{S: s, Room: roll(12), Err: io.ErrClosedPipe}
			if roll(4) == 0 {
				w.Err = nil
			}
			s.Show(r.WriteTo(w))
			s.Show(w.Got)
		}
	}
	if r, ok := x.(interface{ Len() int }); ok {
		s.I(r.Len())
	}
	if r, ok := x.(interface{ Size() int64 }); ok {
		s.Show(r.Size())
	}
}

// Readers reads from a text and from bytes.
func Readers(s *State, roll func(int) int) {
	var x any
	switch roll(3) {
	case 0:
		x = strings.NewReader(Texts[roll(len(Texts))])
	case 1:
		x = bytes.NewReader(Binary[roll(len(Binary))])
	case 2:
		b := Own(Binary[roll(len(Binary))])
		x = io.NewSectionReader(bytes.NewReader(b), int64(roll(6)-1), int64(roll(12)-1))
	}
	for range 8 {
		Reading(s, roll, x)
		if roll(20) == 0 {
			switch x := x.(type) {
			case *strings.Reader:
				x.Reset("né\nw")
			case *bytes.Reader:
				x.Reset([]byte{'n', 0xc3})
			case *io.SectionReader:
				r, off, n := x.Outer()
				s.Show(off, n)
				Reading(s, roll, r)
			}
		}
	}
}

// Buffers writes into a bytes.Buffer and reads from it.
func Buffers(s *State, roll func(int) int) {
	b := new(bytes.Buffer)
	switch roll(4) {
	case 1:
		b = bytes.NewBuffer(Own(Binary[roll(len(Binary))]))
	case 2:
		b = bytes.NewBufferString(Texts[roll(len(Texts))])
	}
	for range 8 {
		x := Pieces[roll(len(Pieces))]
		switch roll(22) {
		case 0, 1:
			s.Show(b.WriteString(x))
		case 2:
			s.Show(b.Write([]byte(x)))
		case 3:
			s.Show(b.WriteByte(OneByte[roll(len(OneByte))]))
		case 4:
			s.Show(b.WriteRune(Runes[roll(len(Runes))]))
		case 5:
			p := b.Next(roll(6))
			s.Show(p)
			Write(p)
		case 6:
			if p := b.Bytes(); len(p) > 0 {
				p[roll(len(p))] = '!'
			}
		case 7:
			if n := roll(b.Len() + 2); n <= b.Len() || roll(5) == 0 {
				b.Truncate(n)
			}
		case 8:
			b.Grow(roll(200))
		case 9:
			b.Reset()
		case 10:
			s.Show(b.ReadFrom(source(s, roll)))
		case 11:
			p := append(b.AvailableBuffer(), x...)
			s.Show(b.Write(p))
		case 12:
			p, err := b.Peek(roll(9))
			s.Show(p, err)
			Write(p)
		case 13:
			p, err := b.ReadBytes("ab, \n"[roll(5)])
			s.Show(p, err)
			Write(p) // that is a copy
		case 14:
			if utf8.Valid(b.Bytes()) {
				s.Show(b.ReadString("ab, \n"[roll(5)]))
			}
		case 15:
			if roll(9) == 0 {
				b.Grow(-1)
			}
		case 16:
			if utf8.Valid(b.Bytes()) {
				s.T(b.String())
			}
		default:
			Reading(s, roll, b)
		}
		s.Show(b.Len(), b.Cap(), b.Available(), b.Bytes())
	}
	b = nil
	s.T(b.String())
}

// Replacers replaces several strings at once.
func Replacers(s *State, roll func(int) int) {
	some := []string{"a", "b", "c", "", "ab", "abc", "ba", "aa", "é", "aé", "😀", "<", ".", "\\", "$&"}
	letters := 3 + roll(len(some)-2)
	var list []string
	for range roll(5) {
		list = append(list, some[roll(letters)], some[roll(len(some))])
	}
	if roll(100) == 0 {
		list = append(list, "a")
	}
	r := strings.NewReplacer(list...)
	for range 4 {
		text := ""
		for range roll(8) {
			text += some[roll(letters)]
		}
		s.T(r.Replace(text))
	}
	s.T(new(strings.Replacer).Replace("a"))
}

// Source gives out bytes in pieces, and End at the end.
type Source struct {
	S    *State
	Data []byte
	Roll func(int) int
	Odd  bool // gives counts that make no sense, too
	End  error
}

func (r *Source) Read(p []byte) (int, error) {
	r.S.I(len(p))
	n := copy(p, r.Data[:min(r.Roll(6), len(r.Data))])
	r.Data = r.Data[n:]
	if r.Odd && r.Roll(8) == 0 {
		return []int{-1, len(p) + 1}[r.Roll(2)], nil
	}
	if len(r.Data) == 0 && (n == 0 || r.Roll(2) == 0) {
		return n, r.End
	}
	return n, nil
}

func source(s *State, roll func(int) int) *Source {
	r := &Source{S: s, Data: Own(Binary[roll(len(Binary))]), Roll: roll, End: io.EOF, Odd: roll(9) == 0}
	if roll(5) == 0 {
		r.End = errors.New("broken")
	}
	return r
}

// Sink takes bytes as long as it has room for them, and gives Err then.
type Sink struct {
	S    *State
	Room int
	Got  []byte
	Err  error
	Odd  bool
}

func (w *Sink) Write(p []byte) (int, error) {
	w.S.I(len(p))
	n := min(len(p), w.Room)
	w.Got = append(w.Got, p[:n]...)
	w.Room -= n
	if w.Odd {
		return len(p) + 1, nil
	}
	if n < len(p) {
		return n, w.Err
	}
	return n, nil
}

// Paper can be read and written in every place.
type Paper struct{ Data [12]byte }

func (x *Paper) WriteAt(p []byte, off int64) (int, error) {
	if off < 0 || off > int64(len(x.Data)) {
		return 0, errors.New("not on the paper")
	}
	n := copy(x.Data[off:], p)
	if n < len(p) {
		return n, io.ErrShortWrite
	}
	return n, nil
}

func (x *Paper) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 || off >= int64(len(x.Data)) {
		return 0, io.EOF
	}
	n := copy(p, x.Data[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// reader makes something to read from, often of others.
func reader(s *State, roll func(int) int, depth int) io.Reader {
	x := Pieces[roll(len(Pieces))]
	if depth > 0 {
		switch roll(8) {
		case 0:
			return io.LimitReader(reader(s, roll, depth-1), int64(roll(12)-1))
		case 1, 2:
			var list []io.Reader
			for range roll(4) {
				list = append(list, reader(s, roll, depth-1))
			}
			return io.MultiReader(list...)
		case 3:
			w, _ := writer(s, roll, depth-1)
			return io.TeeReader(reader(s, roll, depth-1), w)
		case 4:
			return io.NopCloser(reader(s, roll, depth-1))
		}
	}
	switch roll(6) {
	case 0:
		return strings.NewReader(x)
	case 1:
		return bytes.NewReader([]byte(x))
	case 2:
		return bytes.NewBufferString(x)
	case 3:
		return io.NewSectionReader(strings.NewReader(x), int64(roll(3)), int64(roll(9)))
	}
	return source(s, roll)
}

// writer makes something to write to, and a function that shows what it has got.
func writer(s *State, roll func(int) int, depth int) (io.Writer, func()) {
	switch roll(9) {
	case 0:
		b := new(bytes.Buffer)
		return b, func() { s.Show(b.Bytes()) }
	case 1:
		b := new(strings.Builder)
		return b, func() { s.Show(b.Len()) }
	case 2, 3:
		if depth > 0 {
			var list []io.Writer
			var shows []func()
			for range roll(4) {
				w, show := writer(s, roll, depth-1)
				list, shows = append(list, w), append(shows, show)
			}
			return io.MultiWriter(list...), func() {
				for _, show := range shows {
					show()
				}
			}
		}
	case 4:
		return io.Discard, func() {}
	case 5:
		x := new(Paper)
		w := io.NewOffsetWriter(x, int64(roll(4)))
		return w, func() {
			s.Show(x.Data[:])
			s.Show(w.Seek(int64(roll(9)-3), roll(4)))
			s.Show(w.Write([]byte("xy")))
			s.Show(w.WriteAt([]byte("z"), int64(roll(6)-1)))
			s.Show(x.Data[:])
		}
	}
	w := &Sink{S: s, Room: roll(20), Odd: roll(20) == 0}
	if roll(2) == 0 {
		w.Err = errors.New("full")
	}
	return w, func() { s.Show(w.Got) }
}

// Copies brings bytes from one place to another.
func Copies(s *State, roll func(int) int) {
	r := reader(s, roll, 2)
	w, show := writer(s, roll, 1)
	switch roll(9) {
	case 0, 1:
		s.Show(io.Copy(w, r))
	case 2:
		s.Show(io.CopyN(w, r, int64(roll(20)-1)))
	case 3:
		s.Show(io.CopyBuffer(w, r, make([]byte, roll(9))))
	case 4:
		s.Show(io.CopyBuffer(w, r, nil))
	case 5:
		s.Show(io.ReadAll(r))
	case 6:
		p := make([]byte, roll(9))
		n, err := io.ReadFull(r, p)
		s.Show(n, err, p)
	case 7:
		p := make([]byte, roll(9))
		n, err := io.ReadAtLeast(r, p, roll(9))
		s.Show(n, err, p)
	case 8:
		s.Show(io.WriteString(w, Pieces[roll(len(Pieces))]))
	}
	show()
	for range 3 {
		Reading(s, roll, r)
	}
	if c, ok := r.(io.Closer); ok {
		s.Show(c.Close())
	}
	if l, ok := r.(*io.LimitedReader); ok {
		s.Show(l.N)
	}
	s.B(errors.Is(io.ErrNoProgress, io.ErrShortBuffer))
	s.Show(io.ErrNoProgress, io.ErrShortBuffer, io.ErrUnexpectedEOF, bytes.ErrTooLarge)
}

// Compares puts two values in order.
func Compares[T cmp.Ordered](s *State, x, y T) {
	s.Show(cmp.Compare(x, y), cmp.Less(x, y))
	s.A(cmp.Or(x, y))
	s.A(cmp.Or(x))
	s.A(cmp.Or[T]())
	s.Show(slices.Compare([]T{x, y}, []T{y, x}), slices.Compare([]T{x}, []T{x, y}), slices.Compare(nil, []T{x}))
	s.A(slices.Max([]T{x, y, x}))
	s.A(slices.Min([]T{y, x, y}))
	s.Show(slices.IsSorted([]T{x, x, y}))
	s.Show(slices.BinarySearch([]T{x, x, y}, y))
	// What sorts a list calls these again and again, so page code has shorter ways for them.
	steps := 0
	next := func(n int, v T) T { steps = steps*10 + n; return v }
	by, less := cmp.Compare[T], cmp.Less[T]
	s.Show(cmp.Compare(next(1, x), next(2, y)), cmp.Less(next(3, y), next(4, x)), by(y, x), less(y, x), by(next(5, x), x))
	s.Show(cmp.Compare(x, y) < 0, cmp.Compare(y, x) == 0, -cmp.Compare(x, y), cmp.Compare(x, x)+2*cmp.Compare(y, y))
	s.Show(cmp.Or(cmp.Compare(x, y), cmp.Compare(steps%5, 2), 7), cmp.Or(cmp.Compare(x, x), -cmp.Compare(y, y), steps%7, 7))
	s.Show(cmp.Or(cmp.Compare(x, x), cmp.Compare(next(6, x), next(7, x)), 7), cmp.Or(cmp.Less(x, y), cmp.Less(y, x)), steps)
	s.A(cmp.Or(next(8, x), next(9, y), x))
	s.I(steps)
}
