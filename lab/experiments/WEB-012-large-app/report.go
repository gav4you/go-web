package main

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// often is how many functions need to have a reason before the summary names it.
const often = 5

// summary says how much is accepted, and what is in the way of the rest. It names nothing of the program.
func (a *app) summary() string {
	var out strings.Builder
	layer, pages := 0, 0
	for _, p := range a.packages {
		if p.layer {
			layer++
		} else {
			pages++
		}
	}
	rest := a.rest()
	lines, ownLines, own, all, starts := 0, 0, 0, 0, 0
	var ownUnits, allUnits []unit
	for _, f := range rest {
		n := f.to - f.from + 1
		lines += n
		if len(f.own) == 0 {
			own++
			ownLines += n
		}
		if len(f.all) == 0 {
			all++
		}
		ownUnits = append(ownUnits, newUnit(f.own, 1))
		allUnits = append(allUnits, newUnit(f.all, 1))
	}
	for _, p := range a.packages {
		if !p.layer && len(p.starts) == 0 {
			starts++
		}
	}
	fmt.Fprintf(&out, "%d packages, and %d more that reach the browser with syscall/js, with %d functions\n", pages, layer, len(a.functions)-len(rest))
	fmt.Fprintf(&out, "%d functions with %d lines in the %d packages\n", len(rest), lines, pages)
	fmt.Fprintf(&out, "  %4d  %s  have nothing in their own code that is refused (%s of the lines)\n", own, percent(own, len(rest)), strings.TrimSpace(percent(ownLines, lines)))
	fmt.Fprintf(&out, "  %4d  %s  can be used in a page: neither they, nor what they call, nor start-up code is refused\n", all, percent(all, len(rest)))
	fmt.Fprintf(&out, "  %4d of %d packages can start in a page\n", starts, pages)

	for _, part := range []struct {
		name  string
		units []unit
	}{{"What a function's own code needs", ownUnits}, {"What it needs with all that it calls, and with start-up code", allUnits}} {
		now, order := rank(part.units)
		fmt.Fprintf(&out, "\n%s\n  %-58s  accepted  needed by\n  %-58s  %s\n", part.name, "feature, each with those above it", "now", percent(int(now*float64(len(rest))+.5), len(rest)))
		for _, s := range order {
			fmt.Fprintf(&out, "  %-58s  %s      %s\n", s.feature, percent(int(s.accepted*float64(len(rest))+.5), len(rest)), percent(int(s.needed*float64(len(rest))+.5), len(rest)))
		}
	}

	reasons, functions := map[string]int{}, map[string]map[*function]bool{}
	for _, f := range rest {
		for _, r := range f.own {
			why := a.public(r.Why)
			reasons[why]++
			if functions[why] == nil {
				functions[why] = map[*function]bool{}
			}
			functions[why][f] = true
		}
	}
	fmt.Fprintf(&out, "\nThe reasons that at least %d functions have in their own code: how many functions, and at how many places\n", often)
	order := slices.SortedFunc(maps.Keys(reasons), func(x, y string) int {
		return cmp.Or(cmp.Compare(len(functions[y]), len(functions[x])), cmp.Compare(reasons[y], reasons[x]), strings.Compare(x, y))
	})
	for _, why := range order {
		if len(functions[why]) < often {
			fmt.Fprintf(&out, "  and %d more\n", len(order)-slices.Index(order, why))
			break
		}
		fmt.Fprintf(&out, "  %5d %5d  %s\n", len(functions[why]), reasons[why], why)
	}
	return out.String()
}

// rest returns the functions outside of the packages with syscall/js.
func (a *app) rest() []*function {
	return slices.DeleteFunc(slices.Clone(a.functions), func(f *function) bool { return f.pkg.layer })
}

func percent(n, all int) string { return fmt.Sprintf("%3.0f%%", 100*float64(n)/float64(max(all, 1))) }

var (
	numbers = regexp.MustCompile(`\[\d+\]|\bline \d+`)
	remarks = regexp.MustCompile(` \((only|map keys|the )[^()]*\)$`)
	named   = []struct {
		words  *regexp.Regexp
		public string
	}{
		{regexp.MustCompile(`the method \w+ as a value`), "a method of an interface as a value"},
		{regexp.MustCompile(`the generic function \w+`), "a generic function"},
		{regexp.MustCompile(`^\w+ has no body in Go`), "\"… has no body in Go\", which isn't true"},
		{regexp.MustCompile(`interface\{[^}]+\}`), "interface{…}"},
		{regexp.MustCompile(`(iter\.Seq2?)\[.*\]`), "$1"},
	}
	qualified = regexp.MustCompile(`\b[\w/]+\.[A-Za-z_]\w*(\[[^\]]*\])?`)
)

// public takes the names of the program out of a reason. Those of the standard library stay.
func (a *app) public(why string) string {
	why = strings.TrimPrefix(why, "page code can't use ")
	why = remarks.ReplaceAllString(why, "")
	why = numbers.ReplaceAllStringFunc(why, func(s string) string {
		if s[0] == '[' {
			return "[N]"
		}
		return "line N"
	})
	own := map[string]bool{}
	for _, p := range a.packages {
		own[p.name], own[p.path] = true, true
	}
	why = qualified.ReplaceAllStringFunc(why, func(s string) string {
		start := strings.LastIndex(strings.SplitN(s, "[", 2)[0], ".")
		if own[s[:start]] {
			return "T"
		}
		return s
	})
	for _, n := range named {
		why = n.words.ReplaceAllString(why, n.public)
	}
	return why
}

// state is "own" if a function's own code is refused, "calls" if only what it calls or start-up code is, and "yes"
// if a page can use it.
func (f *function) state() string {
	switch {
	case len(f.own) > 0:
		return "own"
	case len(f.all) > 0:
		return "calls"
	}
	return "yes"
}

// details has every refusal with its place, for the people who may see the program.
func (a *app) details() string {
	var out strings.Builder
	out.WriteString("# A function is \"own\" if its own code is refused, \"calls\" if only what it calls or start-up code is, and \"yes\" if a page can use it.\n")
	for _, p := range a.packages {
		note := ""
		if p.layer {
			note = ", which reaches the browser with syscall/js"
		}
		count := map[string]int{}
		for _, f := range a.functions {
			if f.pkg == p {
				count[f.state()]++
			}
		}
		fmt.Fprintf(&out, "\n== %s%s: %d own, %d calls, %d yes\n", cmp.Or(p.folder, "."), note, count["own"], count["calls"], count["yes"])
		for _, r := range p.starts {
			if strings.HasPrefix(r.File, p.folder+"/") && !strings.HasSuffix(r.File, "/goweb_pages.go") && strings.Count(r.File, "/") == strings.Count(p.folder, "/")+1 {
				fmt.Fprintf(&out, "start  %s:%d  %s\n", r.File, r.Line, strings.TrimPrefix(r.Why, "page code can't use "))
			}
		}
		for _, f := range a.functions {
			if f.pkg != p {
				continue
			}
			fmt.Fprintf(&out, "%-5s  %s  %s:%d\n", f.state(), f.name, f.file, f.from)
			if f.detail != "" {
				fmt.Fprintf(&out, "         %s: %s\n", f.result, f.detail)
			}
			for _, r := range f.own {
				fmt.Fprintf(&out, "         %d: %s\n", r.Line, strings.TrimPrefix(r.Why, "page code can't use "))
			}
		}
	}
	return out.String()
}
