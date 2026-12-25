package main

import (
	"embed"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
)

// The tables that forms puts together. Their columns have two or more spaces between them.
//
//go:embed forms
var tables embed.FS

// readTable reads a table. It leaves out empty lines and comments.
func readTable(name string) [][]string {
	text, err := fs.ReadFile(tables, "forms/"+name)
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
	for _, row := range readTable("types.txt") {
		kinds[row[0]] = row[1:]
	}
	add := func(list *[]sample, name string, f form) bool {
		s := sample{name, f.page()}
		if errs := c.check(s.code).errs; len(errs) > 0 {
			return false
		}
		*list = append(*list, s)
		return true
	}
	unused := func(where string, row []string) {
		err = fmt.Errorf("forms/%s: Go accepts no page with %s", where, strings.Join(row, "  "))
	}

	places := readTable("places.txt") // a name, statements, and maybe declarations
	used := make([]bool, len(places))
	for _, row := range readTable("values.txt") {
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
				unused("values.txt", []string{value, kind, change})
			}
		}
	}
	if i := slices.Index(used, false); i >= 0 {
		unused("places.txt", places[i])
	}

	for _, row := range readTable("lines.txt") {
		for _, op := range operators {
			line := strings.ReplaceAll(row[0], "OP", op)
			changes := row[1:]
			if len(changes) == 0 {
				changes = []string{"k0 = 1"}
			}
			for _, change := range changes {
				f := form{code: replace(line, "X", "change()"), change: change, kind: "int", show: kinds["int"][0], later: "1"}
				if !add(&lines, line+" with "+change, f) && op == "=" {
					unused("lines.txt", []string{line, change})
				}
			}
			if line == row[0] {
				break
			}
		}
	}

	calls := readTable("calls.txt")
	for _, row := range readTable("ways.txt") {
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
					unused("ways.txt and calls.txt", []string{value, change, call[0]})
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
	var titles []string
	var all [][]answer
	ok := true
	for _, t := range []struct {
		title string
		pages []sample
	}{{"values", values}, {"whole lines", lines}, {"ways to change", ways}} {
		answers, right, err := try(c, p, (len(t.pages)+batch-1)/batch, func(i int) []sample {
			return t.pages[i*batch : min((i+1)*batch, len(t.pages))]
		}, nil, small)
		if err != nil {
			return false, err
		}
		titles, all, ok = append(titles, fmt.Sprint(len(answers), " ", t.title)), append(all, answers), ok && right
	}
	fmt.Print(count(titles, all...))
	return ok, nil
}

var operators = []string{"=", "+=", "-=", "*=", "/=", "%=", "|=", "&^=", "<<="}

// A form is a small page: code calls something that does change.
type form struct {
	code, change string
	kind         string // the type of the value that is read
	show, later  string // how to show it, and another value of that type
	more         string // declarations that only this page has
}

func (f form) page() string {
	code := "func body() { " + f.code + " }\n\n" + f.more + "\n" + replace(helpers, "T", f.kind, "SHOW", f.show, "LATER", f.later)
	code = strings.ReplaceAll(code, "CHANGE", f.change)
	// Only what the page needs, so that nothing else gets in the way.
	used := namesIn(code)
	declared := ""
	for _, row := range readTable("declared.txt") {
		if words := strings.Fields(row[0]); words[0] != "var" || used[words[1]] {
			declared += strings.Join(row, " ") + "\n\n"
		}
	}
	paths := ""
	for _, path := range append(slices.Clone(packages), notePath) {
		paths += fmt.Sprintf("\t%q\n", path)
	}
	return imports("// Go Web may refuse this.\npackage page\n\nimport (\n" + paths + ")\n\n" + declared + code)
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
		code = regexp.MustCompile(`\b`+pairs[i]+`\b`).ReplaceAllLiteralString(code, pairs[i+1])
	}
	return code
}

// namesIn returns the names in code, but not what comes after a dot or is in a text.
func namesIn(code string) map[string]bool {
	all := map[string]bool{}
	for _, m := range name.FindAllStringSubmatch(quoted.ReplaceAllString(code, `""`), -1) {
		all[m[1]] = true
	}
	return all
}

var (
	name   = regexp.MustCompile(`(?:^|[^\w.])([A-Za-z_]\w*)`)
	quoted = regexp.MustCompile("\"[^\"]*\"|`[^`]*`")
)
