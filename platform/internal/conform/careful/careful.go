// Package careful has page code that uses defer, panic and recover, in the style of
// ordinary programs: a parser that leaves with a panic, things that are closed at the end,
// and a page that goes on after a mistake.
package careful

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

// A SyntaxError is what the parser panics with.
type SyntaxError struct {
	At   int
	Want string
}

func (e *SyntaxError) Error() string { return fmt.Sprintf("at %d: %s wanted", e.At, e.Want) }

type parser struct {
	text  string
	at    int
	names map[string]float64
}

// Eval computes a formula such as 2*(x + 1). What is wrong with it comes back as an error,
// and every other panic goes on.
func Eval(text string, names map[string]float64) (value float64, err error) {
	defer func() {
		switch x := recover().(type) {
		case nil:
		case *SyntaxError:
			value, err = math.NaN(), x
		default:
			panic(x)
		}
	}()
	p := &parser{text: text, names: names}
	value = p.sum()
	if p.next() != 0 {
		p.fail("an operator")
	}
	return value, nil
}

func (p *parser) fail(want string) { panic(&SyntaxError{p.at, want}) }

func (p *parser) next() byte {
	for p.at < len(p.text) && p.text[p.at] == ' ' {
		p.at++
	}
	if p.at == len(p.text) {
		return 0
	}
	return p.text[p.at]
}

func (p *parser) sum() float64 {
	x := p.product()
	for {
		switch p.next() {
		case '+':
			p.at++
			x += p.product()
		case '-':
			p.at++
			x -= p.product()
		default:
			return x
		}
	}
}

func (p *parser) product() float64 {
	x := p.operand()
	for {
		switch p.next() {
		case '*':
			p.at++
			x *= p.operand()
		case '/':
			p.at++
			if y := p.operand(); y != 0 {
				x /= y
				continue
			}
			panic(errors.New("division by zero"))
		default:
			return x
		}
	}
}

func (p *parser) operand() float64 {
	switch c := p.next(); {
	case c == '(':
		p.at++
		x := p.sum()
		if p.next() != ')' {
			p.fail("a )")
		}
		p.at++
		return x
	case c == '-':
		p.at++
		return -p.operand()
	case c >= '0' && c <= '9':
		start := p.at
		for p.at < len(p.text) && strings.IndexByte("0123456789.", p.text[p.at]) >= 0 {
			p.at++
		}
		x, err := strconv.ParseFloat(p.text[start:p.at], 64)
		if err != nil {
			p.at = start
			p.fail("a number")
		}
		return x
	case c >= 'a' && c <= 'z':
		x, ok := p.names[string(c)]
		if !ok {
			p.fail("one of " + strings.Join(slices.Sorted(func(yield func(string) bool) {
				for name := range p.names {
					if !yield(name) {
						return
					}
				}
			}), ", "))
		}
		p.at++
		return x
	}
	p.fail("a number")
	return 0
}

// Parsing computes formulas, right ones and wrong ones.
func Parsing(s *conform.State, b *web.Browser, e web.Event) {
	names := map[string]float64{"x": 3, "y": 0.5}
	for _, text := range []string{"1 + 2*3", "2*(x+1)/y", "-(-x)", "", "1 +", "(1+2", "1 2", "1.2.3", "2*z", "((((x))))", "é"} {
		value, err := Eval(text, names)
		s.Floats = append(s.Floats, value)
		s.Text(fmt.Sprintf("%q: %v %v", text, value, err))
		var wrong *SyntaxError
		s.Bool(errors.As(err, &wrong))
	}
	// This one isn't for Eval, so somebody else has to take it.
	s.Text(fmt.Sprint(safely("formula", func() { Eval("1/(x-3)", names) })))
}

// safely calls f. A panic comes back as an error.
func safely(name string, f func()) (err error) {
	defer func() {
		if x := recover(); x != nil {
			if e, ok := x.(error); ok {
				err = fmt.Errorf("%s: %w", name, e)
			} else {
				err = fmt.Errorf("%s: %v", name, x)
			}
		}
	}()
	f()
	return
}

// A log keeps what happens in which order.
type log struct {
	mu    sync.Mutex
	lines []string
}

func (l *log) add(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	line := fmt.Sprintf(format, args...)
	l.lines = append(l.lines, line)
}

func (l *log) trace(name string) string { l.add("enter %s", name); return name }
func (l *log) un(name string)           { l.add("leave %s", name) }

// file is something that has to be closed.
type file struct {
	name string
	log  *log
	bad  bool
}

func (f *file) Close() error {
	f.log.add("close %s", f.name)
	if f.bad {
		return &closeError{f.name}
	}
	return nil
}

type closeError struct{ name string }

func (e *closeError) Error() string { return "can't close " + e.name }

