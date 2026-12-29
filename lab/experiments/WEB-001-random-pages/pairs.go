package main

import (
	"fmt"
	"strings"
)

// pairs writes a page for every type and every place that can hold a value of it, and for everything that can happen
// to this value. A step has two halves, and in between another one happens. All these other ones are in the same page,
// each with types and variables of its own.
func (c *checker) pairs(dir string) (pages []sample, err error) {
	types, holders, steps := readTable(dir+"/types.txt"), readTable(dir+"/holders.txt"), readTable(dir+"/steps.txt")
	type place struct{ kind, holder []string }
	var places []place
	for _, kind := range types {
		for _, holder := range holders {
			places = append(places, place{kind, holder})
		}
	}
	// part returns a page in which these steps happen to a value, each of them within the one before.
	part := func(at place, list ...[]string) string {
		first, later := "", ""
		for i, step := range list {
			own := func(code string) string { return replace(code, "([a-z])9", "${1}"+string(rune('a'+i))) + "; " }
			if step[0] != "-" {
				first += own(step[0])
			}
			later = own(step[1]) + later
		}
		code := at.holder[1]
		if !strings.Contains(code, "REST") {
			code += "; REST"
		}
		code = "func body() { " + strings.Replace(code, "REST", first+later+"show(V)", 1) + " }"
		if len(at.holder) > 2 {
			code += "\n\n" + at.holder[2]
		}
		names := []string{"V", at.holder[0]}
		for i, name := range []string{"T", "", "ONE", "TWO", "NEW", "ELEMENT", "KA", "KB", "KC"} {
			if name != "" && i < len(at.kind) {
				names = append(names, name, at.kind[i])
			}
		}
		return withImports(declared(replace(code, names...), replace(copyHelpers, "T", at.kind[0], "SHOW", at.kind[1])))
	}
	all, fit := make([][]sample, len(places)), make([][]int, len(places))
	each(len(places), 4, func(i int) error {
		at := places[i]
		for k, step := range steps {
			if len(c.check(part(at, step)).errs) == 0 {
				fit[i] = append(fit[i], k)
			}
		}
		for _, k := range fit[i] {
			var parts []string
			for _, other := range fit[i] {
				parts = append(parts, renamed(part(at, steps[k], steps[other]), fmt.Sprint("_", len(parts)+1)))
			}
			name := fmt.Sprintf("%s with %s: %s, then something else, then %s", at.kind[0], strings.Join(at.holder[1:], " and "), steps[k][0], steps[k][1])
			all[i] = append(all[i], sample{name, joined(parts)})
		}
		return nil
	})
	used := map[int]bool{}
	for i, list := range all {
		if len(list) == 0 {
			return nil, noPage(dir, append(places[i].kind, places[i].holder...))
		}
		pages = append(pages, list...)
		for _, k := range fit[i] {
			used[k] = true
		}
	}
	for k, step := range steps {
		if !used[k] {
			return nil, noPage(dir+"/steps.txt", step)
		}
	}
	return pages, nil
}
