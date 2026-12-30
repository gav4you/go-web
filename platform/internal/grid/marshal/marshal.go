package marshal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/gav4you/go-web/platform/internal/grid/values"
)

// Shown writes a value as Go code would have it, but without addresses.
func Shown(v any) string {
	var b strings.Builder
	text := fmt.Sprintf("%#v", v)
	for {
		before, after, found := strings.Cut(text, ")(0x")
		b.WriteString(before)
		if !found {
			return b.String()
		}
		b.WriteString(")(…")
		text = after[strings.IndexByte(after, ')'):]
	}
}

// Fault writes an error with everything that can be asked about it.
func Fault(err error) string {
	if err == nil {
		return "fine"
	}
	text := fmt.Sprintf("%T %q", err, err)
	switch e := err.(type) {
	case *json.SyntaxError:
		text += fmt.Sprintf(" at %d", e.Offset)
	case *json.UnmarshalTypeError:
		text += fmt.Sprintf(" at %d, %q %q %q", e.Offset, e.Value, e.Struct, e.Field)
	}
	if inner := errors.Unwrap(err); inner != nil {
		text += " of " + Fault(inner)
	}
	return text
}

// caught writes down why something stopped.
func caught(b *strings.Builder, name string) {
	if x := recover(); x != nil {
		fmt.Fprintf(b, "%s stops: %v\n", name, x)
	}
}

func read(b *strings.Builder, name, text string, v any) {
	defer caught(b, name)
	err := json.Unmarshal([]byte(text), v)
	fmt.Fprintf(b, "%s: %s\n", name, Fault(err))
}

func write(b *strings.Builder, name string, v any) {
	defer caught(b, name)
	data, err := json.Marshal(v)
	fmt.Fprintf(b, "%s: %s, %s\n", name, data, Fault(err))
}

// All notes of a case are one long text, see State.L.
func noted(s *values.State, do func(b *strings.Builder)) {
	var b strings.Builder
	do(&b)
	s.L(b.String())
}

// Read reads a text into a T and writes what is in it then.
func Read[T any](s *values.State, text string) {
	noted(s, func(b *strings.Builder) {
		var v T
		read(b, "read", text, &v)
		b.WriteString(Shown(v))
		write(b, "\nwritten", v)
		write(b, "by its address", &v)
		write(b, "in a list", []T{v})
		read(b, "by a pointer", text, new(&v))
		var any any = &v
		read(b, "by an interface", text, &any)
		b.WriteString(Shown(v))
	})
}

// Place reads a text into every place of a Frame. It begins with the place first, because an error
// only tells of the first mistake.
func Place[T any](s *values.State, text string, first int) {
	noted(s, func(b *strings.Builder) {
		list := make([]string, len(FrameKeys))
		for i := range list {
			key, value := FrameKeys[(first+i)%len(FrameKeys)], text
			switch key {
			case "List":
				value = "[" + text + ", " + text + "]"
			case "Fixed":
				value = "[" + text + "]"
			case "Table":
				value = `{"a/b":` + text + `,"~":` + text + "}"
			case "Quoted", "Both":
				if first%2 == 0 {
					quoted, _ := json.Marshal(text)
					value = string(quoted)
				}
			}
			list[i] = `"` + key + `":` + value
		}
		var v Frame[T]
		read(b, "read", "{"+strings.Join(list, ", ")+"}", &v)
		frame(b, v)
	})
}

func frame[T any](b *strings.Builder, v Frame[T]) {
	b.WriteString(Shown(v))
	if v.Ptr != nil {
		b.WriteString("\nwith " + Shown(*v.Ptr))
	}
	if v.Both != nil {
		b.WriteString("\nand " + Shown(*v.Both))
	}
	write(b, "\nwritten", v)
	write(b, "by its address", &v)
	// What fails hides the rest, so here is each of them alone.
	write(b, "alone", []any{v.Plain})
	write(b, "empty", struct {
		A T `json:",omitempty"`
		B T `json:"b,omitzero"`
	}{v.Plain, v.Plain})
	write(b, "quoted", &struct {
		A T `json:"a,string"`
	}{v.Plain})
}