// copyAll opens three files, one after the other, and closes them the other way round.
func copyAll(l *log, stop, bad string) (n int, err error) {
	defer l.un(l.trace("copy"))
	for _, name := range []string{"one", "two", "three"} {
		var f io.Closer = &file{name, l, name == bad}
		defer func() { err = errors.Join(err, f.Close()) }()
		if name == stop {
			return n, errors.New("nothing in " + name)
		}
		n++
	}
	return n * 10, nil
}

type account struct {
	mu      sync.RWMutex
	balance map[string]int
}

func (a *account) of(name string) int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.balance[name]
}

// move moves money, or nothing at all if something is wrong.
func (a *account) move(from, to string, amount int) (err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	before := [2]int{a.balance[from], a.balance[to]}
	defer func() {
		if err != nil {
			a.balance[from], a.balance[to] = before[0], before[1]
		}
	}()
	a.balance[from] -= amount
	a.balance[to] += amount
	if a.balance[from] < 0 {
		return fmt.Errorf("%s has only %d", from, before[0])
	}
	return nil
}

// Cleaning does something at the end of functions.
func Cleaning(s *conform.State, b *web.Browser, e web.Event) {
	l := &log{}
	for _, how := range [][2]string{{"", ""}, {"two", ""}, {"", "two"}, {"three", "three"}, {"one", "two"}} {
		n, err := copyAll(l, how[0], how[1])
		l.add("%d %v", n, err)
		var closing *closeError
		s.Bool(errors.As(err, &closing))
	}
	a := &account{balance: map[string]int{"Ada": 10, "Bo": 0}}
	for _, amount := range []int{4, 7, 6} {
		err := a.move("Ada", "Bo", amount)
		l.add("%d %d %v", a.of("Ada"), a.of("Bo"), err)
	}

	// The last one comes first, each with what its arguments were.
	func() {
		x := 0
		defer l.add("then %d", x)
		for i := range 3 {
			x += i
			defer l.add("%d: %d", i, x)
			defer func() { l.add("%d of %d", i, x) }()
		}
		l.add("counted")
	}()
	s.Text(l.lines...)

	// It can still change a result that has a name, but no other.
	s.Int(func() (n int) { defer func() { n *= 2 }(); n = 5; return n + 1 }())
	s.Int(func() int { n := 5; defer func() { n *= 2 }(); return n + 1 }())
	p := func() (p conform.Point) { defer p.Shift(1, 1); defer (&p).Shift(2, 2); return conform.Point{X: 5} }()
	q := func() conform.Point { p := conform.Point{X: 5}; defer p.Shift(1, 1); return p }()
	s.Text(p.String(), q.String())
}

func countdown(l *log, n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer l.add("done")
		for ; n > 0 && yield(n); n-- {
		}
	}
}

// deep panics at the bottom, and each level says that it is left.
func deep(l *log, n int) {
	defer func() { l.add("level %d", n) }()
	if n > 2 {
		panic(fmt.Sprint("too deep: ", n))
	}
	deep(l, n+1)
}

// begun has what the functions init got from recover.
var begun []any

func init() {
	defer func() { begun = append(begun, recover()) }()
	panic("too early")
}

func init() {
	// Nobody defers this function, so there is nothing to recover from.
	defer func(x any) { begun = append(begun, x) }(recover())
}

// Failing goes on after every kind of mistake.
func Failing(s *conform.State, b *web.Browser, e web.Event) {
	var none *conform.Node
	var list []int
	var table map[string]int
	var shape conform.Shape
	var any any = "text"
	l, zero := &log{}, len(list)
	for i, f := range []func(){
		func() { list[zero] = 1 },
		func() { _ = list[zero : zero-1] },
		func() { none.Value++ },
		func() { table["a"] = 1 },
		func() { s.Int(1 / zero) },
		func() { s.Int(any.(int)) },
		func() { shape.Area() },
		func() { list = make([]int, zero-1) },
		func() { deep(l, 0) },
		func() { panic(nil) },
		func() { panic(io.ErrUnexpectedEOF) },
		func() { s.Text(strings.Repeat("a", zero-1)) },
	} {
		err := safely(strconv.Itoa(i), f)
		var mistake runtime.Error
		s.Text(err.Error())
		s.Bool(errors.As(err, &mistake), errors.Is(err, io.ErrUnexpectedEOF))
	}

	// A panic in the body of a loop goes through the function that it is over.
	s.Text(fmt.Sprint(safely("loop", func() {
		for n := range countdown(l, 3) {
			defer l.add("after %d", n)
			if n == 2 {
				panic(n)
			}
		}
	})))
	for n := range countdown(l, 3) {
		if n == 2 {
			break
		}
	}
	// Another one takes the place of the first, until somebody recovers.
	s.Text(fmt.Sprint(safely("second", func() {
		defer func() { panic(fmt.Sprint("after ", recover())) }()
		defer func() { panic("in between") }()
		panic("first")
	})))
	once := sync.OnceValue(func() int { l.add("once"); return 1 / zero })
	for range 2 {
		s.Text(fmt.Sprint(safely("once", func() { once() })))
	}
	s.Text(l.lines...)
	s.Text(fmt.Sprint(begun...))
}
