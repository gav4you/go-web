package late

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

type record struct {
	ID       int            `json:"id"`
	Name     string         `json:"name,omitempty"`
	Ratio    float64        `json:"ratio"`
	On       bool           `json:"on"`
	Tags     []string       `json:"tags"`
	Point    point          `json:"point"`
	Next     *record        `json:"next,omitempty"`
	Fixed    [2]int         `json:"fixed"`
	Table    map[string]int `json:"table,omitempty"`
	Numbers  map[int]string `json:"numbers"`
	Skipped  string         `json:"-"`
	Small    uint8          `json:"small"`
	NoTag    int
	private  int
	List     []point       `json:"list,omitempty"`
	Unsigned uint          `json:"unsigned"`
	Signs    map[uint8]int `json:"signs,omitempty"`
}

type point struct {
	X int     `json:"x"`
	Y float64 `json:"y"`
}

type tree struct {
	Next *tree `json:"n"`
	List []tree
}

// depths reads long and deep texts.
func depths(s *conform.State) {
	for _, n := range []int{9999, 10000, 10001, 30000} {
		var r record
		err := json.Unmarshal([]byte(`{"id":1,"x":`+strings.Repeat("[", n-1)+strings.Repeat("]", n-1)+"}"), &r)
		s.Bool(err == nil)
		s.Int(r.ID)
	}
	for _, n := range []int{0, 1, 1000, 9999, 10000, 10001} {
		var first *tree
		for range n {
			first = &tree{Next: first}
		}
		text, err := json.Marshal(first)
		s.Bool(err == nil)
		s.Int(len(text))
		// More of the text comes after the deepest place.
		var t tree
		err = json.Unmarshal([]byte(strings.Repeat(`{"n":`, n)+"null"+strings.Repeat(`,"List":[{},{"n":{}}]}`, n)), &t)
		s.Bool(err == nil)
		levels, parts := 0, 0
		for t := &t; t != nil; t = t.Next {
			levels++
			parts += len(t.List)
		}
		s.Int(levels, parts)
	}
	circles(s)
	for _, part := range []string{"a\\n", `\\`, `\"`, "a", "é", "0.5", " ", `\u05d0`} {
		var r record
		err := json.Unmarshal([]byte(`{"id":1.0,"name":"`+strings.Repeat(part, 200000)+`"}`), &r)
		s.Bool(err == nil)
		s.Int(len(r.Name), r.ID, len(strings.TrimSpace(r.Name+"x"+r.Name)))
	}
	var many struct{ Floats []float64 }
	err := json.Unmarshal([]byte(`{"floats":[`+strings.Repeat("0.5,", 100000)+"0.25]}"), &many)
	sum := 0.0
	for _, x := range many.Floats {
		sum += x
	}
	s.Bool(err == nil)
	s.Float(sum)
}

// Types that need each other, and types that contain themselves.
type egg struct {
	N      int
	Hen    *hen           `json:",omitempty"`
	Nest   []hen          `json:",omitempty"`
	Boxes  boxes          `json:",omitempty"`
	Rooms  rooms          `json:",omitempty"`
	Shelf  shelves        `json:",omitempty"`
	Others map[string]egg `json:",omitempty"`
}

type hen struct {
	N    int
	Eggs [2]*egg
}

type (
	boxes   []boxes
	rooms   map[string]rooms
	shelves []drawers
	drawers map[int]shelves
)

