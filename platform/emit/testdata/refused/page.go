// Package refused holds Go that page code can't use. Every line that has to be
// refused says so, with a part of the message. The test fails if a line is
// accepted, or if a line without such a comment is refused.
package refused

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"log"
	"math"
	"os"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/gav4you/go-web/platform/emit/testdata/refused/other"
	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/canvas"
)

var Page = web.Page[State]{Open: Open, Actions: []web.Action[State]{
	{Name: "concurrency", Do: concurrency},
	{Name: "types", Do: types},
	{Name: "statements", Do: statements},
	{Name: "library", Do: library},
	{Name: "mistakes", Do: mistakes},
	{Name: "order", Do: order},
	{Name: "requests", Do: requests},
	{Name: "drawings", Do: drawings},
	{Name: "trusted", Do: trusted},
	{Name: "addresses", On: "popstate", Do: addresses},
	{Name: "constants", Do: constants},
	{Name: "jsons", Do: jsons},
	{Name: "functions", Do: functions},
	{Name: "values", Do: values},
	{Name: "ways", Do: ways},
	{Name: "crashes", Do: crashes},
	{Name: "recursion", Do: recursion},
}}

type State struct {
	Count int
	List  []int
	Point Point
	Map   map[string]int
	Next  *State
}

type Point struct{ X, Y int }

func (p *Point) Move() int { p.X++; return p.X }
func (p Point) Sum() int   { return p.X + p.Y }

func (p Point) Plus(n int) int { return p.X + n }

type shape interface{ Area() int }

func (p Point) Area() int { return p.X * p.Y }

type number int

func (n *number) set() int { *n = 5; return 1 }

func Open(s *State, b *web.Browser, start web.Start) {
	s.Count = other.Total
}

func next(s *State) int { s.Count++; return s.Count }

func concurrency(s *State, b *web.Browser, e web.Event) {
	go next(s) // refused: go: ask the Browser
	defer next(s)
	c := make(chan int) // refused: chan int
	c <- 1              // refused: channel
	<-c                 // refused: the operator <-
	select {}           // refused: channel
	var m sync.Map      // refused: sync.Map
	m.Clear()           // refused: sync.Map
	defer func() { recover() }()
	defer runtime.GC()       // refused: runtime.GC
	defer debug.PrintStack() // refused: debug.PrintStack
	var wg sync.WaitGroup
	defer wg.Done()
	n, ok := <-c // refused: the operator <-
	_, _ = n, ok
}

func types(s *State, b *web.Browser, e web.Event) {
	var z complex128 = 1 // refused: complex128
	_ = z
	var huge [1 << 28]bool // refused: an array with 268435456 elements
	_ = huge
	var a any = z                   // refused: complex128
	_ = a.(complex128)              // refused: complex128
	_, _ = a.(*uintptr)             // refused: uintptr
	a = os.ModeDir                  // refused: (io/fs.FileMode).String, and an interface with this value
	a = other.List[*error]{}        // fine, as opposed to the next one
	a = other.List[**map[any]int]{} // refused: map[any]int
	seen := map[any]int{}           // refused: map[any]int
	seen[1]++                       // refused: map[any]int
	marks := map[shape]int{}        // refused: map[refused.shape]int
	marks[s.Point] = 1              // refused: map[refused.shape]int
	sizes := map[*uintptr]int{}     // refused: uintptr
	_ = sizes
	n := 5
	p := &n
	*p = 6
	var arr [3]int
	s.List = arr[:]
	pa := &arr
	pa[0] = 1
	pp := &pa
	(*pp)[1] = len(pa) + len(*pp) + cap(pa)
	pc := &z // refused: complex128
	*pc = 1  // refused: complex128
	s.List = pa[:1:2]
	pa = (*[3]int)(s.List) // refused: a conversion from []int to *[3]int: a browser has no array that is a part of a slice
	s.List = s.List[:1:2]
	s.Count = cap(s.List) + cap(s.List[:1])
	floats := map[float64]int{} // refused: map[float64]int
	floats[1] = 1               // refused: map[float64]int
	clear(floats)
	keys := map[Point]int{} // refused: map[refused.Point]int
	keys[s.Point] = 1       // refused: map[refused.Point]int
	var l other.List[uint8] // fine for these types, but not for the next ones
	_ = l.First()
	var l2 other.List[uintptr] // refused: uintptr
	_ = l2.Items
	first := (*other.List[uintptr]).Last
	_ = first
	var u uintptr // refused: uintptr
	_ = u
	mode := os.ModeDir
	s.Count = int(mode)
	_ = mode.IsDir() // refused: (io/fs.FileMode).IsDir
	var v number
	v.set()
}

func generic[T any](x T) T { return x } // refused: uintptr (in refused.generic[*uintptr], which testdata/refused/page.go:<f := generic[*uintptr]> needs)

func address[T any](x T) *T { // refused: complex64 (in refused.address[complex64], which
	return &x // refused: complex64 (in refused.address[complex64], which
}

func behind[T any](x T) T {
	go generic(x) // refused: go: ask the Browser for something and handle the event instead. A web.Job does long work beside the page (in refused.behind[string], which
	return x
}

