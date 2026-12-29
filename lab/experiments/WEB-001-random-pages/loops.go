package main

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	ending9 = regexp.MustCompile(`\b([a-z])9\b`)
	label   = regexp.MustCompile(`\bout\b`)
	loopAt  = regexp.MustCompile(`\bfor `)
)

// loops writes a page for every loop and everything that can happen in its rounds. Something else happens in the same
// round, before or after it: all other things, one after another, each in a function of its own.
func (c *checker) loops() (pages []sample, err error) {
	loops, steps := readLines("loops/loops.txt"), readTable("loops/steps.txt")
	part := func(loop string, list ...[]string) string {
		code := [3]string{} // before the loop, in each round, and after the loop
		for i, step := range list {
			for k, s := range step {
				if s != "-" {
					code[k] += ending9.ReplaceAllString(s, "${1}"+string(rune('a'+i))) + "; "
				}
			}
		}
		if label.MatchString(code[1]) {
			at := loopAt.FindStringIndex(loop)
			loop = loop[:at[0]] + "out: " + loop[at[0]:]
		}
		if strings.Contains(loop, "ROUND") {
			loop = "rounds := 0; " + strings.ReplaceAll(loop, "ROUND", "if rounds++; rounds > 30 { break }")
		}
		loop = strings.Replace(loop, "BODY; ", code[1], 1)
		return withImports(declared("func body() { "+code[0]+loop+"; "+code[2]+" }", ""))
	}
	all, fit := make([][]sample, len(loops)), make([][]int, len(loops))
	err = each(len(loops), 4, func(i int) error {
		for k, step := range steps {
			if len(c.check(part(loops[i], step)).errs) == 0 {
				fit[i] = append(fit[i], k)
			}
		}
		for _, k := range fit[i] {
			var parts []string
			for _, other := range fit[i] {
				for _, list := range [][][]string{{steps[k], steps[other]}, {steps[other], steps[k]}} {
					if s := c.check(part(loops[i], list...)); len(s.errs) == 0 {
						parts = append(parts, renamed(s.code, fmt.Sprint("_", len(parts)+1)))
					}
				}
			}
			if len(parts) > 0 {
				all[i] = append(all[i], sample{fmt.Sprintf("%s with %s, next to something else", loops[i], strings.Join(steps[k], " | ")), joined(parts)})
			}
		}
		return nil
	})
	used := map[int]bool{}
	for i, list := range all {
		if len(list) == 0 {
			return nil, noPage("loops/loops.txt", loops[i:i+1])
		}
		pages = append(pages, list...)
		for _, k := range fit[i] {
			used[k] = true
		}
	}
	for k, step := range steps {
		if !used[k] {
			return nil, noPage("loops/steps.txt", step)
		}
	}
	return pages, err
}

// compareLoops compares them.
func compareLoops(c *checker, p platform, small bool) (bool, error) {
	pages, err := c.loops()
	if err != nil {
		return false, err
	}
	p.ends = true
	return compareLists(c, p, small, c.without, list{"pages with loops", pages})
}