// circles writes values that contain themselves, which is an error, and values
// that only have the same part twice.
func circles(s *conform.State) {
	write := func(e *egg) {
		text, err := json.Marshal(e)
		s.Bool(err == nil, text == nil)
		s.Text(string(text))
		if err != nil {
			return
		}
		var again egg
		err = json.Unmarshal(text, &again)
		s.Bool(err == nil)
		text, _ = json.Marshal(again)
		s.Text(string(text))
	}
	h := &hen{N: 1}
	e := &egg{N: 2, Hen: h, Nest: []hen{{N: 3}, {N: 4, Eggs: [2]*egg{nil, {N: 5}}}}}
	write(e)
	h.Eggs[1] = &egg{N: 6, Others: map[string]egg{"b": {N: 7}, "a": {N: 8, Hen: &hen{}}}}
	write(e)
	h.Eggs[0] = h.Eggs[1]
	write(e)
	h.Eggs[0] = e
	write(e)
	write(&egg{Boxes: boxes{{}, nil, {{}, {nil}}}, Rooms: rooms{"x": {"y": {}, "z": nil}}, Shelf: shelves{{4: {{5: {}}}}, nil}})
	round := boxes{nil}
	round[0] = round
	write(&egg{Boxes: round})
	in := rooms{}
	in["x"] = in
	write(&egg{Rooms: in})

	// Two ways forward from each of many places in a circle.
	var ring []*hen
	for i := range 400 {
		ring = append(ring, &hen{N: i})
	}
	for i, h := range ring {
		h.Eggs = [2]*egg{{Hen: ring[(i+1)%400]}, {Hen: ring[(i+2)%400]}}
	}
	write(&egg{Hen: ring[0]})

	// Reading into a circle changes each part of it several times.
	own := &egg{N: 1, Hen: &hen{N: 2}}
	own.Hen.Eggs = [2]*egg{own, own}
	err := json.Unmarshal([]byte(`{"Hen":{"Eggs":[{"N":3,"Hen":{"N":4}},{"Hen":{"N":5,"Eggs":[null]},"N":6}]}}`), own)
	s.Bool(err == nil, own.Hen.Eggs[0] == nil, own.Hen.Eggs[1] == nil)
	s.Int(own.N, own.Hen.N)
	own.Hen.Eggs[1] = own
	err = json.Unmarshal([]byte(`{"Hen":{"Eggs":[{},{"Hen":null}]},"N":7}`), own)
	s.Bool(err == nil, own.Hen == nil)
	s.Int(own.N)

	var none *egg
	s.Bool(json.Unmarshal([]byte("{}"), none) == nil, json.Unmarshal([]byte("null"), none) == nil)
	write(none)
	for _, text := range []string{`{"Boxes":[1,[[]],"x"],"N":1}`, `{"Rooms":{"a":{"b":7,"c":{}}}}`, `{"Shelf":[{"1":[],"x":[]},[]],"Nest":[{"Eggs":[{"N":"1"},{"N":2}]}],"N":true}`} {
		var e egg
		err := json.Unmarshal([]byte(text), &e)
		s.Bool(err == nil)
		write(&e)
	}
}