// Again reads a second text into a T that has something in it.
func Again[T any](s *values.State, first, text string) {
	noted(s, func(b *strings.Builder) {
		var v T
		read(b, "read", first, &v)
		read(b, "read again", text, &v)
		b.WriteString(Shown(v))
		write(b, "\nwritten", &v)
		var f Frame[T]
		read(b, "read", `{"Plain":`+first+`,"Ptr":`+first+`,"Any":`+first+`,"List":[`+first+`,`+first+`],"Table":{"a":`+first+`}}`, &f)
		read(b, "read again", `{"Table":{"b":`+text+`,"a":`+text+`},"List":[`+text+`],"Ptr":`+text+`,"Plain":`+text+`,"Any":`+text+`}`, &f)
		frame(b, f)
	})
}

// Keyed reads a name into a map and writes it again.
func Keyed[K comparable](s *values.State, key, other string) {
	noted(s, func(b *strings.Builder) {
		var m map[K]int
		read(b, "read", `{"`+key+`":1}`, &m)
		b.WriteString(Shown(m))
		write(b, "\nwritten", m)
		read(b, "read again", `{"`+other+`":2,"`+key+`":3}`, &m)
		b.WriteString(Shown(m))
		write(b, "\nwritten", m)
		var l map[K][]string
		read(b, "with a mistake", `{"`+key+`":["a"],"`+other+`":["b",3,"c"],"`+key+`":null}`, &l)
		b.WriteString(Shown(l))
		write(b, "\nwritten", map[string]map[K][]string{"<&>": l})
	})
}

// Named reads a text into the field that has this name, if there is one, and into two of them.
func Named[T any](s *values.State, name, other, text string) {
	noted(s, func(b *strings.Builder) {
		var v, w, x T
		read(b, "read", `{"`+name+`":`+text+`}`, &v)
		b.WriteString(Shown(v))
		write(b, "\nwritten", &v)
		read(b, "both", `{"`+name+`":`+text+`,"`+other+`":7}`, &w)
		write(b, "written", w)
		dec := json.NewDecoder(strings.NewReader(`{"` + other + `":8,"` + name + `":` + text + `,"` + other + `":9}`))
		dec.DisallowUnknownFields()
		fmt.Fprintln(b, "strict:", Fault(dec.Decode(&x)))
		write(b, "written", x)
	})
}

// every asks everything about one text.
func every(b *strings.Builder, text string) {
	src := []byte(text)
	fmt.Fprintf(b, "%q: %t\n", text, json.Valid(src))
	var v any
	read(b, "any", text, &v)
	b.WriteString(Shown(v))
	write(b, "\nwritten", v)
	var t Tree
	read(b, "tree", text, &t)
	write(b, "written", t)
	write(b, "raw", json.RawMessage(src))
	out := bytes.NewBufferString("a")
	err := json.Compact(out, src)
	fmt.Fprintf(b, "compact: %s, %s\n", out, Fault(err))
	err = json.Indent(out, src, ">", " ")
	fmt.Fprintf(b, "indented: %s, %s\n", out, Fault(err))
	json.HTMLEscape(out, src)
	fmt.Fprintf(b, "escaped: %s\n", out)
	data, err := json.MarshalIndent(v, "", "\t")
	fmt.Fprintf(b, "written in lines: %s, %s\n", data, Fault(err))
}

// Whole has a bit of everything.
const Whole = `{"Name" : "a\u00e9\n", "Kids":[{"Name":null,"up":{}} , {"More":{"x":null,"y":{"Name":"b"}}}],"n":[-0,1.5e+3,0.25,12 ],"t":[true,false,null],"o":{"":[[],{}]}} `