func unused[T any](x T) chan T { return make(chan T) } // nobody uses it

type couple[A, B any] struct {
	a A
	b B
}

func (p couple[A, B]) both() bool { return any(p.a) == any(p.b) }

func (p couple[A, B]) sum() (n complex128) { return n } // refused: complex128 (in refused.couple[int, string].sum, which

func functions(s *State, b *web.Browser, e web.Event) {
	s.Count = generic(1)
	_ = address(1)
	_ = address(s.Point).X
	_ = address(complex64(1)) // refused: complex64
	_ = behind("text")
	_ = couple[int, string]{}.both()
	_ = couple[int, string].sum
	_ = unsafe.String(nil, 0) // refused: unsafe.String here
	f := generic[*uintptr]
	_ = f
	print("x")          // refused: print here: println and fmt.Print write
	println(1, s.List)  // refused: println for []int: fmt.Println shows everything
	println(float32(1)) // refused: println for float32
	h := fmt.Sscan      // refused: fmt.Sscan: packages strconv and strings
	_ = h
	_ = unsafe.Pointer(nil) // refused: unsafe
	_ = recover()
	_ = runtime.NumGoroutine() // refused: runtime.NumGoroutine
	_ = debug.Stack()          // refused: debug.Stack
}

type wrap struct{ *Point }

func two() (int, int)      { return 1, 2 }
func many(list ...int) int { return len(list) }

func statements(s *State, b *web.Browser, e web.Event) {
	i := 0
	for i = range 3 {
	}
	for i, s.List[i] = range s.List {
	}
	walk := func(yield func(complex64) bool) {}
	for x := range walk { // refused: complex64
		s.Count = int(real(x))
	}
	for x := range slices.Values(s.List) {
		defer println(x)
		defer println(s.List) // refused: println for []int: fmt.Println shows everything
	}
	pull, _ := iter.Pull(none) // refused: iter.Pull
	_ = pull
	for range &[3]int{} {
	}
	for range &[3]uintptr{} { // nobody looks at these
	}
	for _, x := range &[3]uintptr{} { // refused: uintptr
		_ = x
	}
	for range pipe { // refused: range over chan int
	}
	var w wrap
	w.Point, w.X = &s.Point, 1 // refused: a left side that depends on another one
	switch s.List {            // refused: a switch on []int
	case nil:
	}
}

func library(s *State, b *web.Browser, e web.Event) {
	fmt.Scanln(&s.Count)                  // refused: fmt.Scanln: a page has no standard input
	log.Printf("x")                       // refused: log.Printf: fmt.Println writes
	fmt.Fprintln(os.Stderr, "x")          // refused: the standard library type os.File
	time.Sleep(time.Second)               // refused: time.Sleep: use Browser.After
	_ = time.NewTimer(time.Second).Stop() // refused: time.NewTimer: use Browser.After
	_, _ = time.LoadLocation(e.Value)     // refused: time.LoadLocation with a name that isn't constant
	load := time.LoadLocation             // refused: time.LoadLocation with a name that isn't constant
	_, _ = load("UTC")
	_, _ = rand.Int(rand.Reader, nil)    // refused: rand.Int
	_ = sync.NewCond(nil)                // refused: sync.NewCond
	_, _ = strconv.ParseComplex("1", 64) // refused: strconv.ParseComplex
	var sb strings.Builder
	sb.WriteString("x")
	_ = sb.Cap()         // refused: (*strings.Builder).Cap
	_ = runtime.NumCPU() // refused: runtime.NumCPU
}

func mistakes(s *State, b *web.Browser, e web.Event) {
	var err error = &trouble{}
	var t trouble
	p := &t
	_ = errors.As(err, p)
	_ = errors.As(err, t)        // refused: this: Go would panic, because refused.trouble is not a pointer
	_ = errors.As(err, &s.Count) // refused: this: Go would panic, because int is not an error
	as := errors.As
	_ = as
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) {
		s.Count = int(syntax.Offset)
	}
	_ = json.SyntaxError{Offset: 5}
	var kind *json.UnmarshalTypeError
	if errors.As(err, &kind) {
		s.Count = int(kind.Offset) + len(kind.Value+kind.Struct+kind.Field)
		_ = kind.Type // refused: the field Type of json.UnmarshalTypeError
	}
	err = &json.MarshalerError{Err: err}
	err = &json.MarshalerError{Type: nil} // refused: the field Type of json.MarshalerError
	err = &json.UnmarshalFieldError{}     // refused: json.UnmarshalFieldError
}

func addresses(s *State, b *web.Browser, e web.Event) {
	b.PushAddress("/shop?size=L")
	b.PushAddress(e.Address)
	b.PushAddress("https://shop.example/")      // refused: PushAddress only changes what stands behind the name of this website
	b.PushAddress("//shop.example/")            // refused: PushAddress only changes what stands behind the name of this website
	b.ReplaceAddress("mailto:ann@shop.example") // refused: ReplaceAddress only changes what stands behind the name of this website
	b.ReplaceAddress("?at=12:30")
	b.OpenPage("https://shop.example/") // refused: OpenPage only opens pages of this website, and OpenWebsite those of others
	b.OpenPage("/cart")
	b.OpenWebsite("https://shop.example/")
}

