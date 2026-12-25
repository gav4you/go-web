// Package native runs the page of package grid as ordinary Go.
package native

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"unicode"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/grid/values"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/web"
)

// Run runs every case and writes the results as JSON for grid.js. "cases" holds a
// list for each function, with a list for each of its cases. That starts with
// whether the case stopped, and goes on with its notes. "unassigned" are the
// characters that this version of Go doesn't know yet, as pairs of the first and
// the last one.
func Run(page web.Page[values.State], cases map[string]int, to io.Writer) error {
	w := bufio.NewWriter(to)
	out := json.NewEncoder(w)
	out.SetEscapeHTML(false)
	w.WriteString(`{"unassigned":`)
	if err := out.Encode(unassigned()); err != nil {
		return err
	}
	w.WriteString(`,"cases":{`)
	for i, a := range page.Actions {
		if i > 0 {
			w.WriteString(",")
		}
		list := make([][]any, cases[a.Name])
		for n := range list {
			var s values.State
			list[n] = append([]any{stops(func() { a.Do(&s, new(web.Browser), web.Event{Name: a.Name, Num: n}) })}, notes(s)...)
		}
		fmt.Fprintf(w, "%q:", a.Name)
		if err := out.Encode(list); err != nil {
			return err
		}
	}
	w.WriteString("}}\n")
	return w.Flush()
}

func unassigned() (list [][2]rune) {
	for c := range rune(unicode.MaxRune + 1) {
		if !unicode.Is(unicode.Cn, c) {
			continue
		}
		if last := len(list) - 1; last >= 0 && list[last][1] == c-1 {
			list[last][1] = c
		} else {
			list = append(list, [2]rune{c, c})
		}
	}
	return list
}

func stops(f func()) (stopped bool) {
	defer func() { stopped = recover() != nil }()
	f()
	return false
}

// notes writes numbers in a way that shows every bit of them.
func notes(s values.State) []any {
	var list []any
	for _, x := range s.Notes {
		switch x.Kind {
		case 0:
			if x.Int > 1<<53-1 || x.Int < 1-1<<53 {
				list = append(list, fmt.Sprintf("integer %d", x.Int))
			} else {
				list = append(list, x.Int)
			}
		case 1:
			bits := math.Float64bits(x.Float)
			if math.IsNaN(x.Float) {
				bits = 0x7ff8000000000000 // Go and browsers may differ in bits that nobody sees
			}
			list = append(list, fmt.Sprintf("float %016x", bits))
		case 2:
			list = append(list, "text "+x.Text)
		case 3:
			list = append(list, x.Bool)
		}
	}
	return list
}