// Spoils are put into a text.
var Spoils = []string{"", " ", "x", `"`, `\`, "0", "1", "-", "+", ".", "e", ",", ":", "[", "]", "{", "}", "n", "u", "\n", "\x00", "é", "\xff", "null"}

// Spoiled cuts a text off, or puts something there in the place of a letter or between two.
func Spoiled(s *values.State, text string, at, how int, with string) {
	noted(s, func(b *strings.Builder) {
		if at > len(text) {
			return
		}
		switch how {
		case 0:
			text = text[:at] + with
		case 1:
			text = text[:at] + with + text[at:]
		case 2:
			text = text[:at] + with + text[min(at+1, len(text)):]
		}
		every(b, text)
	})
}

// Random asks everything about a text by chance, and reads it into other types.
func Random(s *values.State, roll func(int) int) {
	noted(s, func(b *strings.Builder) {
		text := Text(roll)
		every(b, text)
		var p Pointed
		read(b, "pointed", text, &p)
		write(b, "written", p)
		var e Embeds
		read(b, "embeds", text, &e)
		write(b, "written", e)
		var m map[string]Frame[string]
		read(b, "texts", text, &m)
		write(b, "written", m)
	})
}

// parts gives a text in parts of any length.
type parts struct {
	text string
	roll func(int) int
	most int
	end  error
}

func (p *parts) Read(b []byte) (int, error) {
	if p.text == "" {
		return 0, p.end
	}
	if p.roll(20) == 0 {
		return 0, nil
	}
	n := copy(b, p.text[:min(1+p.roll(p.most), len(p.text))])
	p.text = p.text[n:]
	if p.text == "" && p.roll(2) == 0 {
		return n, p.end
	}
	return n, nil
}

// Stream reads several texts with one Decoder.
func Stream(s *values.State, roll func(int) int) {
	noted(s, func(b *strings.Builder) {
		var src strings.Builder
		for range 1 + roll(5) {
			src.WriteString(Text(roll) + []string{"", " ", "\n", "\r\n\t", ","}[roll(5)])
		}
		fmt.Fprintf(b, "%q\n", src.String())
		dec := json.NewDecoder(&parts{src.String(), roll, []int{1, 3, 20, 100, 1000}[roll(5)], []error{io.EOF, io.EOF, io.ErrUnexpectedEOF, errors.New("broken off")}[roll(4)]})
		numbers := roll(3) == 0
		if numbers {
			dec.UseNumber()
		}
		if roll(3) == 0 {
			dec.DisallowUnknownFields()
		}
		only := roll(4) // of one kind, or of all
		for range 60 {
			kind := roll(9)
			if only > 0 {
				kind = only * 2
			}
			var err error
			switch kind {
			case 0, 1, 2:
				var t json.Token
				t, err = dec.Token()
				fmt.Fprintf(b, "token %s, %s", Shown(t), Fault(err))
			case 3, 4:
				var v any
				if into := any(&v); roll(2) == 0 {
					err = dec.Decode(into)
				} else {
					err = dec.Decode(&v)
				}
				fmt.Fprintf(b, "value %s, %s", Shown(v), Fault(err))
			case 5, 6:
				var v Tree
				if into := any(&v); roll(2) == 0 {
					err = dec.Decode(into)
				} else {
					err = dec.Decode(&v)
				}
				fmt.Fprintf(b, "tree %s, %s", Shown(v), Fault(err))
			case 7:
				var v map[string]json.RawMessage
				err = dec.Decode(&v)
				fmt.Fprintf(b, "raw %s, %s", Shown(v), Fault(err))
			case 8:
				rest, wrong := io.ReadAll(dec.Buffered())
				fmt.Fprintf(b, "rest %q, %s", rest, Fault(wrong))
			}
			fmt.Fprintf(b, ", more %t at %d\n", dec.More(), dec.InputOffset())
			if err != nil && roll(4) > 0 {
				break
			}
		}
	})
}

// narrow has room for only a few bytes.
type narrow struct {
	bytes.Buffer
	room int
}

func (n *narrow) Write(b []byte) (int, error) {
	if len(b) > n.room {
		n.Buffer.Write(b[:n.room])
		return n.room, errors.New("no room")
	}
	n.room -= len(b)
	return n.Buffer.Write(b)
}

// Lines writes several values with one Encoder.
func Lines(s *values.State, roll func(int) int) {
	noted(s, func(b *strings.Builder) {
		w := &narrow{room: 100000}
		if roll(5) == 0 {
			w.room = roll(200)
		}
		enc := json.NewEncoder(w)
		for range 2 + roll(6) {
			switch roll(8) {
			case 0:
				enc.SetEscapeHTML(roll(2) == 0)
			case 1, 2:
				enc.SetIndent([]string{"", "", ">", "é ", "\xff"}[roll(5)], []string{"", " ", "\t", "--", "\u2028"}[roll(5)])
			default:
				func() {
					defer caught(b, "encode")
					fmt.Fprintln(b, "encode:", Fault(enc.Encode(value(roll))))
				}()
			}
		}
		b.WriteString(w.String())
	})
}

func value(roll func(int) int) any {
	switch roll(6) {
	case 0:
		return Unusual[roll(len(Unusual))]()
	case 1:
		var v Frame[Tree]
		json.Unmarshal([]byte(`{"Plain":`+Text(roll)+`,"List":[`+Text(roll)+`]}`), &v)
		return v
	case 2:
		return json.RawMessage(Text(roll))
	case 3:
		return Literal(Text(roll))
	}
	var v any
	json.Unmarshal([]byte(Text(roll)), &v)
	return map[string]any{Text(roll): v, "<": Text(roll)}
}

// Strange writes a value that no text gives, alone and in other values.
func Strange(s *values.State, get func() any) {
	noted(s, func(b *strings.Builder) {
		v := get()
		write(b, "alone", v)
		write(b, "in a list", []any{1, v})
		write(b, "in a map", map[string]any{"a": 1, "b/c": v, "d": v})
		write(b, "in a struct", struct {
			A any `json:"a"`
			B any `json:",omitempty"`
			C any `json:",omitzero"`
			D any `json:",string"`
			E int
		}{v, v, v, v, 1})
		func() {
			defer caught(b, "in lines")
			data, err := json.MarshalIndent([]any{v, "a"}, "", " ")
			fmt.Fprintf(b, "in lines: %s, %s\n", data, Fault(err))
		}()
	})
}

var (
	seven = 7
	zero  float64
	// Where Go keeps an address, two pointers to the same value are one.
	circle = &Tree{Name: "a"}
	nest   = Nest{nil}
	loop   = Loop{}
	ring   any
)

func init() {
	circle.Up = circle
	nest[0] = nest
	loop["a"] = loop
	ring = []any{1, &ring}
}

// Unusual has values that no text gives.
var Unusual = []func() any{
	func() any { return nil },
	func() any { return math.NaN() },
	func() any { return math.Inf(1) },
	func() any { return float32(math.Inf(-1)) },
	func() any { return []float64{1, 1 / zero} },
	func() any { return map[string]Real{"a": Real(-1 / zero), "b": 1} },
	func() any { return Funcs{F: func() {}} },
	func() any { return Funcs{A: 1} },
	func() any { return func() {} },
	func() any { return []func(){nil} },
	func() any { return map[string]func(){} },
	func() any { return map[bool]int{true: 1} },
	func() any { return []any{0, 1, 2, 3, map[bool]int{true: 1}} },
	func() any {
		return []any{0, map[string]any{"a~b": []int{1, 2}, "a~c/": []any{"x", 1, map[bool]int{false: 1}}}}
	},
	func() any { return map[bool]int{} },
	func() any { return map[bool]int(nil) },
	func() any { return (*int)(nil) },
	func() any { return (*Point)(nil) },
	func() any { return (*Temp)(nil) },
	func() any { return (*Heat)(nil) },
	func() any { return (*time.Time)(nil) },
	func() any { return new(new(seven)) },
	func() any { return []*int{nil, &seven} },
	func() any { return map[string]*Temp{"a": nil, "b": {3}} },
	func() any { return []Temp{{1}} },
	func() any { return map[string]Temp{"a": {1}} },
	func() any { return [1]Temp{{1}} },
	func() any { return &[1]Temp{{1}} },
	func() any { return []Heat{{1}} },
	func() any { return map[string]Heat{"a": {1}} },
	func() any { return struct{ Heat }{Heat{2}} },
	func() any { return &struct{ Heat }{Heat{2}} },
	func() any { return struct{ *Heat }{} },
	func() any { return struct{ Writes }{} },
	func() any { return struct{ Writes }{Point{1, 2}} },
	func() any { return struct{ W Writes }{(*Point)(nil)} },
	func() any { return struct{ W Writes }{(*Temp)(nil)} },
	func() any { return struct{ T Texts }{(*Heat)(nil)} },
	func() any { return struct{ T Texts }{Upper("ab")} },
	func() any { return struct{ O Own }{} },
	func() any { return struct{ O Own }{Point{1, 2}} },
	func() any { return struct{ O Own }{(*Point)(nil)} },
	func() any { return struct{ A Adding }{Adds{2}} },
	func() any { return struct{ S Says }{Wrong{2}} },
	func() any { return []error{errors.New("a"), nil} },
	func() any { return Literal("nil") },
	func() any { return Literal("[1, 2") },
	func() any { return Literal("1 2") },
	func() any { return Literal(` {"a" : "<\u2028>", "a":"` + "\xff" + `"} `) },
	func() any { return Literal(`"\ud800"`) },
	func() any { return map[string]Literal{"b": "1x", "a": "tru"} },
	func() any { return Upper("bad") },
	func() any { return []Upper{"a", "bad"} },
	func() any { return map[Upper]int{"bad": 1, "b": 2, "A": 3, "a": 4} },
	func() any { return map[Hex]int{255: 1, -1: 2, 16: 3} },
	func() any { return Fails{3} },
	func() any { return map[string]any{"a": []any{1, &Fails{4}}} },
	func() any { return Unsure(0) },
	func() any { return Unsure(1) },
	func() any { return Adds{-1} },
	func() any { return []Adds{{0}, {2}} },
	func() any { return json.Number("") },
	func() any { return json.Number("1e1000") },
	func() any { return json.Number(" 1") },
	func() any { return []json.Number{"-0", "01"} },
	func() any { return json.RawMessage(nil) },
	func() any { return json.RawMessage("") },
	func() any { return json.RawMessage(`{"a": [1 , "<"]}`) },
	func() any { return json.RawMessage(`{"a":}`) },
	func() any { return []json.RawMessage{nil, []byte("nul")} },
	func() any { return circle },
	func() any { return nest },
	func() any { return loop },
	func() any { return ring },
	func() any { return time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC) },
	func() any { return time.Date(-1, 1, 1, 0, 0, 0, 0, time.UTC) },
	func() any { return time.Date(2024, 2, 29, 1, 2, 3, 40, time.FixedZone("", 24*60*60)) },
	func() any { return time.Date(2024, 2, 29, 1, 2, 3, 4000, time.FixedZone("", -61)) },
	func() any { return Dated{time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC), 1} },
	func() any { return []byte{} },
	func() any { return []byte(nil) },
	func() any { return []byte{0xfb, 0xff, 0xfe} },
	func() any { return []Byte{1, 2} },
	func() any { return [2]byte{1, 2} },
	func() any { return "a\u2028\xff\xed\xa0\x80\x7f<&>\"\\\b\f\x00\ufffd\ufffe" },
	func() any { return Tagged{Two: 1, Five: 5, Eight: "\"", Nine: &seven, Ten: "a", hidden: 1} },
	func() any { return Closed{&inner{1, "a"}, 2} },
	func() any { return Embeds{Inner: Inner{1, nil}, inner: inner{2, "b"}, Tag: "t"} },
	func() any { return []float64{0, -0.000001, 1e-7, 123456789, 1e20, 1e21, 5e-324, math.MaxFloat64} },
	func() any {
		return []float32{0.1, 1e-6, 1e-7, 16777216, 1e20, 1e21, math.MaxFloat32, math.SmallestNonzeroFloat32}
	},
	func() any { return []int64{math.MinInt64, math.MaxInt64} },
	func() any { return []uint64{math.MaxUint64, 1 << 53} },
}

// Deep writes and reads lists in lists. Go allows 10,000 levels.
func Deep(s *values.State, levels, kind int) {
	noted(s, func(b *strings.Builder) {
		begin, end := "[", "]"
		var v any
		for range levels {
			switch kind {
			case 0:
				v = []any{v}
			case 1:
				v = map[string]any{"a": v}
			case 2:
				v = &struct{ A any }{v}
			}
		}
		if kind > 0 {
			begin, end = `{"a":`, "}"
		}
		data, err := json.Marshal(v)
		fmt.Fprintln(b, len(data), Fault(err))
		text := strings.Repeat(begin, levels) + "null" + strings.Repeat(end, levels)
		fmt.Fprintln(b, json.Valid([]byte(text)))
		var w any
		read(b, "any", text, &w)
		read(b, "loop", text, new(Loop))
		read(b, "nest", text, new(Nest))
		read(b, "raw", text, new(json.RawMessage))
		dec := json.NewDecoder(strings.NewReader(text + " 1"))
		fmt.Fprintln(b, Fault(dec.Decode(&w)), Fault(dec.Decode(&w)))
		out := new(bytes.Buffer)
		err = json.Compact(out, []byte(text))
		fmt.Fprintln(b, out.Len(), Fault(err))
		write(b, "raw", []any{json.RawMessage(text[:len(text)-1])})
	})
}

// Paths writes a value that JSON doesn't have, in lists and maps with names of any length. The
// error says where it is, and shortens a long path.
func Paths(s *values.State, roll func(int) int) {
	noted(s, func(b *strings.Builder) {
		var v any = map[bool]int{true: 1}
		if roll(4) == 0 {
			v = math.Inf(1)
		}
		for range 1 + roll(6) {
			if roll(3) == 0 {
				list := make([]any, 1+roll(12))
				list[len(list)-1] = v
				v = list
				continue
			}
			var name strings.Builder
			for range roll([]int{3, 12, 60, 130}[roll(4)]) {
				name.WriteString([]string{"a", "b", "/", "~", "é", "€", "😀"}[min(roll(20), 6)])
			}
			v = map[string]any{name.String(): v}
		}
		write(b, "written", v)
	})
}

// Within reads a text into lists and maps that lead to themselves, so they change while they are
// read.
func Within(s *values.State, text string, room int) {
	noted(s, func(b *strings.Builder) {
		kinds := func(name string, list []any) {
			fmt.Fprintf(b, "%s has %d:", name, len(list))
			for _, v := range list {
				fmt.Fprintf(b, " %T", v)
			}
			b.WriteString("\n")
		}
		list := make([]any, 2, 2+room)
		list[1] = &list
		read(b, "a list", text, &list)
		kinds("it", list)
		first := make([]any, 1, 1+room)
		first[0] = &first
		read(b, "a list that begins with itself", text, &first)
		kinds("it", first)
		table := map[string]any{}
		table["a"] = &table
		read(b, "a map", `{"a":`+text+`,"b":`+text+`,"a":{"a":`+text+`}}`, &table)
		fmt.Fprintf(b, "it has %d: %T %T\n", len(table), table["a"], table["b"])
		nest := make(Nest, 1, 1+room)
		nest[0] = nest
		read(b, "a list with its own elements", text, &nest)
		fmt.Fprintf(b, "it has %d\n", len(nest))
	})
}

// Elements are for Cut.
var Elements = []string{`1234567.25e-3`, `-0`, `"a\u00e9\n\ud83d\ude00é😀"`, `true`, `null`, `[[],{}]`, `{"a":-1.5,"b":[false]}`, `{"a" : 12 , "b" : x}`}

// Cut gives a Decoder a list that is longer than what it reads at once. With more or fewer blanks
// in front of it, the parts end in every place of an element.
func Cut(s *values.State, element string, blanks, more int, tokens bool) {
	noted(s, func(b *strings.Builder) {
		text := strings.Repeat(" ", blanks) + "[" + strings.Repeat(element+",", more) + element + "]" + element
		dec := json.NewDecoder(strings.NewReader(text))
		for range 3 {
			if tokens {
				n := 0
				for t, err := dec.Token(); err == nil; t, err = dec.Token() {
					n++
					fmt.Fprint(b, Shown(t), dec.InputOffset(), " ")
				}
				fmt.Fprintln(b, n, "tokens")
				break
			}
			var v any
			err := dec.Decode(&v)
			fmt.Fprintf(b, "%s, %s at %d\n", Shown(v), Fault(err), dec.InputOffset())
		}
	})
}

// Nowhere gives a Decoder places that are none, and asks it to go on.
func Nowhere(s *values.State, kind, times int) {
	noted(s, func(b *strings.Builder) {
		dec := json.NewDecoder(strings.NewReader(`{"X":1} [2] 3 "4" `))
		for range times {
			var t json.Token
			dec.Decode(&t)
		}
		func() {
			defer caught(b, "Decode")
			var to *Inner
			var row *[2]int
			var no any
			switch kind {
			case 0:
				b.WriteString(Fault(dec.Decode(&to.X)))
			case 1:
				b.WriteString(Fault(dec.Decode(&row[1])))
			case 2:
				b.WriteString(Fault(dec.Decode(to)))
			case 3:
				b.WriteString(Fault(dec.Decode(no)))
			case 4:
				no = Inner{}
				b.WriteString(Fault(dec.Decode(no)))
			case 5:
				b.WriteString(Fault(dec.Decode(&no)))
			case 6:
				no = to
				b.WriteString(Fault(dec.Decode(&no)))
			case 7:
				no = &to
				b.WriteString(Fault(dec.Decode(no)))
			}
		}()
		fmt.Fprintf(b, "\nat %d, more %t\n", dec.InputOffset(), dec.More())
		var v any
		err := dec.Decode(&v)
		fmt.Fprintf(b, "then %s, %s at %d\n", Shown(v), Fault(err), dec.InputOffset())
	})
}

// Selves are texts for Within.
var Selves = []string{"[]", "[1]", "[1,2]", "[1,2,3,4,5]", "[[]]", "[1,[]]", "[1,[],3]", "[1,[2],3]", "[1,[2,3,4,5,6,7],8,9]", "[[1],2]", "[[1,2,3],4,5]", "[[[1,2]],3]", "[[],1,2]", "[null,1]", "[1,null,2]", "[1,{},2]", "{}", "[1,[null],2]", "[1,[2,[3,4,5]],6]", "[1,[2,[]],6,7]", "7", "null", `{"a":[1]}`}
