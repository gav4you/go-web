// Package formats prints with package fmt, in the ways that programs do.
package formats

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

type (
	day    int
	money  int64
	degree float64
	place  [4]byte
	secret string
	person struct {
		Name string
		Age  int
		Tags []string
		Boss *person
	}
	account struct {
		ID      int
		Key     secret
		hidden  secret
		Balance money
		Opened  day
		last    day
	}
	team struct {
		person
		Days  []day
		Paid  map[day]money
		Any   any
		error error
	}
	counter struct{ n, asked int }
	loud    struct{ day }
	tree    struct {
		Value       int
		left, right *tree
	}
)

const (
	sunday day = iota
	monday
	tuesday
)

var days = [...]string{"Sunday", "Monday", "Tuesday"}

func (d day) String() string {
	if d < sunday || int(d) >= len(days) {
		return fmt.Sprintf("day(%d)", int(d))
	}
	return days[d]
}

func (m money) String() string {
	if m < 0 {
		return "-" + (-m).String()
	}
	return fmt.Sprintf("%d.%02d €", int64(m)/100, int64(m)%100)
}

func (c degree) String() string  { return fmt.Sprintf("%.1f°C", float64(c)) }
func (p place) String() string   { return fmt.Sprintf("%v.%v.%v.%v", p[0], p[1], p[2], p[3]) }
func (secret) String() string    { return "***" }
func (secret) GoString() string  { return `secret("***")` }
func (p *person) String() string { return p.Name + " (" + strconv.Itoa(p.Age) + ")" }

func (c *counter) String() string { c.asked++; return fmt.Sprint("counter ", c.n) }
func (c *counter) next() int      { c.n++; return c.n }

func (t *tree) String() string {
	if t == nil {
		return "()"
	}
	s := ""
	if t.left != nil {
		s += t.left.String() + " "
	}
	s += fmt.Sprint(t.Value)
	if t.right != nil {
		s += " " + t.right.String()
	}
	return "(" + s + ")"
}

// Tables lines up columns.
func Tables(s *conform.State, b *web.Browser, e web.Event) {
	rows := []struct {
		name  string
		count int
		price float64
		share float32
		ok    bool
		mark  rune
	}{
		{"apples", 12, 3.5, 12.25, true, '✓'},
		{"Äpfel é", -7, 1234567.891, 0.05, false, '×'},
		{"a very long name", 0, 0.005, 99.95, true, 'x'},
		{"", 1 << 40, -2.675, 100, false, ' '},
	}
	s.Text(fmt.Sprintf("|%-10s|%6s|%10s|%7s|%-5s|%3s|", "name", "count", "price", "share", "ok", "?"))
	for i, r := range rows {
		s.Text(fmt.Sprintf("|%-10s|%6d|%10.2f|%6.1f%%|%-5t|%3c|", r.name, r.count, r.price, r.share, r.ok, r.mark))
		s.Text(fmt.Sprintf("%02d. %.8s %+d %08.3f %x %X %q %U", i+1, r.name, r.count, r.price, r.count, r.name, r.name, r.mark))
		s.Text(fmt.Sprintf("%*d|%-*d|%.*f", 5, i, 4, i, i, r.price))
		s.Text(fmt.Sprint(r), fmt.Sprintf("%+v", r))
	}
	for _, n := range []int{0, 5, 1023, 1024, 1536, 1 << 20, 123456789012} {
		s.Text(size(n))
	}
	s.Text(fmt.Sprintf("%3d%%|%08b|%o|%#o|%#x|%#X|%e|%g|%G", 50, 5, 64, 64, 255, 255, 123456.789, 1e21, 1e-7))
	s.Text(fmt.Sprintf("%6.2f|%-8.1f|%+.0f|% d|%x", 3.14159, 2.25, 2.5, 42, "hello"))
}

