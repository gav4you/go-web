package page

import (
	"errors"
	"strconv"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

func closures(s *conform.State, b *web.Browser, e web.Event) {
	next := counter(10)
	other := counter(100)
	s.Int(next(), next(), other(), next())
	var list []func() int
	for i := 0; i < 3; i++ {
		list = append(list, func() int { i += 10; return i })
	}
	for i := range 2 {
		list = append(list, func() int { return i })
	}
	for _, v := range []int{7, 8} {
		list = append(list, func() int { v++; return v })
	}
	for _, f := range list {
		s.Int(f(), f())
	}
	n := 1
	double := func() { n *= 2 }
	double()
	double()
	s.Int(n)
	var fib func(int) int
	s.Bool(fib == nil)
	fib = func(n int) int {
		if n < 2 {
			return n
		}
		return fib(n-1) + fib(n-2)
	}
	s.Int(fib(15))
	ops := map[string]func(int, int) int{"add": add, "less": func(a, b int) int { return a - b }}
	s.Int(ops["add"](2, 3), ops["less"](2, 3))
	const (
		one = iota + 1 // the next two have no value of their own
		two
		_, three = iota, iota + 1
	)
	var sum func() int
	sum = func() int { return one + two*10 + three*100 }
	s.Int(sum())
	p := conform.Point{X: 1, Y: 2}
	move := p.Moved // keeps the p of now
	shift := p.Shift
	p.X = 50
	s.Text(move(1, 1).String())
	shift(1, 1)
	s.Text(p.String())
	s.Int(apply(add, 4, 5), func(a int) int { return a * a }(6))
	label := conform.Point.String
	s.Text(label(p))
	// A value that a closure changes after it was read.
	p2 := conform.Point{X: 1}
	grab := func() conform.Point { return p2 }
	before := grab()
	p2.X = 2
	s.Int(before.X, grab().X)
}

func counter(from int) func() int {
	return func() int {
		from++
		return from
	}
}

func add(a, b int) int { return a + b }

func apply(f func(int, int) int, a, b int) int { return f(a, b) }

func loops(s *conform.State, b *web.Browser, e web.Event) {
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue
		}
		if i > 7 {
			break
		}
		i++
		s.Int(i)
	}
	for i := 5; i >= 0; i -= 2 {
		s.Int(i)
	}
	n := 0
	for n < 3 {
		n++
	}
	for {
		n++
		if n > 6 {
			break
		}
	}
	s.Int(n)
grid:
	for y := range 4 {
		for x := range 4 {
			switch {
			case x == 2:
				continue grid
			case y == 2:
				break grid
			case x > y:
				break
			default:
				s.Int(y*10 + x)
			}
		}
	}
	for i := range 5 {
		i *= 2 // changes this round only
		s.Int(i)
	}
	for i := range uint8(3) {
		s.Int(int(i))
	}
	sum := 0
	for i, j := 0, 10; i < j; i, j = i+1, j-2 {
		sum += i*100 + j
	}
	s.Int(sum)
	m := 3
	for i := range m {
		m = 100
		s.Int(i)
	}
	var i int
	for i = 0; i < 4; i++ {
	}
	s.Int(i)
	x := 1
	{
		x := 2
		x++
		s.Int(x)
	}
	if x := x + 5; x > 5 {
		s.Int(x)
	} else if y := x * 2; y > 0 {
		s.Int(y)
	}
	s.Int(x)
	for i := 3; i > 0; i-- {
		s.Int(i)
	}
	for i := uint(3); i > 0; i-- {
		s.Int(int(i))
	}
}

func choices(s *conform.State, b *web.Browser, e web.Event) {
	for n := range 9 {
		switch n {
		case 0, 1:
			s.Text("low")
		case 2:
			s.Text("two")
			fallthrough
		case 3:
			s.Text("three")
		case 5:
			if n == 5 {
				break
			}
			s.Text("never")
		default:
			s.Text("other")
		case 7:
		}
		switch {
		case n < 3:
			s.Text("<3")
		case n < 6:
			s.Text("<6")
		default:
			s.Text(">=6")
		}
		switch t := strconv.Itoa(n); t {
		case "4":
			s.Text("four")
		case "4" + "0", "8":
			s.Text("eight")
		}
		switch {
		}
		switch x := n * 2; {
		case x > 10:
			s.Int(x)
		}
	}
	switch y := 3.5; y {
	case 3.5:
		s.Text("float")
	}
	switch true {
	case false:
	case len(s.Texts) > 0:
		s.Text("true")
	}
	switch (conform.Point{X: 1, Y: 2}).X {
	case 1:
		s.Text("point")
	}

	// Two pointers are the same if they lead to the same place, whatever is there.
	a, b1, c := &conform.Point{X: 1}, &conform.Point{X: 1}, &conform.Point{X: 2}
	for _, p := range []*conform.Point{a, b1, c, nil, {X: 1}} {
		switch p {
		case a:
			s.Text("a")
		case nil:
			s.Text("nil")
			fallthrough
		case c, a:
			s.Text("c")
		default:
			s.Text("another")
		}
	}
	for n := range 4 {
		switch _, err := half(n); err {
		case nil:
			s.Text("half")
		case errOdd:
			s.Text(err.Error())
		}
	}
	switch _, err := strconv.Atoi("x"); err {
	case nil, errOdd, errors.New("odd"):
		s.Text("known")
	default:
		s.Text("unknown")
	}
}

func several(s *conform.State, b *web.Browser, e web.Event) {
	a, c := 1, 2
	a, c = c, a
	s.Int(a, c)
	a, c = c+a, a*10
	s.Int(a, c)
	q, r := divide(17, 5)
	s.Int(q, r)
	q, x := divide(9, 2)
	s.Int(q, x)
	_, r = divide(7, 4)
	s.Int(r)
	s.Int(taken(pair(20, 6)))
	list := []int{1, 2, 3}
	i := 1
	list[0], list[i] = 10, 20
	list[2], i = divide(50, 7)
	s.Int(list...)
	s.Int(i)
	p := conform.Point{}
	p.X, p.Y = divide(33, 10)
	s.Text(p.String())
	n, err := named(4)
	s.Int(n)
	s.Bool(err == nil)
	n, err = named(-1)
	s.Int(n)
	s.Bool(err == nil)
	d1, d2 := conform.Point{X: 1, Y: 2}, conform.Point{X: 3, Y: 4}
	d1, d2 = d2, d1
	d1.X = 9
	s.Text(d1.String(), d2.String())
	var u, w = 5, "w"
	s.Int(u)
	s.Text(w)
	var f1, f2 float64 = 1, 2
	s.Float(f1 / f2)
	s.Text(join("-"), join("-", "a"), join("+", "a", "b", "c"), join("/", []string{"x", "y"}...))
}

func divide(a, b int) (int, int) { return a / b, a % b }

func taken(a, b int, c string) int { return a*b + len(c) }

func pair(a, b int) (int, int, string) { return a + b, a - b, "x" }

func named(n int) (result int, err error) {
	if n < 0 {
		err = errOdd
		return
	}
	defer1 := n * 2
	result = defer1
	return result + 1, nil
}

func join(by string, parts ...string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += by
		}
		out += p
	}
	return out + strconv.Itoa(len(parts))
}