func requests(s *State, b *web.Browser, e web.Event) {
	b.Fetch("requests", "/x", 5)                // refused: no answer comes from a server within 5. 5 seconds are 5000
	b.Refetch("requests", "/x", 0)              // refused: no answer comes from a server within 0. 5 seconds are 5000
	b.PostForm("requests", "/x", nil, 10)       // refused: no answer comes from a server within 10. 5 seconds are 5000
	b.Post("requests", "/x", "kind=milk", 5000) // refused: Post sends JSON
	b.Put("requests", "/x", "{", 5000)          // refused: Put sends JSON
	b.Put("requests", "/x", "", 5000)
	b.Post("requests", "/x", `{"kind": "milk"}`, s.Count)
	b.Fetch("request", "/x", 5000)      // refused: the page has no action "request"
	b.SetAttr("x", "className", "big")  // refused: the attribute is called "class", and not "className"
	b.RemoveAttr("x", "htmlFor")        // refused: the attribute is called "for"
	b.SetAttr("x", "disabled", "false") // refused: "disabled" is on as soon as it is there
	b.SetAttr("x", "aria-hidden", "false")
	b.ReadText("request", web.File{}) // refused: the page has no action "request"
	b.SetCookie("two words", "x", 1)  // refused: a cookie can't be called "two words"
	b.Match("nothing", "print")       // refused: the page has no action "nothing"
	b.Match("requests", "width: 9px") // refused: a condition stands in brackets
	b.Match("requests", "(hover)")
	b.Measure("nothing", "x")         // refused: the page has no action "nothing"
	b.WhenVisible("nothing", "x")     // refused: the page has no action "nothing"
	b.WhenHidden("nothing", "x")      // refused: the page has no action "nothing"
	b.Copy("nothing", "x")            // refused: the page has no action "nothing"
	b.Listen("nothing", "/news")      // refused: the page has no action "nothing"
	b.ListenAlways("nothing", "ws:/") // refused: the page has no action "nothing"
	b.Listen("requests", "/ws://")
	b.Listen("requests", "wss://shop.example/news")       // refused: Listen hears server-sent events, which come with http or https
	b.ListenAlways("requests", "WS://127.0.0.1/news")     // refused: ListenAlways hears server-sent events, which come with http or https
	b.Stream(web.Request{Action: "nothing"})              // refused: the page has no action "nothing"
	b.Stream(web.Request{Action: "requests", Timeout: 5}) // refused: no answer comes from a server within 5. 5 seconds are 5000

	b.Send(web.Request{Action: "requests", Address: "/x", Timeout: 0})
	b.Send(web.Request{Address: "/x"})                                                // refused: this request needs an Action
	b.Send(web.Request{Action: "request"})                                            // refused: the page has no action "request"
	b.Send((web.Request{"request", "", "", nil, "", nil, nil, web.File{}, false, 0})) // refused: the page has no action "request"
	b.Send(web.Request{Action: "requests", Timeout: 5})                               // refused: no answer comes from a server within 5. 5 seconds are 5000
	b.Send(web.Request{Action: "requests", Timeout: s.Count})
	b.Send(web.Request{Action: "requests", Method: "delete"}) // refused: methods have capital letters: "DELETE"
	b.Send(web.Request{Action: "requests", Method: "DELTE"})  // refused: no server knows the method "DELTE". Is it "DELETE"?
	b.Send(web.Request{Action: "requests", Method: "PURGE"})
	b.Send(web.Request{Action: "requests", Method: "GET", Body: "{}"})      // refused: a browser sends no Body with the method GET
	b.Send(web.Request{Action: "requests", Method: "HEAD", Files: e.Files}) // refused: a browser sends no Files with the method HEAD
	b.Send(web.Request{Action: "requests", Method: "GET", Form: e.Form()})
	b.Send(web.Request{Action: "requests", Body: "{}", Form: e.Form()})           // refused: a request has either a Body or Form
	b.Send(web.Request{Action: "requests", BodyFile: web.File{}, Files: e.Files}) // refused: a request has either a BodyFile or Files
	b.Send(web.Request{Action: "requests", Form: e.Form(), Files: e.Files})
	b.Send(web.Request{Action: "requests", Body: "kind=milk"})                                       // refused: this Body isn't JSON
	b.Send(web.Request{Action: "requests", Body: "kind=milk", Header: web.Header{"X-Kind": "milk"}}) // refused: this Body isn't JSON
	b.Send(web.Request{Action: "requests", Body: "kind=milk", Header: web.Header{"content-type": "text/plain"}})
	b.Send(web.Request{Action: "requests", Body: "kind=milk", Header: web.Header{e.Value: "text/plain"}})
	b.Send(web.Request{Action: "requests", Body: "kind=milk", Header: kinds})
	b.Send(web.Request{Action: "requests", Header: web.Header{"two words": "x"}})                                      // refused: a header can't be called "two words"
	b.Send(web.Request{Action: "requests", Header: web.Header{"cookie": "a=b"}})                                       // refused: browsers don't let a page set the header cookie
	b.Send(web.Request{Action: "requests", Header: web.Header{"Sec-Fetch-Site": "none"}})                              // refused: browsers don't let a page set the header Sec-Fetch-Site
	b.Send(web.Request{Action: "requests", Files: e.Files, Header: web.Header{"Content-Type": "multipart/form-data"}}) // refused: leave the Content-Type to the browser
}