func size(n int) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// Values prints everything with the verbs that need no thought.
func Values(s *conform.State, b *web.Browser, e web.Event) {
	ann := person{"Ann", 41, []string{"a", "b c"}, nil}
	acme := account{7, "key", "hidden", 1250, monday, tuesday}
	crew := team{person: person{Name: "Bo", Age: 3}, Days: []day{sunday, 9}, Paid: map[day]money{tuesday: -5, monday: 100}, Any: &ann, error: conform.Lost{X: 1}}
	var none *person
	var nothing any
	var broken error
	list := []any{1, "a", nil, 2.5, 'x', true, ann, &ann, none, acme, monday, money(99), degree(21.55), place{127, 0, 0, 1}, secret("s"),
		[]string{"x", "y z"}, []day{monday, tuesday}, [2]bool{true}, map[string]int{"b": 2, "a": 1}, map[day]secret{monday: "m"},
		struct{}{}, struct{ X, y any }{1, "b"}, []byte("hé"), conform.Lost{Y: 1}, loud{tuesday}}
	for _, x := range list {
		s.Text(fmt.Sprint(x), fmt.Sprintf("%v", x), fmt.Sprintf("%s", x), fmt.Sprintf("%d", x), fmt.Sprintf("%T", x))
		if x != any(&ann) {
			s.Text(fmt.Sprintf("%+v", x))
		}
	}
	roots := []*tree{{1, &tree{Value: 0}, &tree{2, nil, &tree{Value: 3}}}, nil}
	s.Text(fmt.Sprint(roots[0], roots[1]), fmt.Sprintf("%v %s %q", roots, roots[0], roots[:1]), fmt.Sprint(errors.New("bad"), errGone))
	s.Text(fmt.Sprintf("%#v %#v %#v %#v", acme, ann.Tags, list[18:20], []any{nil, 1, "a"}))
	s.Text(fmt.Sprint(ann, &ann, none, nothing, broken), fmt.Sprint(crew), fmt.Sprintf("%+v", crew.Days))
	s.Text(fmt.Sprintf("%v %v %v %s %d", acme, monday, money(5), money(5), money(5)))
	s.Text(fmt.Sprintf("%v %+v %T %q", ann, ann, ann, ann.Tags), fmt.Sprintf("%v|%6v|%-6v|%06v", 1, 2, 3, 4))
	s.Text(fmt.Sprintf("%t %v %08.3f %v %v", e.OK, !e.OK, 3.14159, float32(0.1), 1e6))
	s.Text(fmt.Sprintf("%x % x %X %q %+q %c", "é ", "é ", []byte{1, 171}, 'é', "é😀", 0x1F600))
	s.Text(fmt.Sprintf("%5t|%-7v|%3v|%v", true, false, "a", [][]int{{1}, {2, 3}, nil}))
}

// Wraps makes errors out of others.
func Wraps(s *conform.State, b *web.Browser, e web.Event) {
	for i := range 5 {
		err := load(i)
		s.Text(fmt.Sprint(err), fmt.Sprintf("%v|%s|%q|%T", err, err, err, err))
		s.Bool(errors.Is(err, errGone), errors.Is(err, strconv.ErrSyntax), errors.Is(err, io.EOF))
		if broken, ok := errors.AsType[*strconv.NumError](err); ok {
			s.Text(broken.Func, broken.Num)
		}
		var late *tooLate
		if errors.As(err, &late) {
			s.Int(int(late.day))
			s.Text(fmt.Sprintf("%v, %v", late, *late))
		}
		if err != nil {
			s.Text(fmt.Errorf("again: %w", err).Error(), fmt.Sprint("printed: ", err))
		}
	}
	both := fmt.Errorf("%w and %w", errGone, load(1))
	s.Bool(errors.Is(both, errGone), errors.Is(both, strconv.ErrSyntax), errors.Unwrap(both) == nil)
	s.Text(fmt.Sprintf("%v", errors.Join(both, nil, io.EOF)))
}

var errGone = errors.New("gone")

type tooLate struct{ day day }

func (e *tooLate) Error() string { return fmt.Sprintf("too late for %v", e.day) }

func load(i int) error {
	switch i {
	case 0:
		return nil
	case 1:
		_, err := strconv.Atoi("x1")
		return fmt.Errorf("line %d: %w", i, err)
	case 2:
		return fmt.Errorf("loading %q: %w", "a\tb", fmt.Errorf("inside: %w", errGone))
	case 3:
		return fmt.Errorf("on %s: %w", monday, &tooLate{tuesday})
	}
	return fmt.Errorf("only %d of %d, %v", i, 10, errGone)
}

// Console writes to the terminal, or to the browser's console.
func Console(s *conform.State, b *web.Browser, e web.Event) {
	fmt.Println("hello", 1, 2.5, true, nil, monday, []int{1, 2}, "100% %s %d")
	fmt.Println()
	fmt.Print("one", "two", 3, 4, "five", 6, 7.5, nil, nil, "\n")
	fmt.Printf("%s has %d of %v\n", "Bo", 3, []string{"a"})
	for i := range 4 {
		fmt.Print(i, ",")
	}
	fmt.Println(" done")
	fmt.Printf("two\nlines\n")
	fmt.Print("half a line, ")
	println("and the rest of it")
	n, err := fmt.Println("é", 5)
	s.Int(n)
	s.Bool(err == nil)
	n, _ = fmt.Printf("%d€", 7)
	m, _ := fmt.Print("\n\n")
	s.Int(n, m)
	show := fmt.Println
	show("a value", monday, e.OK)
	each(fmt.Print, "x", 1, "y", 2, 3, "\n")
	fmt.Println(two())
	s.Text(fmt.Sprint(two()), fmt.Sprintln(two()))
	list := []any{"spread", 1, monday}
	fmt.Println(list...)
	fmt.Println(list)
	s.Text(fmt.Sprint(list...), fmt.Sprintln(append(list, "more")...), fmt.Sprintf("%v-%v-%v", list...))
	format := "%d and %v, %s\n"
	if e.OK {
		format = "%v or " + format
	}
	fmt.Printf(format, 1, 2, monday, "last")
	log.SetFlags(0)
	for _, text := range []string{"without its end", "with it\n", "with two\n\n", "\n", ""} {
		fmt.Print("half a line, ")
		log.Print(text)
		log.Printf("%d: %s", len(text), text)
	}
}

