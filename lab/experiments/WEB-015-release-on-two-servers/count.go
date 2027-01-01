package main

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// visit is what one visitor saw.
type visit struct {
	Part         float64 // of the requests that go to the new server
	Page         string  // "/" is the page with Go Web, and "/hand" the same one by hand
	Behind       string  // after the release, what nginx remembers of an address: all, or the part before the ?
	Opened, Sent string  // works, told or SILENT, for the page and for code that comes later
	Loads        int     // how often they loaded the page until it worked
	Presses      int     // and how often they pressed the button
}

// tables says how the visitors are counted: row has the row in which a visitor counts, if they are in the table.
var tables = []struct {
	title, column string
	row           func(v visit) string
}{
	{"With Go Web", "On the new server", during("/")},
	{"By hand", "On the new server", during("/hand")},
	{"After the release, behind nginx", "It remembers", func(v visit) string {
		switch {
		case v.Behind == "":
			return ""
		case v.Page == "/hand":
			return "by hand"
		}
		return map[string]string{"all": "whole addresses", "path": "addresses without the ?"}[v.Behind]
	}},
}

func during(page string) func(v visit) string {
	return func(v visit) string {
		if v.Behind != "" || v.Page != page {
			return ""
		}
		return fmt.Sprintf("%3.0f of 100 requests", 100*v.Part)
	}
}

// count makes tables of what the visitors saw. It also says what must not happen.
func count(visits []visit) (text, wrong string) {
	var b strings.Builder
	for i, t := range tables {
		var rows []string
		groups := map[string][]visit{}
		for _, v := range visits {
			if row := t.row(v); row != "" {
				if groups[row] == nil {
					rows = append(rows, row)
				}
				groups[row] = append(groups[row], v)
			}
		}
		if len(rows) == 0 {
			continue
		}
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "%s\n  %-26s %9s   %-30s %s\n", t.title, t.column, "Visitors", "Opening the page", "Code that comes later")
		for _, row := range rows {
			of := func(get func(v visit) string) string {
				n := map[string]int{}
				for _, v := range groups[row] {
					n[get(v)]++
				}
				if n[""] == len(groups[row]) {
					return "nobody gets there"
				}
				return fmt.Sprintf("%d told, %d SILENT", n["told"], n["SILENT"])
			}
			fmt.Fprintf(&b, "  %-26s %9d   %-30s %s\n", row, len(groups[row]), of(func(v visit) string { return v.Opened }), of(func(v visit) string { return v.Sent }))
		}
	}
	for _, v := range visits {
		switch {
		case v.Page == "/" && (v.Opened == "SILENT" || v.Sent == "SILENT"):
			wrong = "a visitor of the page with Go Web isn't told that something is missing"
		case v.Loads >= 30 || v.Presses >= 30:
			wrong = "it doesn't work when somebody tries again"
		case v.Behind == "" && (v.Part == 0 || v.Part == 1) && (v.Opened != "works" || v.Sent != "works"):
			wrong = "the page doesn't work when all requests go to one server"
		}
	}
	// The pages by hand have to fail. Otherwise this test finds nothing.
	for _, behind := range []string{"", "all"} {
		byHand := func(v visit) bool { return v.Page == "/hand" && v.Behind == behind }
		fails := func(v visit) bool { return byHand(v) && v.Opened == "SILENT" }
		if (behind == "" || slices.ContainsFunc(visits, byHand)) && !slices.ContainsFunc(visits, fails) {
			wrong = "the page by hand never fails, so this test finds nothing"
			if behind != "" {
				wrong = "the page by hand never fails behind nginx, so this test finds nothing there"
			}
		}
	}
	return b.String(), wrong
}

var told = regexp.MustCompile(`(\d+) told`)

// compare returns an error if clearly more visitors are told now than in one of the recorded tables. A browser can
// ask for a file once more or once less than before, so a few more or fewer mean nothing.
func compare(recorded, now string) error {
	sums := func(text string) map[string]int {
		all := map[string]int{}
		for table := range strings.SplitSeq(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n") {
			title, rows, _ := strings.Cut(table, "\n")
			all[title] = 0
			for _, m := range told.FindAllStringSubmatch(rows, -1) {
				n, _ := strconv.Atoi(m[1])
				all[title] += n
			}
		}
		return all
	}
	var worse []error
	was, is := sums(recorded), sums(now)
	for _, t := range tables {
		before := was[t.title]
		after, asked := is[t.title]
		switch {
		case !asked:
			fmt.Printf("%s: nobody was asked.\n", t.title)
		case after > before+before/10:
			worse = append(worse, fmt.Errorf("%s: a part was missing %d times, and %d times in result.txt", t.title, after, before))
		case after < before-before/10:
			fmt.Printf("%s: a part was missing %d times, and %d times in result.txt. Write the new result with -update.\n", t.title, after, before)
		default:
			fmt.Printf("%s: a part was missing %d times, and %d times in result.txt. That is about the same.\n", t.title, after, before)
		}
	}
	return errors.Join(worse...)
}