func drawings(s *State, b *web.Browser, e web.Event) {
	b.NextFrame("nothing") // refused: the page has no action "nothing"
	b.NextFrame("drawings")
	canvas.MeasureText(b, "nothing", "chart", "9px serif", e.Value) // refused: the page has no action "nothing"
	canvas.MeasureText(b, "drawings", "nothing", "nothing", "nothing")
	canvas.File(b, "nothing", "chart", "chart.png", 0)  // refused: the page has no action "nothing"
	canvas.File(b, "drawings", "chart", "chart.gif", 0) // refused: a canvas can become a file that ends in ".png", ".jpg" or ".webp", and not "chart.gif"
	canvas.File(b, "drawings", "chart", "chart", 0)     // refused: and not "chart"
	canvas.File(b, "drawings", "chart", "Chart.JPEG", 0)
	canvas.File(b, "drawings", "chart", e.Value+".gif", 0)

	var d canvas.Drawing
	d.TextAlign("middle")    // refused: TextAlign can't be "middle", but one of start, end, left, right, center
	d.TextBaseline("center") // refused: TextBaseline can't be "center", but one of alphabetic, top, hanging, middle, ideographic, bottom
	d.LineCap("rounded")     // refused: LineCap can't be "rounded", but one of butt, round, square
	d.LineJoin("round")
	d.LineJoin(e.Value)
	d.GlobalCompositeOperation("add") // refused: GlobalCompositeOperation can't be "add", but one of source-over,
	d.FillText("middle", 0, 0)
	canvas.Draw(b, "chart", d)
}

var kinds = web.Header{"Content-Type": "text/plain"}

type mine web.Event

type noted struct {
	web.Event
	Count int
}

func trusted(s *State, b *web.Browser, e web.Event) {
	b.SetHTML("x", e)
	b.AddHTML("x", web.Event{Body: "<b>x</b>"})        // refused: AddHTML takes the event with a reply
	b.AddHTMLFirst("x", (web.Event{Body: "<b>x</b>"})) // refused: AddHTMLFirst takes the event with a reply
	b.SetHTML("x", noted{e, 1}.Event)
	e.HTML = true         // refused: only the browser can say that a reply is HTML from your server
	e.Body = "<b>x</b>"   // refused: SetHTML trusts what your server has sent, so page code can't change Body
	e.Body += "<b>x</b>"  // refused: SetHTML trusts what your server has sent, so page code can't change Body
	_, e.HTML = kinds[""] // refused: only the browser can say that a reply is HTML from your server
	p := &e.HTML          // refused: only the browser can say that a reply is HTML from your server
	_ = p
	k := noted{Event: web.Event{HTML: false, Body: e.Body}}
	k.Body = "x" // refused: SetHTML trusts what your server has sent, so page code can't change Body
	k.Count = 2
	k.ID = "x"
	_ = mine{HTML: true}         // refused: only the browser can say that a reply is HTML from your server
	_ = &web.Event{HTML: e.HTML} // refused: only the browser can say that a reply is HTML from your server
	for e.HTML = range either {  // refused: only the browser can say that a reply is HTML from your server
	}
	for _, e.Body = range []string{"x"} { // refused: SetHTML trusts what your server has sent, so page code can't change Body
	}
}

func either(yield func(bool) bool) { yield(true) }

func constants(s *State, b *web.Browser, e web.Event) {
	x := float32(1)
	_ = x
	var y struct{ __proto__ int } // refused: a field called __proto__
	_ = y
}

type tagged struct {
	N int `json:"n,string"`
}

type twice struct {
	A int `json:"a"`
	B int `json:"A"`
}

type small struct {
	price string
}

type mixed struct {
	Price string
	count int `json:"count"`
}

type spaced struct {
	A int `json:"a b"`
}

type proto struct {
	A int `json:"__proto__"`
}

type embeds struct {
	Point
}

type raw struct {
	R json.RawMessage
	B []byte
	F float32
}

type broken struct{ Why json.UnmarshalTypeError }

type rest struct {
	A    int
	More map[string]int `json:",embed"`
}

type day struct {
	At time.Time `json:"at,format:DateOnly"`
}

type stored struct{ C chan int }

type own struct{ N int }

func (o own) MarshalJSON() ([]byte, error) { return nil, nil }

type key int

func (k key) MarshalText() ([]byte, error) { return nil, nil }
func (k *key) UnmarshalText([]byte) error  { return nil }

