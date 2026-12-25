package page

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// places goes through parts of emit/runtime.go and emit/json.go where a mistake
// would change an answer that nothing else compares. The slices that append
// makes here have more than 32 bytes. For smaller ones, Go's compiler can choose
// other steps.
func places(s *conform.State, b *web.Browser, e web.Event) {
	for _, n := range []int{5, 7, 10, 100, 200, 300, 1000} {
		for _, more := range []int{1, n - 1, n, n + 1, n + n/2, 2*n - 1, 2 * n, 2*n + 1} {
			s.Int(space(append(make([]int, n), make([]int, more)...)))
			s.Int(spaceOfBytes(append(make([]byte, 8*n), make([]byte, 8*more)...)))
		}
	}
	// After one step there is room for 567 elements, and that is enough.
	s.Int(space(append(make([]int, 300), make([]int, 267)...)))

	// Up to 1,200 bytes, and around 32 KB.
	var sizes []int
	for n := range 145 {
		sizes = append(sizes, n+5)
	}
	sizes = append(sizes, 255, 256, 257, 511, 512, 513, 768, 871, 1000, 1024, 2047, 2048, 2049, 4000, 4094, 4095, 4096, 4097, 5000, 5120, 5121, 6000, 8191, 8192, 8193, 20000)
	for _, n := range sizes {
		s.Int(space(append([]int(nil), make([]int, n)...)), space(append(make([]int, n), 1)))
		s.Int(spaceOfBytes(append([]byte(nil), make([]byte, 8*n)...)), spaceOfBytes(append(make([]byte, 8*n), 1)))
		s.Int(spaceOfTexts(append([]string(nil), make([]string, n)...)), spaceOfTexts(append(make([]string, n), "")))
		s.Int(spaceOfNodes(append([]*conform.Node(nil), make([]*conform.Node, n)...)), spaceOfNodes(append(make([]*conform.Node, n), nil)))
	}

	// A full slice that was cut from another one.
	list := make([]int, 40)
	for i := range list {
		list[i] = i
	}
	for i := range 30 {
		more := append(list[i:], 99)
		s.Int(more[0], len(more))
		s.Int(space(more))
	}

	// JSON makes room of its own.
	for _, text := range []string{"", "seven b", "a text that is longer than thirty-two bytes"} {
		out, _ := json.Marshal(struct{ T string }{text})
		s.Text(string(out))
		s.Int(spaceOfBytes(out))
	}
	for _, text := range []string{"[1]", "[1,2]", "[1,2,3]", "[1,2,3,4,5,6,7,8,9]"} {
		var to struct{ L []int }
		s.Bool(json.Unmarshal([]byte(`{"L":`+text+`}`), &to) == nil)
		s.Int(len(to.L))
		s.Int(space(to.L))
	}
	short := []int{1, 2, 3, 4, 5}
	to := struct{ L []int }{short[1:3]}
	s.Bool(json.Unmarshal([]byte(`{"L":[10,20,30,40,50,60,70]}`), &to) == nil)
	s.Int(to.L...)
	s.Int(short...)
	s.Int(space(to.L))

	// Names that every object has in JavaScript, or that stand for nothing there.
	var odd struct {
		A int `json:"undefined"`
		B int `json:"constructor"`
	}
	for _, text := range []string{`{"x":1}`, `{"toString":2,"__proto__":3,"hasOwnProperty":4}`, `{"constructor":5}`, `{"UNDEFINED":6}`, `{"undefined":7,"null":8}`} {
		s.Bool(json.Unmarshal([]byte(text), &odd) == nil)
		s.Int(odd.A, odd.B)
	}

	// The bytes of a text are counted in steps of 64.
	for _, n := range []int{31, 32, 33, 63, 64, 65, 96, 128} {
		t, u := strings.Repeat("é", n), strings.Repeat("a", n)+"é"
		s.Int(len(t[10:]))
		s.Text(t[10:], t[len(t)-4:], t[:4], u[10:], u[len(u)-2:])
	}
	// The first and the last letter with each number of bytes.
	for i, r := range "a\u007fb\u0080c\u07ffd\u0800e\uffffg\U00010000h\U0010ffffi" {
		s.Int(i, int(r))
	}
	_, err := strconv.Atoi("\x0e\x0f\x06")
	s.Text(err.Error())

	for _, x := range []float64{0, 0.25, 0.5, 0.99, 1, 1.5, 4294967295.5, 1e15} {
		s.Int(int(uint(x)), int(uint64(x)))
	}
	for _, x := range []float64{-0.5, -1.5, 0.5, 1.5, -1e15, 1e15, -1 << 63} {
		s.Int(int(x), int(int64(x)))
	}
}

// space is how many elements append can add to a slice before it makes a copy.
// While there is room, two slices that come from the same one share the next
// element, and the second append changes both.
func space(s []int) int {
	for n := 0; ; n++ {
		x, y := append(s, 1), append(s, 2)
		if x[len(s)] == 1 {
			return n
		}
		s = y
	}
}

func spaceOfBytes(s []byte) int {
	for n := 0; ; n++ {
		x, y := append(s, 1), append(s, 2)
		if x[len(s)] == 1 {
			return n
		}
		s = y
	}
}

func spaceOfTexts(s []string) int {
	for n := 0; ; n++ {
		x, y := append(s, "1"), append(s, "2")
		if x[len(s)] == "1" {
			return n
		}
		s = y
	}
}

func spaceOfNodes(s []*conform.Node) int {
	one, two := &conform.Node{}, &conform.Node{}
	for n := 0; ; n++ {
		x, y := append(s, one), append(s, two)
		if x[len(s)] == one {
			return n
		}
		s = y
	}
}