func each(print func(...any) (int, error), values ...any) {
	for _, v := range values {
		print(v)
	}
}

func two() (day, error) { return tuesday, errGone }

// Orders prints values that change while others are looked at.
func Orders(s *conform.State, b *web.Browser, e web.Event) {
	c := &counter{}
	s.Text(fmt.Sprint(c, c.next(), c), fmt.Sprintf("%v %d %v %d", c, c.next(), c, c.next()))
	s.Text(fmt.Sprintln(c.next(), c, c.next()), fmt.Errorf("%v: %w, %d", c, errGone, c.next()).Error())
	fmt.Println(c, c.next(), c)
	list := []int{1, 2}
	change := func() int { list[0]++; return list[0] }
	s.Text(fmt.Sprint(list, change(), list), fmt.Sprintf("%v %v", list, change()))
	names := map[string]*counter{"a": c}
	s.Text(fmt.Sprint(names["a"], names["b"] == nil, c.next()))
	s.Text(fmt.Sprintf("%[2]v %[1]d %[2]v", c.next(), c))
	s.Int(c.n, c.asked)
}

// Writers prints to other places than the console.
func Writers(s *conform.State, b *web.Browser, e web.Event) {
	p := &paper{room: 40}
	var w io.Writer = p
	fmt.Fprintf(w, "%s: %d\n", "first", 1)
	fmt.Fprintln(p, "second", 2.5, monday)
	fmt.Fprint(w, "third", 3, 4, "\n")
	n, err := fmt.Fprintf(w, "this is longer than %v", p.room)
	s.Int(n, p.room, p.calls)
	s.Text(p.text, fmt.Sprint(err))
	s.Bool(errors.Is(err, errFull))
	line := fmt.Appendf(nil, "%d %s", 1, "a")
	line = fmt.Append(line, " and ", 2, 3)
	line = fmt.Appendln(line, "", monday)
	s.Text(string(line))
}

// Addresses prints pointers. What one leads to only shows if that is a struct, a list or a
// map, and otherwise its address. Page code has other addresses than Go, so this only
// says where one stands.
func Addresses(s *conform.State, b *web.Browser, e web.Event) {
	n, x, t, on := 7, 1.5, "text", true
	p, filled, err := &n, any(person{}), errors.New("bad")
	var empty any
	for _, x := range []any{&n, &x, &t, &on, &p, &filled, &empty, &err, new(*tree), new(func())} {
		at := fmt.Sprint(x)
		s.Bool(strings.HasPrefix(at, "0x"), at == fmt.Sprintf("%p", x))
		s.Text(strings.ReplaceAll(fmt.Sprintf("%v %+v %#v %s %q %t", x, x, x, x, x, x), at, "at"))
	}
	s.Bool(fmt.Sprint(&n) == fmt.Sprint(p), fmt.Sprint(&n) == fmt.Sprint(&t), fmt.Sprint([]*int{p}) == "["+fmt.Sprint(p)+"]")
	s.Text(fmt.Sprint(&[]int{1}, &[2]string{"a", "b"}, &map[string]int{"a": 1}, &person{}, &[]byte{2}, &[]*int{nil}))

	// A list begins where its first element is, and so does a struct with its first field.
	list, long, point := []int{1, 2, 3}, make([]int, 2000), &conform.Point{}
	at := func(x any) string { return fmt.Sprintf("%p", x) }
	s.Bool(at(list) == at(&list[0]), at(list[1:]) == at(&list[1]), at(&list[1]) == at(&list[0]), at(point) == at(&point.X), at(point) == at(&point.Y))
	s.Bool(at(&long[512]) == at(point), at(&long[1024]) == at(list), at(&long[1999]) == at(long[1999:]))

	// print only knows addresses for most kinds of values.
	var none *conform.Point
	var call func()
	var words map[string]int
	var pipe chan int
	println(none, call, words, pipe, list[:0:0] == nil, list == nil)
	println(empty, error(nil), []int(nil), list[3:] == nil)
	print(words, empty, " ", none, "\n")
	println(any(1) == nil, len(list), cap(list[:1]))
	switch list {
	case nil:
		println("no list")
	default:
		println("a list")
	}
	switch call {
	case nil:
		println("no function")
	}
	switch words {
	default:
		println("a map")
	case nil:
		println("no map")
	}
}

type paper struct {
	text        string
	room, calls int
}

var errFull = errors.New("no room")

func (p *paper) Write(b []byte) (int, error) {
	p.calls++
	if len(b) > p.room {
		return 0, fmt.Errorf("%d of %d: %w", p.room, len(b), errFull)
	}
	p.room -= len(b)
	p.text += string(b)
	return len(b), nil
}