func jsons(s *State, b *web.Browser, e web.Event) {
	data := []byte(e.Body)
	var t tagged
	_ = json.Unmarshal(data, &t)
	var w twice
	_ = json.Unmarshal(data, &w)
	var p spaced
	_ = json.Unmarshal(data, &p)
	var l small
	_ = json.Unmarshal(data, &l)
	var x mixed
	_ = json.Unmarshal(data, &x)
	var q proto
	_ = json.Unmarshal(data, &q)
	var m embeds
	_ = json.Unmarshal(data, &m)
	var r raw
	_ = json.Unmarshal(data, &r)
	_, _ = json.Marshal(own{})
	var k map[key]int
	_ = json.Unmarshal(data, &k)
	_, _ = json.Marshal(k)
	_, _ = json.Marshal(json.SyntaxError{})
	_, _ = json.Marshal(broken{})          // refused: JSON for json.UnmarshalTypeError, because page code doesn't have its fields
	_ = json.Unmarshal(data, &[]*broken{}) // refused: JSON for json.UnmarshalTypeError, because page code doesn't have its fields
	_, _ = json.Marshal(rest{})            // refused: JSON for refused.rest: the option embed of More
	_, _ = json.Marshal([]day{})           // refused: JSON for refused.day: the option format of At, which is an error in Go 1.27, too
	_ = json.Unmarshal(data, nil)
	var a any
	_ = json.Unmarshal(data, a)
	_ = json.Unmarshal(data, &a)
	_ = json.Valid(data)
	a = broken{} // the page only stops if it makes JSON of it
	_, _ = json.Marshal(a)
	json.NewDecoder(nil).Buffered()
	json.NewEncoder(nil).SetIndent("", " ")
	_ = json.Unmarshal(data, &stored{}) // refused: chan int
}

func order(s *State, b *web.Browser, e web.Event) {
	s.Count = s.Count + next(s)                     // refused: next to the call on line
	s.Count += next(s)                              // refused: next to the call on line
	s.List = []int{s.Count, next(s)}                // refused: next to the call on line
	b.Do(web.Effect{Num: s.Count, On: next(s) > 0}) // refused: next to the call on line
	x, y := s.Point, s.Point.Move()                 // refused: next to the call on line
	_, _ = x, y
	s.Next.Count = replace(s) // refused: next to the call on line
	add := func() int { x.X++; return 1 }
	if x.X == add() { // refused: next to the call on line
		return
	}
	s.List[0], s.Count = s.Count, next(s) // refused: next to the call on line
	watch := []func(*State) int{next}
	s.List = append(s.List, s.Count, watch[0](s)) // refused: next to the call on line
	count := func() { s.Count++ }
	twice := func(n int) int { count(); return 2 * n }
	s.List = []int{s.Count, twice(1)}                            // refused: next to the call on line
	s.List = []int{s.Count, apply(1, twice)}                     // refused: next to the call on line
	s.List = []int{s.Count, apply("a", (*State).add(s, "text"))} // refused: next to the call on line
	for s.List[s.Count], s.List[next(s)] = range s.List {        // refused: next to the call on line
	}
	each := func(yield func(int, int) bool) { s.Count++; yield(1, 2) }
	s.List = []int{s.Count, total(each)} // refused: next to the call on line
	sum := 0
	for i := range func(yield func(int) bool) {
		s.List = append(s.List, sum, text(yield(1))) // refused: next to the call on line
	} {
		sum += i
	}
	var again func(int) int
	again = func(n int) int {
		for i := range func(yield func(int) bool) { yield(n - 1) } {
			sum += again(i) // refused: next to the call on line
			own := 0
			for j := range none {
				own += again(j)
			}
		}
		return 1
	}
	// These are fine.
	names := []func(string) string{strings.ToUpper}
	s.List = []int{s.Count, len(names[0]("a")), apply(1.5, func(x float64) int { return int(x) })}
	n := next(s)
	s.Count = s.Count + n
	s.Count = next(s) + s.Count
	z := s.Point.Sum() + next(s)
	local := Point{X: z}
	s.List = append(s.List, local.X, next(s), local.Sum(), len(s.List))
	if s.Count > 0 && next(s) > 0 {
		s.Map["x"] = next(s)
	}
	for s.List[s.Count], s.List[next(s)] = range each {
	}
}

func total(f func(func(int, int) bool)) (sum int) {
	for x, y := range f {
		sum += x + y
	}
	return sum
}

func none(yield func(int) bool) {}

func text(ok bool) int { return 1 }

func replace(s *State) int { s.Next = &State{}; return 1 }

func apply[T any](x T, f func(T) int) int { return f(x) }

func lookUp[K comparable, V any](m map[K]V, k K) V { return m[k] } // refused: map keys have to be strings, integers, booleans or pointers) (in refused.lookUp[[2]int, bool], which testdata/refused/page.go:<_ = lookUp(> needs)

func (s *State) add(string) func(string) int {
	return func(t string) int { s.Count += len(t); return s.Count }
}

var pipe chan int // refused: chan int

// Go runs this when the program starts, although nobody uses the variables.
var (
	_ = []*map[error]bool{{errs(): true}} // refused: map keys have to be
	_ = map[any]int{any([]int{1}): 1}     // refused: map keys have to be
	_ = map[any]int{[1]any{func() {}}: 1} // refused: map keys have to be
	// These can't go wrong.
	_ = map[any]int{1: 1, "a": 2, [1]int{1}: 3, nil: 4}
	_ = map[error]string{nil: "none", &trouble{}: "one"}
)

func errs() error { return nil }

type trouble struct{}

type piped struct{ C chan int }

func (t trouble) Error() string { return "trouble" }

type hole struct{ A, _ int }

type inner struct{ X int }

