package main

import (
	"embed"
	"fmt"
	"go/token"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// The tables that forms puts together. Their columns have two or more spaces between them.
//
//go:embed forms copies embedded
var tables embed.FS

// readTable reads a table. It leaves out empty lines and comments.
func readTable(name string) [][]string {
	text, err := fs.ReadFile(tables, name)
	if err != nil {
		panic(err)
	}
	var rows [][]string
	for line := range strings.Lines(strings.ReplaceAll(string(text), "\r\n", "\n")) {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			rows = append(rows, columns.Split(line, -1))
		}
	}
	return rows
}

var columns = regexp.MustCompile(`  +`)

// forms writes a page for every way in which a call can change a value that is read next to it: all values at all
// places, whole lines, and all ways to change something in all kinds of calls. Pages that Go doesn't accept are left
// out, but each row of a table has to be in a page.
func (c *checker) forms() (values, lines, ways []sample, err error) {
	kinds := map[string][]string{} // how to show a value of a type, and some values
	for _, row := range readTable("forms/types.txt") {
		kinds[row[0]] = row[1:]
	}
	add := func(list *[]sample, name string, f form) bool {
		s := sample{name, f.page()}
		if errs := c.check(s.code).errs; len(errs) > 0 {
			return false
		}
		if !strings.Contains(s.code, "note.") {
			err = fmt.Errorf("the page for %s shows nothing", name)
		}
		*list = append(*list, s)
		return true
	}
	unused := func(where string, row []string) {
		err = noPage(where, row)
	}

	places := readTable("forms/places.txt") // a name, statements, and maybe declarations
	used := make([]bool, len(places))
	for _, row := range readTable("forms/values.txt") {
		value, kind := row[0], row[1]
		for _, change := range row[2:] {
			some := false
			for i, place := range places {
				later := kinds[kind][1:2]
				if strings.Contains("less lessafter min max", place[0]) {
					later = kinds[kind][1:]
				}
				for _, y := range later {
					names := []string{"T", kind, "X", "change()", "Y", "later()", "E", value}
					f := form{code: replace(place[1], names...), change: change, kind: kind, show: kinds[kind][0], later: y}
					if len(place) > 2 {
						f.more = replace(place[2], names...)
					}
					if add(&values, fmt.Sprintf("%s with %s and %s", place[0], value, change), f) {
						some, used[i] = true, true
					}
				}
			}
			if !some {
				unused("forms/values.txt", []string{value, kind, change})
			}
		}
	}
	if i := slices.Index(used, false); i >= 0 {
		unused("forms/places.txt", places[i])
	}

	shown := map[string]string{}
	for _, row := range readTable("forms/shown.txt") {
		shown[row[0]] = row[1]
	}
	for _, row := range readTable("forms/lines.txt") {
		for _, op := range operators {
			line := strings.ReplaceAll(row[0], "OP", op)
			changes := row[1:]
			if len(changes) == 0 {
				changes = []string{"k0 = 1"}
			}
			code := replace(line, "X", "change()")
			// Whatever the line changes has to show, except variables of its own.
			names, _ := namesIn(line)
			for _, m := range defined.FindAllStringSubmatch(line, -1) {
				for name := range strings.SplitSeq(m[1]+m[2], ", ") {
					delete(names, name)
				}
			}
			for _, name := range slices.Sorted(maps.Keys(names)) {
				if shown[name] != "" {
					code += "; " + shown[name]
				}
			}
			for _, change := range changes {
				f := form{code: code, change: change, kind: "int", show: kinds["int"][0], later: "1"}
				if !add(&lines, line+" with "+change, f) && op == "=" {
					unused("forms/lines.txt", []string{line, change})
				}
			}
			if line == row[0] {
				break
			}
		}
	}

	calls := readTable("forms/calls.txt")
	for _, row := range readTable("forms/ways.txt") {
		value, kind := row[0], row[1]
		for _, change := range row[2:] {
			for _, call := range calls {
				f := form{code: "both(" + value + ", " + call[0] + ")", change: change, kind: kind, show: kinds[kind][0], later: kinds[kind][1]}
				if len(call) > 1 && call[1] != "-" {
					f.more = call[1]
				}
				if len(call) > 2 {
					f.code = call[2] + "; " + f.code
				}
				if !add(&ways, fmt.Sprintf("%s next to %s with %s", value, call[0], change), f) {
					unused("forms/ways.txt and calls.txt", []string{value, change, call[0]})
				}
			}
		}
	}
	return values, lines, ways, err
}

// compareForms compares all forms, and shows those where Go Web is wrong. It returns true if there are none.
func compareForms(c *checker, p platform, small bool) (bool, error) {
	values, lines, ways, err := c.forms()
	if err != nil {
		return false, err
	}
	return compareLists(c, p, small, nil, list{"values", values}, list{"whole lines", lines}, list{"ways to change", ways})
}

