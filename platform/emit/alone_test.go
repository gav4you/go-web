package emit

import (
	"fmt"
	"strings"
	"testing"
)

// A job has package variables of its own, so it doesn't see what the page changes in one of its own, and
// goweb has to refuse a job that would look at such a place. In these pages no statement says that the page
// and the job share something: it goes through a call, an address, a function, a goroutine and so on.
func TestAlone(t *testing.T) {
	const head = `package PACKAGE

import (
	"strconv"
IMPORTS
	"github.com/gav4you/go-web/platform/web"
)

type S struct {
	N int
	L []int
}

var Page = web.Page[S]{Open: open, Actions: []web.Action[S]{{Name: "done", Do: done}}, Jobs: []web.Job{{Name: "work", Do: work}}}

type T struct {
	X    int
	Next *T
	L    []int
}

func (t *T) inc() int  { t.X++; return t.X }
func (t *T) view() int { return t.X }
func (t T) get() int   { return t.X }

func open(s *S, b *web.Browser, start web.Start) {
	s.N++
	PAGE
	b.Work("done", "work", "")
}

func done(s *S, b *web.Browser, e web.Event) {}

func work(input string, tell func(string)) (string, error) { return strconv.Itoa(READS), nil }

CODE
`
	const (
		pointer = "var a = &T{}\n"
		table   = "var table = []int{1, 2, 3}\n"
		other   = "var other = []int{1, 2, 3}\n"
	)
	cases := []struct {
		name  string
		page  string // what the page does
		reads string // what the job reads
		code  string
	}{
		// The page changes what the job reads.
		{"result", "a.X = 5", "c.X", pointer + "var c = get()\n\nfunc get() *T { return a }"},
		{"results", "a.X = 5", "c.X", "var a, c = both()\n\nfunc both() (*T, *T) { t := &T{}; return t, t }"},
		{"generic", "a.X = 5", "c.X", pointer + "var c = same(a)\n\nfunc same[X any](x X) X { return x }"},
		{"twice", "a.X = 5", "c.X", "var a, c *T\n\nfunc init() { t := &T{}; a, c = t, t }"},
		{"kept", "a.X = 5", "c.X", "var a *T\nvar c = both()\n\nfunc both() *T { t := &T{}; a = t; return t }"},
		{"named_result", "a.X = 5", "c.X", pointer + "var c = get()\n\nfunc get() (t *T) { defer func() { recover(); t = a }(); panic(1) }"},
		{"recovered", "a.X = 5", "c.X", pointer + "var c = get()\n\nfunc get() (t *T) { defer func() { t = recover().(*T) }(); panic(a) }"},
		{"function", "a.X = 5", "c.X", pointer + "var g = func() *T { return a }\nvar c = g()"},
		{"interfaces", "a.X = 5", "c.X", "type giver interface{ give() *T }\n\ntype one struct{}\n\nfunc (one) give() *T { return a }\n\n" + pointer + "var g giver = one{}\nvar c = g.give()"},
		{"channel", "a.X = 5", "c.X", pointer + "var c = get()\n\nfunc get() *T { news := make(chan *T, 1); news <- a; return <-news }"},
		{"in_any", "if t, ok := any(a).(*T); ok { t.X = 5 }", "c.X", pointer + "var c = a"},
		{"in_map", `m["a"].X = 5`, "c.X", "var m = map[string]*T{\"a\": {}}\nvar c = m[\"a\"]"},
		{"in_map_result", `m["a"].X = 5`, "c.X", "var m = map[string]*T{\"a\": {}}\nvar c = find(\"a\")\n\nfunc find(k string) *T { return m[k] }"},
		{"in_map_found", `if t, ok := m["a"]; ok { t.X = 5 }`, "c.X", "var m = map[string]*T{\"a\": {}}\nvar c, _ = m[\"a\"]"},
		{"in_iterator", "for t := range all { t.X = 6 }", "c.X", pointer + "var c = a\nvar all = slices.Values([]*T{a})"},
		{"into_map", "a.X = 5", `m["a"].X`, pointer + "var m = map[string]*T{\"a\": a}"},
		{"into_list", "a.X = 5", "l[0].Next.X", pointer + "var l = []*T{{Next: a}}"},
		{"field", "a.X = 5", "c.Next.X", pointer + "var c = &T{}\n\nfunc init() { c.Next = a }"},
		{"field_call", "a.X = 5", "c.Next.X", pointer + "var c = &T{}\n\nfunc init() { link(c) }\n\nfunc link(t *T) { t.Next = a }"},
		{"address", "n = 5", "*p", "var n int\nvar p = &n"},
		{"address_field", "a.X = 5", "*p", "var a T\nvar p = &a.X"},
		{"address_result", "a.X = 5", "*p", "var a T\nvar p = at()\n\nfunc at() *int { return &a.X }"},
		{"array", "a[1] = 5", "p[1]", "var a [3]int\nvar p = a[:]"},
		{"array_result", "a[1] = 5", "p[1]", "var a [3]int\nvar p = part()\n\nfunc part() []int { return a[:] }"},
		{"list_part", "table[1] = 5", "p[0]", table + "var p = tail(table)\n\nfunc tail(l []int) []int { return l[1:] }"},
		{"list_longer", "table[1] = 5", "p[0]", "var table = make([]int, 3, 9)\nvar p []int\n\nfunc init() { p = append(table, 4) }"},
		{"list_state", "s.L = table; s.L[1] = 5", "table[1]", table},
		{"list_loop", "for _, t := range l { t.X = 5 }", "l[0].X", "var l = []*T{{X: 1}, {X: 2}}"},
		{"method", "inc()", "inc()", pointer + "var inc = a.inc"},
		{"method_reads", "a.X = 5", "view()", pointer + "var view = a.view"},
		{"closure", "a.X = 5", "look()", pointer + "var look = looker(a)\n\nfunc looker(t *T) func() int { return func() int { return t.X } }"},
		{"closure_names", "a.X = 5", "look()", pointer + "var look = looker()\n\nfunc looker() func() int { return func() int { return a.X } }"},
		{"closure_counts", "next()", "next()", "var next = counter()\n\nfunc counter() func() int { n := 0; return func() int { n++; return n } }"},
		// The job itself or something that start-up code leaves behind changes it.
		{"closure_job", "", "next()", "var next = counter()\n\nfunc counter() func() int { t := &T{}; return func() int { t.X++; return t.X } }"},
		{"goroutine", "", "table[0]", table + "\nfunc init() { go func() { for { time.Sleep(time.Millisecond); table[0]++ } }() }"},
		{"goroutine_call", "", "table[0]", table + "\nfunc init() { go run(table) }\n\nfunc run(l []int) { for { time.Sleep(time.Millisecond); l[0]++ } }"},
		{"goroutine_result", "", "p[0]", "var p = begin()\n\nfunc begin() []int { l := make([]int, 3); go func() { for { time.Sleep(time.Millisecond); l[0]++ } }(); return l }"},
		{"goroutine_variable", "", "count", "var count int\n\nfunc init() { go run() }\n\nfunc run() { for { time.Sleep(time.Millisecond); count++ } }"},
		{"timer", "", "table[0]", table + "var timer = time.AfterFunc(time.Second, func() { table[0]++ })"},
		{"timer_variable", "", "count", "var count int\n\nfunc init() { time.AfterFunc(time.Second, func() { count++ }) }"},
		// It's something else each time.
		{"chance", "", "c.X", pointer + "var c = get()\n\nfunc get() *T { return a }\n\nfunc init() { a.X = rand.IntN(1000) }"},

		// Nobody can tell the difference here.
		{"fine_list", "other[1] = 5", "p[0]", other + table + "var p = table[1:]"},
		{"fine_list_state", "s.L = table; other[1] = 5", "table[1]", other + table},
		{"fine_list_result", "other[1] = 5", "p[0]", other + "var p = primes(100)\n\nfunc primes(n int) (l []int) {\n\tfor i := 2; i < n; i++ {\n\t\tif !slices.ContainsFunc(l, func(p int) bool { return i%p == 0 }) {\n\t\t\tl = append(l, i)\n\t\t}\n\t}\n\treturn l\n}"},
		{"fine_list_both", "other[1] = len(squares(5))", "p[0]", other + "var p = squares(100)\n\nfunc squares(n int) []int { l := make([]int, n); for i := range l { l[i] = i * i }; return l }"},
		{"fine_list_getter", "other[1] = 5", "get()[0]", other + table + "\nfunc get() []int { return table }"},
		{"fine_list_method", "grid{1}[0] = 2", "all.sum()", "type grid []int\n\nfunc (g grid) sum() (n int) { for _, x := range g { n += x }; return n }\n\nvar all = grid{1, 2}"},
		{"fine_list_loop", "for _, t := range m { t.X = 5 }", "l[0].X", "var l = []*T{{X: 1}, {X: 2}}\nvar m = []*T{{X: 1}}"},
		{"fine_must", "other[1] = 5", "p[0]", other + "var p = must(load())\n\nfunc must[X any](x X, err error) X { if err != nil { panic(err) }; return x }\n\nfunc load() ([]int, error) { return []int{1}, nil }"},
		{"fine_literal", "other[1] = 5", "p[0]", other + "var p = func() []int { l := make([]int, 5); for i := range l { l[i] = i * i }; return l }()"},
		{"fine_init", "other[1] = 5", "p[0]", "var other, p []int\n\nfunc init() { other, p = make([]int, 3), make([]int, 3); for i := range p { p[i] = i * i } }"},
		{"fine_init_append", "other[1] = 5", "p[0]", other + "var p []int\n\nfunc init() { for i := range 5 { p = append(p, i * i) } }"},
		{"fine_init_call", "other[1] = 5", "p[0]", other + "var p = make([]int, 5)\n\nfunc init() { walk(5, func(i int) { p[i] = i }) }\n\nfunc walk(n int, f func(int)) { for i := range n { f(i) } }"},
		{"fine_init_map", "other[1] = 5", "len(m[0])", other + "var m = map[int][]int{}\n\nfunc init() { for i := range 5 { m[i%2] = append(m[i%2], i) } }"},
		{"fine_words", "other[0] = \"x\"", "len(words) + len(more) + len(sorted)", "var other = []string{\"a\"}\nvar words = strings.Fields(\"one two three\")\nvar more = strings.Split(\"one two three\", \" \")\nvar sorted = slices.Sorted(maps.Keys(map[string]int{\"a\": 1}))\n\nfunc init() { slices.Sort(words) }"},
		{"fine_map", `other["a"] = nil`, "len(letters)", "var other = map[string][]string{}\nvar letters = group(\"one two three\")\n\nfunc group(text string) map[string][]string {\n\tm := map[string][]string{}\n\tfor _, w := range strings.Fields(text) {\n\t\tm[w[:1]] = append(m[w[:1]], w)\n\t}\n\treturn m\n}"},
		{"fine_tree", "other.X = 4", "tree.X", "var other = &T{}\nvar tree = grow(4)\n\nfunc grow(n int) *T { if n == 0 { return nil }; return &T{X: n, Next: grow(n - 1)} }"},
		{"fine_tree_loop", "other = grow(3); other.X = 4", "tree.X", "var other = &T{}\nvar tree = grow(4)\n\nfunc grow(n int) *T { var t *T; for i := range n { t = &T{Next: t}; t.X = i }; return t }"},
		{"fine_struct", "s.N = len(conf.List); other.X = 5", "conf.List[1]", "type Conf struct {\n\tList  []int\n\tNames map[string]int\n}\n\nvar other = &T{}\nvar conf = Conf{List: []int{1, 2}, Names: map[string]int{}}"},
		{"fine_date", "s.N = int(began.Unix())", "int(epoch.Unix() + day.Unix())", "var began = time.Now()\nvar epoch = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)\nvar day = &epoch"},
		{"fine_method", "s.N = 7", "get()", "var a = T{X: 3}\nvar get = a.get"},
		{"fine_closure", "s.N = 7", "double(2)", "var double = scale(2)\n\nfunc scale(f int) func(int) int { return func(x int) int { return x * f } }"},
		{"fine_closure_names", "s.N = 7", "look()", pointer + "var look = looker()\n\nfunc looker() func() int { return func() int { return a.X } }"},
	}
	var files, paths []string
	for _, c := range cases {
		imports := ""
		for _, path := range []string{"maps", "math/rand/v2", "slices", "strings", "time"} {
			if name := strings.TrimPrefix(strings.TrimSuffix(path, "/v2"), "math/"); strings.Contains(c.code, name+".") {
				imports += fmt.Sprintf("\t%q\n", path)
			}
		}
		files = append(files, c.name+"/page.go", strings.NewReplacer("PACKAGE", c.name, "IMPORTS", imports, "PAGE", c.page, "READS", c.reads, "CODE", c.code).Replace(head))
		paths = append(paths, "./"+c.name)
	}
	prog, err := Load(module(t, "1.26", files...), paths...)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		_, err := prog.Page("site/"+c.name, "Page", Options{})
		fine := strings.HasPrefix(c.name, "fine_")
		if err != nil && (fine || !strings.Contains(err.Error(), `the job "work" uses the variable`)) {
			t.Errorf("%s: %v", c.name, err)
		} else if err == nil && !fine {
			t.Errorf("%s: the job reads something that changes, and nobody says so\n%s", c.name, c.code)
		}
	}
}