func (i *inner) Set(n int) int { i.X = n; return n }
func (i inner) Get() int       { return i.X }

func halves() (float64, float64)      { return 0.5, 0.5 }
func bytesAndState() ([]byte, *State) { return nil, nil }
func word() string                    { return "a" }
func wrapped() complex128             { return 0 } // refused: complex128

func values(s *State, b *web.Browser, e web.Event) {
	_ = os.Args // refused: the variable os.Args
	f := generic[int]
	_ = f
	_ = []int{1 << 17: 1} // refused: elements left out
	_ = []*[2]int{}
	_ = []*[2]uintptr{}                     // refused: uintptr
	_ = lookUp(map[[2]int]bool{}, [2]int{}) // refused: map keys have to be
	_ = math.Max(halves())
	_ = json.Unmarshal(bytesAndState())
	valid := json.Valid
	_ = valid
	_ = [2]int(s.List)
	_ = (*[2]int)(s.List)            // refused: a conversion from
	_ = hole{1, next(s)}             // refused: for a field called _
	for n, _ := 0, next(s); n < 0; { // refused: this start of a for statement
	}
	_ = wrapped()
	if pipe == nil { // refused: chan int
	}
	s.Count = <-pipe                  // refused: the operator <-
	pipe = nil                        // refused: nil as a chan int
	_ = json.Unmarshal(nil, &piped{}) // refused: chan int
	_, _ = json.Marshal(piped{})      // refused: chan int
	c := make(chan int)               // refused: chan int
	_ = c == nil                      // refused: chan int
	func(x complex64) {}(0)           // refused: complex64
}