// Reading reads JSON of every kind.
func Reading(s *conform.State, b *web.Browser, e web.Event) {
	for _, text := range []string{
		`{}`, `null`, ` {"id" : 5 } `, `{"id":-7,"name":"é\u05d0\ud83d\ude00\n","ratio":1.5e3,"on":true}`,
		`{"ID":1,"Name":"case","RATIO":2}`, `{"id":1,"ID":2}`, `{"ID":2,"id":1}`,
		`{"tags":["a",null,"c"],"point":{"x":1,"y":2.5},"next":{"id":2,"next":{"id":3}}}`,
		`{"tags":null,"point":null,"next":null,"fixed":null,"table":null,"id":null,"name":null,"on":null,"ratio":null}`,
		`{"fixed":[1]}`, `{"fixed":[1,2,3]}`, `{"table":{"a":1,"b":2},"numbers":{"1":"one","-2":"two"}}`,
		`{"numbers":{"x":"bad","3":"three"}}`, `{"small":255}`, `{"small":256}`, `{"small":-1}`, `{"unsigned":-1}`,
		`{"id":"5"}`, `{"id":5.5}`, `{"id":true,"name":"after"}`, `{"name":5,"id":6}`, `{"on":"true","id":7}`, `{"tags":{},"id":8}`,
		`{"tags":["a",5,"b"],"id":9}`, `{"point":[],"id":10}`, `{"point":{"x":"no","y":3}}`, `{"list":[{"x":1},{"y":2},{}]}`,
		`{"unknown":{"deep":[1,2,{"a":null}]},"id":11}`, `{"Skipped":"no","skipped":"no","private":4,"notag":12}`,
		`{"name":"\ud800"}`, `{"name":"\ud800x\udc00"}`, `{"name":"\u0000\u001f\u007f\u2028"}`, `{"ratio":-0.0}`, `{"ratio":-0}`, `{"id":-0}`,
		`{"ratio":0.1}`, `{"ratio":123456789012345678}`, `{"ratio":1E-7}`, `{"ratio":5.0,"name":"5.0 \"6.0\" 1e5","id":4}`, `{"id":5.0,"on":true}`, `{"id":1e2}`, `{"ratio":1e400}`, `{"ratio":-1.0E+2,"tags":["1.5",2.5,"3"],"point":{"y":0.5e1}}`,
		`{"ratio":1` + strings.Repeat("0", 400) + `}`, `{"id":1` + strings.Repeat("0", 400) + `}`, `{"small":25.0}`, `{"small":-0}`, `{"unsigned":-0}`, `{"signs":{"+1":1,"-0":2,"1":3}}`, `{"\u0131d":3}`, `{"\u017fmall":3}`, `{"NAME":"a","Tags":["b"]}`, `{"numbers":{"1.0":"a","01":"b","-0":"c"}}`,
		`{"numbers":{"01":"a","1":"b"}}`, `{"numbers":{"1":"a","01":"b"}}`, `{"numbers":{"+1":"a","2":"b","1":"c"}}`, `{"numbers":{"3":"a","0":"b","-0":"c","3":"d"}}`,
		`{"id":1,"id":2}`, `{"id":1,"id":"x"}`, `{"id":"x","id":2,"name":"a"}`, `{"point":{"x":1},"point":{"y":2}}`, `{"point":{"x":1},"Point":null}`, `{"list":[{"x":1},{"x":2}],"list":[{"y":3}]}`, `{"next":{"id":1},"next":{"name":"n"}}`, `{"next":{"id":1},"next":null,"next":{"name":"n"}}`, `{"table":{"a":1,"a":"x","a":3}}`, `{"table":{"a":1},"table":{"b":2}}`, `{"table":{"a":1},"table":null}`, `{"a\u0062":1,"ab":2,"id":3}`,
		`{"ratio":1.5,"id":"0.5"}`, `{"ratio":1.5,"point":{"y":"0.5","x":2}}`, `{"ratio":"0.5","point":{"y":1.5}}`, `{"tags":["0.5"],"ratio":2.5}`, `{"ratio":[0.5],"id":1}`,
		`{"id":9223372036854775807}`, `{"id":-9223372036854775808}`, `{"id":9223372036854775808}`, `{"unsigned":18446744073709551615}`, `{"unsigned":18446744073709551616}`, `{"id":0,"ratio":18446744073709551616}`, `{"numbers":{"9007199254740993":"a","9007199254740992":"b"}}`, `{"numbers":{"9223372036854775808":"a"}}`,
		`{"name":"\\"}`, `{"name":"\\\""}`, `{"name":"\"","id":1.0}`, `{"name":"a\\","id" : 1.0}`, `{"name":"{[1.5,\"b\": 2","id":1}`, "{\"id\"\t:\n1 , \"name\"  :\"x\"}", `{"a:b":1,"a:b":2,"id":5}`, `{"":1,"":2,"id":6}`, `{"__proto__":{"id":1},"id":7,"id":8}`, `{"table":{"__proto__":4,"constructor":5}}`,
		``, ` `, `{`, `}`, `[]`, `"x"`, `5`, `{"id":}`, `{"id":1,}`, `{'id':1}`, `{"id":01}`, `{"id":+1}`, `{"id":.5}`, `{"id":1.}`, `{"id":1}x`, `{"id":1} {}`, `nul`, `NaN`, `{"id":NaN}`, "{\"name\":\"a\nb\"}", `{"name":"\x"}`, `{"name":"\u12"}`, `[1,2`, "\ufeff{}", `{"id":1}//`, `{"a":1 "b":2}`, "\u00a0{}", `{"id":0x10}`, `{"name":"tab	"}`,
	} {
		var r record
		err := json.Unmarshal([]byte(text), &r)
		s.Bool(err == nil)
		keep(s, r)
	}
	// Reading into something that has values already.
	r := record{ID: 1, Name: "old", Point: point{X: 3, Y: 4}, Next: &record{ID: 9}, Table: map[string]int{"old": 1}, Fixed: [2]int{7, 8}}
	same := r.Next
	err := json.Unmarshal([]byte(`{"name":"new","point":{"y":5},"next":{"name":"n"},"table":{"new":2},"fixed":[1]}`), &r)
	s.Bool(err == nil, same == r.Next)
	s.Text(same.Name)
	keep(s, r)
	// Go reads into the elements that a slice has already, or had before.
	r = record{Tags: []string{"a", "b", "c"}, List: []point{{1, 1}, {2, 2}, {3, 3}}}
	tags, list := r.Tags, r.List
	third := &r.List[2]
	for _, text := range []string{
		`{"tags":["x"],"list":[{"x":9}]}`, `{"tags":["y",null],"list":[{},{"y":8}]}`, `{"list":[null,{"x":7},{"y":6}]}`,
		`{"tags":["1","2","3","4"],"list":[{"x":10},{"x":11},{"x":12},{"x":13},{"x":14}]}`, `{"tags":["5"],"list":[{"y":20}]}`,
		`{"tags":[],"list":[]}`, `{"tags":["6"],"list":[{"x":1},{"x":2}]}`, `{"tags":["7",8,"9"],"list":[{"x":"no"},{"x":4}]}`, `{"tags":null,"list":null}`, `{"tags":["z"],"list":[{}]}`,
	} {
		err := json.Unmarshal([]byte(text), &r)
		s.Bool(err == nil)
		keep(s, r)
		keep(s, record{Tags: tags, List: list, ID: third.X})
	}
	type corners struct {
		At [3]point `json:"at"`
	}
	c := corners{[3]point{{1, 1}, {2, 2}, {3, 3}}}
	one, two := &c.At[0], &c.At[2]
	err = json.Unmarshal([]byte(`{"at":[{"y":7}]}`), &c)
	s.Bool(err == nil)
	s.Int(one.X, two.X, c.At[0].X, c.At[2].X)
	near := map[string]point{"a": {1, 2}, "b": {3, 4}}
	places := struct{ Near map[string]point }{near}
	err = json.Unmarshal([]byte(`{"near":{"a":{"y":5},"c":{"x":6}}}`), &places)
	s.Bool(err == nil)
	s.Int(near["a"].X, near["b"].X, near["c"].X, len(near))
	s.Float(near["a"].Y)
	depths(s)
	r.List = append(r.List, point{X: 5})
	list = r.List
	err = json.Unmarshal([]byte(`{"list":[{"y":1},{"y":2}]}`), &r)
	s.Bool(err == nil)
	keep(s, record{List: list})

	// Lists in lists, with a struct at the end of each way.
	var n nests
	err = json.Unmarshal([]byte(`{"a":[[{"x":1},{"y":2}],[{"x":3}]],"b":{"k":[{"x":4}]},"c":[[{"y":5}]],"d":[[6]],"e":[1],"f":[{"x":7},{"x":8},{"x":9}],"g":[{"z":{"x":10}}],"h":[{"x":11},null],"i":[{"Q":12}],"j":{"S":"x"}}`), &n)
	s.Bool(err == nil)
	text, err := json.Marshal(n)
	s.Bool(err == nil)
	s.Text(string(text))
	text, _ = json.Marshal(nests{})
	s.Text(string(text))

	// The place isn't written as &x.
	calls, place := []int{1}, new(point)
	fails := json.NewDecoder(func() io.Reader {
		calls[0] = 3*calls[0] + len(calls)
		return strings.NewReader(`{"x": 5}`)
	}()).Decode(place)
	s.Int(calls[0], place.X)
	s.Bool(fails == nil)
}

