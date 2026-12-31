// Package refused holds Go that page code can't use. Every line that has to be
// refused says so, with a part of the message. The test fails if a line is
// accepted, or if a line without such a comment is refused.
package refused

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"go/token"
	"iter"
	"log/slog"
	"math"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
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
	{Name: "requests", Do: requests},
	{Name: "drawings", Do: drawings},
	{Name: "trusted", Do: trusted},
	{Name: "addresses", On: "popstate", Do: addresses},
	{Name: "constants", Do: constants},
	{Name: "jsons", Do: jsons},
	{Name: "functions", Do: functions},
	{Name: "values", Do: values},
	{Name: "crashes", Do: crashes},
}}

type State struct {
	Count int
	List  []int
	Point Point
	Map   map[string]int
	Next  *State
}

type Point struct{ X, Y int }

type shape interface{ Area() int }

func (p Point) Area() int { return p.X * p.Y }

type number int

func (n *number) set() int { *n = 5; return 1 }

func Open(s *State, b *web.Browser, start web.Start) {
	s.Count = other.Total
}

func next(s *State) int { s.Count++; return s.Count }

func concurrency(s *State, b *web.Browser, e web.Event) {
	go next(s)
	defer next(s)
	c := make(chan int)
	c <- 1
	<-c
	var m sync.Cond
	m.Signal()
	defer func() { recover() }()
	defer runtime.GC()
	defer debug.PrintStack() // refused: debug.PrintStack
	var wg sync.WaitGroup
	defer wg.Done()
	n, ok := <-c
	_, _ = n, ok
	pointers := make(chan unsafe.Pointer) // refused: unsafe.Pointer
	pointers <- nil                       // refused: nil as a unsafe.Pointer
	_ = <-pointers
	select {
	case c <- 1:
	case <-pointers:
	case n = <-c:
		print(s.List) // refused: print for []int: fmt.Println shows everything
	}
	go print(s.List)                  // refused: print for []int: fmt.Println shows everything
	go func(x unsafe.Pointer) {}(nil) // refused: unsafe.Pointer
	select {}
}

func types(s *State, b *web.Browser, e web.Event) {
	var z unsafe.Pointer // refused: unsafe.Pointer
	_ = z
	var huge [1 << 28]bool // refused: an array with 268435456 elements
	_ = huge
	var a any = z                              // refused: unsafe.Pointer
	_ = a.(unsafe.Pointer)                     // refused: unsafe.Pointer
	_, _ = a.(*unsafe.Pointer)                 // refused: unsafe.Pointer
	a = token.ADD                              // refused: (go/token.Token).String, and an interface with this value
	a = other.List[*error]{}                   // fine, as opposed to the next one
	a = other.List[**map[unsafe.Pointer]int]{} // refused: unsafe.Pointer
	seen := map[any]int{}
	seen[1]++
	seen[z] = 1 // refused: unsafe.Pointer
	marks := map[shape]int{}
	marks[s.Point] = 1
	sizes := map[*unsafe.Pointer]int{} // refused: unsafe.Pointer
	pipes := map[[1]chan int]int{}
	_, _ = sizes, pipes
	n := 5
	p := &n
	*p = 6
	var arr [3]int
	s.List = arr[:]
	pa := &arr
	pa[0] = 1
	pp := &pa
	(*pp)[1] = len(pa) + len(*pp) + cap(pa)
	pc := &z  // refused: unsafe.Pointer
	*pc = nil // refused: unsafe.Pointer
	s.List = pa[:1:2]
	pa = (*[3]int)(s.List) // refused: a conversion from []int to *[3]int: a browser has no array that is a part of a slice
	s.List = s.List[:1:2]
	s.Count = cap(s.List) + cap(s.List[:1])
	places := map[unsafe.Pointer]int{} // refused: unsafe.Pointer
	places[nil] = 1                    // refused: unsafe.Pointer
	clear(places)
	keys := map[Point]int{}
	keys[s.Point] = 1
	var l other.List[uint8] // fine for these types, but not for the next ones
	_ = l.First()
	var l2 other.List[unsafe.Pointer] // refused: unsafe.Pointer
	_ = l2.Items
	first := (*other.List[unsafe.Pointer]).Last
	_ = first
	var u unsafe.Pointer // refused: unsafe.Pointer
	_ = u
	plus := token.ADD
	s.Count = int(plus)
	_ = plus.IsOperator() // refused: (go/token.Token).IsOperator
	var v number
	v.set()
}