// What a call can change next to it, in every way to read it.
func ways(s *State, b *web.Browser, e web.Event) {
	take := func(list ...int) {}
	var i inner
	take((s.Count), next(s))                  // refused: next to the call on line
	take(-s.Count, next(s))                   // refused: next to the call on line
	take(int(float64(s.Count)), next(s))      // refused: next to the call on line
	take(min(s.Count, 1), next(s))            // refused: next to the call on line
	take(len(s.List), more(s))                // refused: next to the call on line
	take(len(s.Map), more(s))                 // refused: next to the call on line
	take(s.List[s.Count:][0], next(s))        // refused: next to the call on line
	take(s.List[:s.Count][0], next(s))        // refused: next to the call on line
	take(i.X, i.Set(5))                       // refused: next to the call on line
	give(i.Get, i.Set(5))                     // refused: next to the call on line
	hold(&Point{X: s.Count}, next(s))         // refused: next to the call on line
	hold(&s.Next.Point, replace(s))           // refused: next to the call on line
	hold(&Point{Y: s.Count}, next(s))         // refused: next to the call on line
	copied(Point{s.Count, 1}, next(s))        // refused: next to the call on line
	copied((*s.Next).Point, replace(s))       // refused: next to the call on line
	copied([]Point{{X: s.Count}}[0], next(s)) // refused: next to the call on line
	take(s.List[s.Count], next(s))            // refused: next to the call on line
	take([2]int{s.Count}[0], next(s))         // refused: next to the call on line
	set := func(n int) int { i.X = n; return n }
	take(i.X, set(1)) // refused: next to the call on line
	w := &wrap{&s.Point}
	take(w.X, rewrap(w)) // refused: next to the call on line
	// A function that is handed on.
	first := 1
	take(first, call(func() int { first = 5; return 0 }))                                    // refused: next to the call on line
	take(first, len(strings.FieldsFunc("a", func(r rune) bool { first = 5; return false }))) // refused: next to the call on line
	take(first, words(func(r rune) bool { first = 5; return false }))                        // refused: next to the call on line
	// What functions change that have no Go code here.
	var raw [4]byte
	take(int(raw[0]), len(fmt.Append(raw[:0], 5)))        // refused: next to the call on line
	take(int(raw[0]), len(fmt.Appendf(raw[:0], "%d", 5))) // refused: next to the call on line
	take(int(raw[0]), len(fmt.Appendln(raw[:0], 5)))      // refused: next to the call on line
	take(int(raw[0]), random(raw[:]))                     // refused: next to the call on line
	take(int(raw[0]), len(fmt.Append(nil, 5)))            // nil has nothing that could change
	// The keys of a map, and the last index of a slice.
	take(map[int]int{s.Count: 1}[5], next(s))        // refused: next to the call on line
	take(len([]*map[int]int{{s.Count: 1}}), next(s)) // refused: next to the call on line
	take(s.List[:1:s.Count][0], next(s))             // refused: next to the call on line
	_ = s.List[s.Count:2:next(s)]                    // refused: next to the call on line
	_ = s.List[:s.Count:next(s)]                     // refused: next to the call on line
	_ = s.List[:1:more(s)]                           // refused: next to the call on line
	_ = []*map[int]int{{s.Count: next(s)}}           // refused: next to the call on line
	take(bumps, call(bump))                          // refused: next to the call on line
	take(bumps, handed(bump))                        // refused: next to the call on line
	take(at(s).X, s.Point.Move())                    // refused: next to the call on line
	take(all(s)[0], more(s))                         // refused: next to the call on line
	// All bytes, all that a pointer leads to, and what is in a map.
	letters := []byte("ab")
	take(len(string(letters)+"c"), poke(letters)) // refused: next to the call on line
	q := &s.Point
	give(q.Sum, q.Move())  // refused: next to the call on line
	take(q.Plus(q.Move())) // refused: next to the call on line
	table := map[string]Point{"a": {}}
	take(table["a"].X, remove(table)) // refused: next to the call on line
	take(table["a"].X, wipe(table))   // refused: next to the call on line
	// The pointer that is embedded in v is replaced.
	v := wrap{&s.Point}
	swap := func() int { v.Point = &Point{}; return 1 }
	take(v.X, swap())    // refused: next to the call on line
	take(v.Plus(swap())) // refused: next to the call on line
	// Two struct types with the same fields and no name are one.
	var box struct{ In struct{ X int } }
	take(box.In.X, reset(&box.In)) // refused: next to the call on line
	twins := (*twin)(q)            // refused: a conversion from *refused.Point to *refused.twin: one struct would have two types
	twins.X = 1
	take(twin(*q).X, q.Move()) // refused: next to the call on line
	// What pointers to other things lead to, and slices of arrays.
	count := &s.Count
	take(*count, next(s))      // refused: next to the call on line
	take(s.Count, set5(count)) // refused: next to the call on line
	half := 0.5
	_ = [][]any{{next(s), half}, {next(s), &half}} // no call gets this address
	take(s.List[0], set5(count))                   // refused: next to the call on line
	take(all(s)[0], set5(&s.List[0]))              // refused: next to the call on line
	var steps number
	take(int(steps), steps.set()) // refused: next to the call on line
	// Only an interface calls the methods of these embedded fields.
	var watch clock
	tick := ticker(&watch)
	take(int(watch.ticks), tick.tick())          // refused: next to the call on line
	take(watch.dial[0]+turner(&watch).turn(), 1) // refused: next to the call on line
	take(watch.X, any(&watch).(mover).Move())    // refused: next to the call on line
	s.List[watch.ticks] = tick.tick()            // refused: next to the call on line
	take(watch.still, tick.tick())
	var row [3]int
	rows, part := &row, row[:]
	take(row[0], set5(&row[1]))  // refused: next to the call on line
	take(rows[0], set5(&row[1])) // refused: next to the call on line
	take(row[0], poke2(part))    // refused: next to the call on line
	take(part[0], poke3(rows))   // refused: next to the call on line
	sheet := &[2][2]int{}
	cell := &sheet[1][1]
	take(*cell, wipe2(sheet)) // refused: next to the call on line
	name, names := "a", new([]string)
	pn := &name
	take(len(*pn), rename(pn))        // refused: next to the call on line
	take(len(*names), addName(names)) // refused: next to the call on line
	pq := &q
	take((*pq).X, repoint(pq)) // refused: next to the call on line
	// Which function a variable stands for is known if it never gets another one.
	quiet := func() int { return len(s.List) }
	loud := func() int { s.Count++; return 1 }
	take(s.Count, loud()) // refused: next to the call on line
	either := quiet
	take(s.Count, either()) // refused: next to the call on line
	var other1 func() int
	other1 = func() int { return 2 }
	other1 = loud
	take(s.Count, other1()) // refused: next to the call on line
	other2 := func() int { return 2 }
	hidden := &other2
	*hidden = loud
	take(s.Count, other2()) // refused: next to the call on line
	func(given func() int, n int) {
		if given == nil {
			given = func() int { return 1 }
		}
		take(s.Count, given()) // refused: next to the call on line
	}(loud, 1)
	var over func() int
	for _, over = range []func() int{loud} {
	}
	take(s.Count, over()) // refused: next to the call on line
	both := func() int { return quiet() + loud() }
	take(s.Count, both()) // refused: next to the call on line
	// These are fine.
	take(s.Count, quiet())
	var known func() int
	known = func() int { return quiet() }
	take(s.Count, known(), s.Count)
	take(s.Count, func() int { return 1 }())
	pf := &set
	take((*pf)(1), refunc(pf))
	take(loose, set5(count))
	take(len(row), set5(&row[1]), len(rows))
	take(*count, addName(names))
	take(s.Map["a"], set5(count))
	take(twin(*q).X, next(s))
	take(made(s).X, next(s), pairs(s)[1], next(s))
	take(i.Set(5), i.X)
	take(cap1(s), next(s), i.X)
	take(len("abc"), next(s))
	hold(&s.Point, next(s))
	give(i.Get, next(s))
	give(q.Sum, next(s))
	take(q.Plus(next(s)))
	mine := Point{X: 1}
	take(mine.Plus(q.Move()), mine.X, q.Move())
	take(len(table), next(s))
	s.List = append(s.List)
}

var bumps, loose int

func set5(p *int) int             { *p = 5; return 1 }
func poke2(l []int) int           { l[0]++; return 1 }
func poke3(l *[3]int) int         { l[0]++; return 1 }
func wipe2(p *[2][2]int) int      { *p = [2][2]int{}; return 1 }
func rename(p *string) int        { *p += "b"; return 1 }
func addName(p *[]string) int     { *p = append(*p, "x"); return 1 }
func repoint(p **Point) int       { *p = &Point{}; return 1 }
func refunc(p *func(int) int) int { *p = nil; return 1 }