type nests struct {
	A [][2]point           `json:"a"`
	B map[string][2]point  `json:"b"`
	C [2][2]point          `json:"c"`
	D [][2]int             `json:"d,omitempty"`
	E [0]int               `json:"e,omitempty"`
	F [2]point             `json:"f,omitempty"`
	G []map[string]point   `json:"g"`
	H []*point             `json:"h"`
	I []struct{ Q, R int } `json:"i"`
	J struct{ S string }   `json:"j"`
}

func keep(s *conform.State, r record) {
	s.Int(r.ID, len(r.Tags), r.Point.X, r.Fixed[0], r.Fixed[1], len(r.Table), len(r.Numbers), int(r.Small), r.NoTag, r.private, len(r.List), int(r.Unsigned), r.Table["a"], r.Table["old"])
	s.Text(r.Name, r.Skipped, r.Numbers[1], r.Numbers[-2], r.Numbers[3])
	s.Text(r.Tags...)
	s.Float(r.Ratio, r.Point.Y)
	s.Bool(r.On, r.Next == nil, r.Tags == nil, r.Table == nil)
	s.Int(len(r.Signs), r.Signs[0], r.Signs[1])
	for _, p := range r.List {
		s.Int(p.X)
		s.Float(p.Y)
	}
	if r.Next != nil {
		keep(s, *r.Next)
	}
}

