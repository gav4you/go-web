package main

import (
	"embed"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
)

// The tables, a folder for each set. Their columns have two or more spaces between them.
//
//go:embed forms copies embedded lists loops maps json values
var tables embed.FS

// A set has pages that aren't random. They have everything that its tables describe.
type set struct {
	name, usage string
	pages       func(c *checker) ([]list, error)
	repair      bool // what Go Web refuses is taken out of a page, like from a random one
	ends        bool // every page has to get to its end
}

type list struct {
	title string
	pages []sample
}

// sets are all of them. Each has a flag with its name.
var sets = []set{
	{"forms", "every form of a value next to a call that changes it", (*checker).forms, false, false},
	{"copies", "every way to copy a struct or an array, and then to change one of the two", one("pages with copies", (*checker).copies), true, true},
	{"embedded", "every two things that can happen to a struct that embeds something", pairsOf("embedded"), true, true},
	{"lists", "every two things that can happen to a list, whose elements other lists may share", longToo, true, true},
	{"maps", "every two things that can happen to a map", pairsOf("maps"), true, true},
	{"loops", "every two things that can happen in a round of a loop", one("pages with loops", (*checker).loops), true, true},
	{"json", "thousands of texts in JSON, right ones and wrong ones, read into all kinds of fields", (*checker).texts, false, true},
	{"values", "all calculations with numbers at the edges of every type, and with texts", one("pages that calculate", (*checker).values), true, true},
}

func one(title string, pages func(*checker) ([]sample, error)) func(*checker) ([]list, error) {
	return func(c *checker) ([]list, error) {
		all, err := pages(c)
		return []list{{title, all}}, err
	}
}

func pairsOf(dir string) func(*checker) ([]list, error) {
	return one("pages with pairs", func(c *checker) ([]sample, error) { return c.pairs(dir) })
}

// longToo adds a page in which lists get long. Go Web doesn't tell a page how much room a list has. But two lists that
// both get another element share it only if there is room.
func longToo(c *checker) ([]list, error) {
	all, err := pairsOf("lists")(c)
	if err != nil {
		return nil, err
	}
	code := `type T struct{ A int }

type P struct {
	A *T
	B int32
}

type N struct {
	A int64
	B int32
	C byte
}

type M struct {
	A string
	B *T
	C byte
}

func body() {
	t, u := &T{1}, &T{2}
	_ = u
`
	for _, kind := range readTable("lists/long.txt") {
		code += replace(`	{
		// It gets one element at a time, and moves when there is no room.
		l := []KIND{ONE}
		for n := 1; n < 20000; n++ {
			old := l
			l = append(l, ONE)
			old[0] = TWO
			if n > 32 && l[0] != (TWO) {
				note.Int(n)
			}
			l[0] = ONE
		}
		// It gets many at once.
		many := make([]KIND, 5000)
		for n := 33; n < 5000; n++ {
			l := append([]KIND{}, many[:n]...)
			a, b := append(l, ONE), append(l, TWO)
			if a[n] == b[n] {
				note.Int(n)
			}
		}
	}
`, "KIND", kind[0], "ONE", kind[1], "TWO", kind[2])
	}
	all[0].pages = append(all[0].pages, sample{"long lists", withImports(code + "}\n")})
	return all, nil
}

// compare compares all pages of the set, and shows those where Go Web is wrong. It returns true if there are none.
func (s set) compare(c *checker, p platform, small bool) (bool, error) {
	lists, err := s.pages(c)
	if err != nil {
		return false, err
	}
	var repair func(string, ...int) string
	if s.repair {
		repair = c.without
	}
	p.ends = s.ends
	var titles []string
	var all [][]answer
	ok := true
	for _, l := range lists {
		answers, right, err := try(c, p, (len(l.pages)+batch-1)/batch, func(i int) []sample {
			return l.pages[i*batch : min((i+1)*batch, len(l.pages))]
		}, repair, small)
		if err != nil {
			return false, err
		}
		titles, all, ok = append(titles, fmt.Sprint(len(answers), " ", l.title)), append(all, answers), ok && right
	}
	fmt.Print(count(titles, all...))
	if s.repair {
		fmt.Print(takenOut(slices.Concat(all...)))
	}
	return ok, nil
}

// spread returns at most count of the pages, from all parts of the sets.
func spread(c *checker, sets []set, count int) (some []sample, err error) {
	var all []sample
	for _, s := range sets {
		lists, err := s.pages(c)
		if err != nil {
			return nil, err
		}
		for _, l := range lists {
			all = append(all, l.pages...)
		}
	}
	count = min(count, len(all))
	for i := range count {
		some = append(some, all[i*len(all)/count])
	}
	return some, nil
}

// readLines returns the lines of a file as they are, without those that are empty or a comment.
func readLines(name string) (lines []string) {
	text, err := fs.ReadFile(tables, name)
	if err != nil {
		panic(err)
	}
	for line := range strings.SplitSeq(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	return lines
}

// readTable reads a table.
func readTable(name string) (rows [][]string) {
	for _, line := range readLines(name) {
		rows = append(rows, columns.Split(strings.TrimSpace(line), -1))
	}
	return rows
}

var columns = regexp.MustCompile(`  +`)