// compareCopies does the same with all ways to copy something. What Go Web refuses in a page is taken out, like in a
// random one.
func compareCopies(c *checker, p platform, small bool) (bool, error) {
	pages, err := c.copies()
	if err != nil {
		return false, err
	}
	return compareLists(c, p, small, c.without, list{"pages with copies", pages})
}

// comparePairs does the same with everything that can happen to the values in a folder.
func comparePairs(c *checker, p platform, dir string, small bool) (bool, error) {
	pages, err := c.pairs(dir)
	if err != nil {
		return false, err
	}
	return compareLists(c, p, small, c.without, list{"pages with pairs", pages})
}

type list struct {
	title string
	pages []sample
}

func compareLists(c *checker, p platform, small bool, repair func(string, ...int) string, lists ...list) (bool, error) {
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
	if repair != nil {
		fmt.Print(takenOut(slices.Concat(all...)))
	}
	return ok, nil
}

// defined finds the variables that a line defines.
var defined = regexp.MustCompile(`(\w+(?:, \w+)*) :=|var (\w+)`)

var operators = []string{"=", "+=", "-=", "*=", "/=", "%=", "|=", "&^=", "<<="}

// A form is a small page: code calls something that does change.
type form struct {
	code, change string
	kind         string // the type of the value that is read
	show, later  string // how to show it, and another value of that type
	more         string // declarations that only this page has
}

func (f form) page() string {
	change := func(code string) string { return strings.ReplaceAll(code, "CHANGE", f.change) }
	code := declared(change("func body() { "+f.code+" }\n\n"+f.more), change(replace(helpers, "T", f.kind, "SHOW", f.show, "LATER", f.later)))
	return "// Go Web may refuse this.\n" + withImports(code)
}

// declared puts the declarations of declared.txt and of helpers before code, but only those that it needs, so that
// nothing else gets in the way.
func declared(code, helpers string) string {
	var rows []string
	for _, row := range readTable("forms/declared.txt") {
		rows = append(rows, strings.Join(row, " "))
	}
	rows = append(rows, strings.Split(strings.TrimSpace(helpers), "\n\n")...)
	needed := make([]bool, len(rows))
	names, selected := namesIn(code)
	for more := true; more; {
		more = false
		for i, row := range rows {
			m := declares.FindStringSubmatch(row)
			kind, receiver, name := m[1], m[2], m[3]
			if needed[i] || !names[name] && receiver == "" || receiver != "" && !(names[receiver] && selected[name]) {
				continue
			}
			needed[i], more = true, true
			some, others := namesIn(row)
			for name := range some {
				if kind != "type" || token.IsExported(name) { // the others are fields
					names[name] = true
				}
			}
			maps.Copy(selected, others)
		}
	}
	all := ""
	for i, row := range rows {
		if needed[i] {
			all += row + "\n\n"
		}
	}
	return all + code
}

// declares finds what a declaration is, its name, and for a method the type of its receiver.
var declares = regexp.MustCompile(`^(type|var|func)(?: \(\w+ \*?(\w+)\))? (\w+)`)

func noPage(where string, row []string) error {
	return fmt.Errorf("%s: Go accepts no page with %s", where, strings.Join(row, "  "))
}

// withImports makes a page out of declarations.
func withImports(code string) string {
	paths := ""
	for _, path := range append(slices.Clone(packages), notePath) {
		paths += fmt.Sprintf("\t%q\n", path)
	}
	return imports("package page\n\nimport (\n" + paths + ")\n\n" + code)
}

// helpers are the functions that the places need, for one type of value.
const helpers = `
func change() int { CHANGE; return 1 }

func later() T { CHANGE; return LATER }

type pair struct{ v T; k int }

func (w pair) both(v T, k int) { both(v, k) }

func (w *pair) other(v T, k int) { both(v, k) }

func show(v T) { SHOW }

func both(v T, k int) { show(v); note.Int(k) }

func both2(v T, k bool) { show(v); note.Bool(k) }

func swap(k int, v T) { both(v, k) }

func all(v ...T) { for _, k := range v { show(k) } }

var b0 = true
`

// replace puts something else in the place of names.
func replace(code string, pairs ...string) string {
	for i := 0; i < len(pairs); i += 2 {
		code = regexp.MustCompile(`\b`+pairs[i]+`\b`).ReplaceAllString(code, pairs[i+1])
	}
	return code
}

// namesIn returns the names in code, and apart from them those after a dot. It leaves out what is in a text, and the
// names of fields that get a value.
func namesIn(code string) (names, selected map[string]bool) {
	names, selected = map[string]bool{}, map[string]bool{}
	code = keys.ReplaceAllString(quoted.ReplaceAllString(code, `""`), "$1")
	for _, m := range name.FindAllStringSubmatch(code, -1) {
		if m[1] == "." {
			selected[m[2]] = true
		} else {
			names[m[2]] = true
		}
	}
	return names, selected
}

var (
	name   = regexp.MustCompile(`(^|\W)([A-Za-z_]\w*)`)
	keys   = regexp.MustCompile(`([{,] *)\w+:`)
	quoted = regexp.MustCompile("\"[^\"]*\"|`[^`]*`")
)