func at(s *State) *Point            { return &s.Point }
func all(s *State) []int            { return s.List }
func made(s *State) Point           { return s.Point }
func pairs(s *State) [2]int         { return [2]int{s.Count, s.Point.X} }
func bump() int                     { bumps++; return bumps }
func call(f func() int) int         { return f() }
func handed(f func() int) int       { return call(func() int { return call(f) }) }
func rewrap(w *wrap) int            { w.Point = &Point{}; return 1 }
func cap1(s *State) int             { return len(s.List) }
func more(s *State) int             { s.List = append(s.List, 1); s.Map["a"]++; return 1 }
func poke(b []byte) int             { b[0]++; return 1 }
func random(b []byte) int           { n, _ := rand.Read(b); return n }
func words(f func(rune) bool) int   { return len(strings.FieldsFunc("a b", f)) }
func remove(m map[string]Point) int { delete(m, "a"); return 1 }
func wipe(m map[string]Point) int   { clear(m); return 1 }
func give(f func() int, n int)      {}
func hold(p *Point, n int)          {}
func copied(p Point, n int)         {}
func reset(p *struct{ X int }) int  { p.X = 7; return 1 }

type twin Point

type (
	clock struct {
		ticks
		dial
		Point
		still int
	}
	ticks  int
	dial   [2]int
	ticker interface{ tick() int }
	turner interface{ turn() int }
	mover  interface{ Move() int }
)

func (t *ticks) tick() int { *t++; return 1 }
func (d *dial) turn() int  { d[0]++; return 1 }

type endless *endless

type nested []nested

func (n nested) MarshalJSON() ([]byte, error) { return nil, nil }

func pair() ([]int, int) { return []int{1}, 2 }
func both() (a, b []int) { return []int{1}, []int{2} }

// The translator failed on these once.
func crashes(s *State, b *web.Browser, e web.Event) {
	s.List = append(pair()) // refused: several results as the arguments of append
	_ = copy(both())        // refused: several results as the arguments of copy
	time.Local = time.UTC   // refused: the variable time.Local
	var p endless
	_ = p == nil
	p = &p
	_, _ = json.Marshal(nested{})
}

var kept func()

// Another call of the function gets to the variables of this one.
func caught(n int) int {
	total := n
	if n > 2 {
		kept = func() { total += 10 }
	}
	if n == 0 {
		kept()
		return 0
	}
	total += caught(n - 1) // refused: next to the call on line
	return total
}

var held *Point

func through(n int) int {
	p := Point{X: n}
	if n == 3 {
		held = &p
	}
	if n == 0 {
		held.X = 50
		return 0
	}
	p.Y = p.X + through(n-1) // refused: next to the call on line
	return p.Y
}

func recursion(s *State, b *web.Browser, e web.Event) { s.Count = caught(4) + through(4) }

// Go computes these when the program starts, although nothing uses them. Page code
// leaves out what nobody can miss, and refuses the others.
var (
	base    = errors.New("base")
	numbers = regexp.MustCompile("[0-9]+")
	opened  = regexp.MustCompile("(")   // refused: regexp.MustCompile. Nothing here uses opened, but Go computes it at the start
	chosen  = regexp.MustCompile(title) // refused: regexp.MustCompile
	title   = strings.TrimSpace(" [a-z] ")
	swaps   = strings.NewReplacer("a", "b")
	odd     = strings.NewReplacer("a") // fine, although the page stops there, as a Go program does
	bad     = fmt.Errorf("line %d", len(title))
	around  = fmt.Errorf("around: %w", base)
	noon    = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	nowhere = time.Date(2026, 1, 1, 12, 0, 0, 0, zone) // fine, although the page stops there, too
	zone    *time.Location
	room    = make(chan int, 1<<10)
	ratio   = 10 / len(title)
	waited  = <-room                          // refused: the operator <-
	quoted  = map[any]string{any(title): "a"} // refused: map[any]string
	short   = [2]int([]int{1})
	view    = (*[2]int)([]int{1, 2}) // refused: a conversion from []int to *[2]int
	_       = 1 << len(title)
	letter  = title[0]
	sorted  = sort.SearchInts([]int{1}, 1)
	started = sync.OnceFunc(func() { fmt.Println(noon) })
)

// Go doesn't see that fmt calls String for hello, and String needs levels. All that levels has
// at that time is its length, and twins has its first word. In empty, nothing is there.
type level int

func (l level) String() string { return levels[l] + twins[l] + empty[l] }

var (
	hello  = fmt.Sprint(level(1))
	levels = []string{"low", strings.ToUpper("high")}                      // refused: page code can't use levels before it has its first value
	twins  = [2]string{"a", strings.ToUpper("b")}                          // refused: for hello: Go already has a part of it then. Declare twins before hello
	empty  = [2]string{strings.ToUpper("a"), title[1:]}                    // fine
	alone  = [2]string{strings.ToUpper("a"), fmt.Sprint(lonely(0), title)} // refused: page code can't use alone while it computes its first value
)

type lonely int

func (l lonely) String() string { return alone[l] }