func generic[T any](x T) T { return x } // refused: unsafe.Pointer (in refused.generic[*unsafe.Pointer], which testdata/refused/page.go:<f := generic[*unsafe.Pointer]> needs)

func address[T any](x T) *T { // refused: unsafe.Pointer (in refused.address[unsafe.Pointer], which
	return &x // refused: unsafe.Pointer (in refused.address[unsafe.Pointer], which
}

func behind[T any](x T) T {
	print([]T{x}) // refused: print for []string: fmt.Println shows everything (in refused.behind[string], which
	return x
}

func unused[T any](x T) chan T { return make(chan T) } // nobody uses it

type couple[A, B any] struct {
	a A
	b B
}

func (p couple[A, B]) both() bool { return any(p.a) == any(p.b) }

func (p couple[A, B]) sum() (n unsafe.Pointer) { return n } // refused: unsafe.Pointer (in refused.couple[int, string].sum, which

func functions(s *State, b *web.Browser, e web.Event) {
	s.Count = generic(1)
	_ = address(1)
	_ = address(s.Point).X
	_ = address(unsafe.Pointer(nil)) // refused: unsafe.Pointer
	_ = behind("text")
	_ = couple[int, string]{}.both()
	_ = couple[int, string].sum
	_ = unsafe.String(nil, 0) // refused: unsafe.String here
	f := generic[*unsafe.Pointer]
	_ = f
	print("x", s.List) // refused: print for []int: fmt.Println shows everything
	println(1, s.List) // refused: println for []int: fmt.Println shows everything
	println(float32(1), 1i)
	h := fmt.Sscan // refused: fmt.Sscan: packages strconv and strings
	_ = h
	_ = unsafe.Pointer(nil) // refused: unsafe
	_ = recover()
	_ = runtime.NumGoroutine()
	runtime.ReadMemStats(nil) // refused: runtime.ReadMemStats
	_ = debug.Stack()         // refused: debug.Stack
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
	walk := func(yield func(unsafe.Pointer) bool) {}
	for x := range walk { // refused: unsafe.Pointer
		_ = x
	}
	for x := range slices.Values(s.List) {
		defer println(x)
		defer println(s.List) // refused: println for []int: fmt.Println shows everything
	}
	next, stop := iter.Pull(none)
	_ = next
	_ = stop
	for range &[3]int{} {
	}
	for range &[3]unsafe.Pointer{} { // nobody looks at these
	}
	for _, x := range &[3]unsafe.Pointer{} { // refused: unsafe.Pointer
		_ = x
	}
	for range pipe {
	}
	counts := map[int]int{}
	for i, s.List[many()] = range counts { // refused: a call in the place for what a loop over a map gives: call it inside of the loop
	}
	for i, s.List[len(counts)] = range counts {
	}
	for _, counts[len(counts)] = range counts {
	}
	var w wrap
	w.Point, w.X = &s.Point, 1
	switch s.List { // refused: a switch on []int
	case nil:
	}
	// What never runs may use anything.
	const tracing = false
	if tracing {
		fmt.Println(debug.Stack())
	}
	switch runtime.GOOS {
	case "windows", "darwin":
		debug.PrintStack()
	default:
		debug.PrintStack() // refused: debug.PrintStack
	}
	if w.X > 1 {
		return
		debug.PrintStack()
	}
	if w.X > 2 && tracing || s.Count > 3 {
		debug.PrintStack() // refused: debug.PrintStack
	}
}

func library(s *State, b *web.Browser, e web.Event) {
	fmt.Scanln(&s.Count) // refused: fmt.Scanln: a page has no standard input
	fmt.Fprintln(os.Stderr, "x")
	fmt.Fprintln(os.Stdin, "x") // refused: the variable os.Stdin: a page has no standard input
	_, _ = os.ReadFile("x")     // refused: os.ReadFile: a page has no files
	_ = os.Stdout.Chmod(1)      // refused: (*os.File).Chmod: a page has no files
	_, _ = os.Hostname()        // refused: os.Hostname: a page has no way to ask
	_, _ = net.Dial("tcp", "x") // refused: net.Dial: a page has no connections of its own
	_, _ = filepath.Glob("*")   // refused: page code can't use os.Lstat: a page has no files
	_ = slog.Record{}.Source()  // refused: (log/slog.Record).Source: the browser's console names
	time.Sleep(time.Second)
	_ = time.NewTimer(time.Second).Stop()
	_, _ = time.LoadLocation(e.Value) // refused: time.LoadLocation with a name that isn't constant
	load := time.LoadLocation         // refused: time.LoadLocation with a name that isn't constant
	_, _ = load("UTC")
	_, _ = rand.Int(rand.Reader, nil)
	_ = sync.NewCond(nil)
	var sb strings.Builder
	sb.WriteString("x")
	_ = sb.Cap()                                       // refused: (*strings.Builder).Cap
	_ = regexp.MustCompilePOSIX(`\pL`)                 // refused: invalid escape sequence: `\p`
	_, _ = regexp.Compile(`(?i`)                       // fine, this returns an error
	_, _ = regexp.MatchReader("a", nil)                // refused: regexp.MatchReader
	_ = numbers.FindReaderIndex(strings.NewReader("")) // refused: (*regexp.Regexp).FindReaderIndex
	_, _ = numbers.LiteralPrefix()                     // refused: (*regexp.Regexp).LiteralPrefix
	_ = runtime.NumCPU()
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
	_ = json.Unmarshal(data, &stored{})
}

