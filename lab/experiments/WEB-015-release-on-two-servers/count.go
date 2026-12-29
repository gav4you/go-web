package main

import (
	"cmp"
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
	Opened, Sent string  // works, told or SILENT, for the page and for code that comes later
	Loads        int     // how often they loaded the page until it worked
	Presses      int     // and how often they pressed the button
}

// count makes a table of what the visitors saw. It also says what must not happen.
func count(visits []visit) (table, wrong string) {
	type key struct {
		part float64
		page string
	}
	groups := map[key][]visit{}
	for _, v := range visits {
		groups[key{v.Part, v.Page}] = append(groups[key{v.Part, v.Page}], v)
	}
	keys := make([]key, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b key) int { return cmp.Or(cmp.Compare(a.page, b.page), cmp.Compare(a.part, b.part)) })

	var b strings.Builder
	page := ""
	for _, k := range keys {
		if page != k.page {
			page = k.page
			fmt.Fprintf(&b, "%s\n  %-26s %9s   %-30s %s\n", map[string]string{"/": "With Go Web", "/hand": "\nBy hand"}[page], "On the new server", "Visitors", "Opening the page", "Code that comes later")
		}
		g := groups[k]
		of := func(get func(v visit) string) string {
			n := map[string]int{}
			for _, v := range g {
				n[get(v)]++
			}
			return fmt.Sprintf("%d told, %d SILENT", n["told"], n["SILENT"])
		}
		fmt.Fprintf(&b, "  %3.0f of 100 requests        %9d   %-30s %s\n", 100*k.part, len(g), of(func(v visit) string { return v.Opened }), of(func(v visit) string { return v.Sent }))
		for _, v := range g {
			switch {
			case k.page == "/" && (v.Opened == "SILENT" || v.Sent == "SILENT"):
				wrong = "a visitor of the page with Go Web isn't told that something is missing"
			case v.Loads >= 30 || v.Presses >= 30:
				wrong = "it doesn't work when somebody tries again"
			case k.part == 0 || k.part == 1:
				if v.Opened != "works" || v.Sent != "works" {
					wrong = "the page doesn't work when all requests go to one server"
				}
			}
		}
	}
	if !slices.ContainsFunc(visits, func(v visit) bool { return v.Page == "/hand" && v.Opened == "SILENT" }) {
		wrong = "the page by hand never fails, so this test finds nothing"
	}
	return b.String(), wrong
}

var told = regexp.MustCompile(`(\d+) told`)

// compare returns an error if clearly more visitors are told now than in the recorded table. A browser can ask for a
// file once more or once less than before, so a few more or fewer mean nothing.
func compare(recorded, now string) error {
	sum := func(s string) (n int) {
		for _, m := range told.FindAllStringSubmatch(s, -1) {
			x, _ := strconv.Atoi(m[1])
			n += x
		}
		return n
	}
	switch before, after := sum(recorded), sum(now); {
	case after > before+before/10:
		return fmt.Errorf("a part was missing %d times, and %d times in result.txt", after, before)
	case after < before-before/10:
		fmt.Printf("A part was missing %d times, and %d times in result.txt. Write the new result with -update.\n", after, before)
	default:
		fmt.Printf("A part was missing %d times, and %d times in result.txt. That is about the same.\n", after, before)
	}
	return nil
}