// Writing writes it.
func Writing(s *conform.State, b *web.Browser, e web.Event) {
	write := func(r record) {
		data, err := json.Marshal(r)
		s.Bool(err == nil)
		s.Text(string(data))
	}
	write(record{})
	write(record{ID: -5, Name: "q\"\\/<b>&\u2028\u2029\b\f\n\r\t\u0001\u007fé😀", Ratio: 0.1, On: true, Tags: []string{}, Small: 200, NoTag: 3, private: 4, Skipped: "x", Unsigned: 7})
	write(record{Tags: []string{"a", ""}, Next: &record{ID: 1, List: []point{{1, 2}, {}}}, Table: map[string]int{"b": 1, "a": 2, "é": 3, "\uffff": 4, "\U00010000": 5}, Numbers: map[int]string{10: "x", 9: "y", -1: "z"}, Fixed: [2]int{1, 2}})
	for _, x := range []float64{0, 1, -1.5, 1e20, 1e21, 1.5e300, 1e-6, 1e-7, 1.25e-10, 123456789.125, 5e-324, 100} {
		write(record{Ratio: x})
	}
	list, err := json.Marshal([]point{{X: 1}})
	s.Bool(err == nil)
	s.Text(string(list))
	text, _ := json.Marshal("just text")
	s.Text(string(text))
	number, _ := json.Marshal(5)
	s.Text(string(number) + strconv.Itoa(len(number)))
	ptr, _ := json.Marshal(&point{X: 2})
	s.Text(string(ptr))
	// What is JSON already goes in as it is, also with a byte that is no letter.
	odd, _ := json.Marshal([]json.RawMessage{{'"', 0xff, '"'}})
	s.Text(string(odd))
	s.Int(len(string(odd)))
	// Not every float has a place in JSON.
	zero := float64(s.Count - s.Count)
	for _, x := range []float64{zero / zero, 1 / zero, -1 / zero} {
		data, err := json.Marshal([]point{{X: 1}, {Y: x}})
		s.Bool(err != nil, data == nil)
		s.Text(err.Error())
	}
}