func lookUp[K comparable, V any](m map[K]V, k K) V { return m[k] } // refused: unsafe.Pointer (in refused.lookUp[unsafe.Pointer, bool], which testdata/refused/page.go:<_ = lookUp(map[unsafe.Pointer]> needs)

var pipe chan int

// Go runs this when the program starts, although nobody uses the variables.
var (
	_ = []*map[error]bool{{errs(): true}}
	_ = map[any]int{any([]int{1}): 1} // fine, although the page stops there, as a Go program does
	_ = map[any]int{[1]any{func() {}}: 1}
	_ = map[any]chan int{any(1): nil}
	_ = map[any]chan unsafe.Pointer{any(1): nil} // refused: unsafe.Pointer
	// These can't go wrong.
	_ = map[any]int{1: 1, "a": 2, [1]int{1}: 3, nil: 4}
	_ = map[error]string{nil: "none", &trouble{}: "one"}
)

func errs() error { return nil }

type trouble struct{}

type piped struct{ C chan int }

func (t trouble) Error() string { return "trouble" }

type hole struct{ A, _ int }

type twin Point

func halves() (float64, float64)      { return 0.5, 0.5 }
func bytesAndState() ([]byte, *State) { return nil, nil }
func word() string                    { return "a" }
func none(yield func(int) bool)       {}
func wrapped() unsafe.Pointer         { return nil } // refused: unsafe.Pointer

func values(s *State, b *web.Browser, e web.Event) {
	_ = runtime.MemProfileRate // refused: the variable runtime.MemProfileRate
	f := generic[int]
	_ = f
	_ = []int{1 << 17: 1} // refused: elements left out
	_ = []*[2]int{}
	_ = []*[2]unsafe.Pointer{}                 // refused: unsafe.Pointer
	_ = lookUp(map[unsafe.Pointer]bool{}, nil) // refused: unsafe.Pointer
	_ = lookUp(map[[2]int]bool{}, [2]int{})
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
	if pipe == nil {
	}
	s.Count = <-pipe
	pipe = nil
	_ = json.Unmarshal(nil, &piped{})
	_, _ = json.Marshal(piped{})
	c := make(chan int)
	_ = c == nil
	var pointers chan<- unsafe.Pointer // refused: unsafe.Pointer
	pointers = nil
	_ = pointers
	func(x unsafe.Pointer) {}(nil) // refused: unsafe.Pointer
	twins := (*twin)(&s.Point)
	twins.X = 1
	take := func(list ...int) {}
	take(twin(s.Point).X, next(s), len(s.List), next(s)) // a value has a copy of its own
	s.List = append(s.List)
}

type endless *endless

type nested []nested

func (n nested) MarshalJSON() ([]byte, error) { return nil, nil }

// The translator failed on these once.
func crashes(s *State, b *web.Browser, e web.Event) {
	runtime.MemProfileRate = 1 // refused: the variable runtime.MemProfileRate
	var p endless
	_ = p == nil
	p = &p
	_, _ = json.Marshal(nested{})
}

// Go computes these when the program starts, although nothing uses them. Page code
// leaves out what nobody can miss, and refuses the others.
var (
	base    = errors.New("base")
	numbers = regexp.MustCompile("[0-9]+")
	opened  = regexp.MustCompile("(")   // refused: missing closing ): `(`. Nothing here uses opened, but Go computes it at the start
	chosen  = regexp.MustCompile(title) // fine, although the page gets all that reads patterns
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
	waited  = <-room // fine, although the page stops there, as a Go program does
	quoted  = map[any]string{any(title): "a"}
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
