package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	const recorded = `2 small programs and a page with a form, next to each library
  jQuery 3.7.1                        nothing goes wrong
  MooTools 1.4.5, with its old names
    nobody is told: a new list; a table
    the visitor is told: counting

3 ordinary pages and test apps that work alone, next to each library
  jQuery 3.7.1                        nothing goes wrong
  MooTools 1.4.5, with its old names
    nobody is told: after Back
    the same page made by hand fails, too: a clock

These pages call 2 of the browser's functions. When another script has replaced one by a function that does nothing
  nobody is told for 1: Array.isArray
  the visitor is told for 1: Array.from

~ Chrome 159
`
	const small, pages = "small programs and a page with a form, ", "ordinary pages and test apps that work alone, "
	const jquery, mootools = "jQuery 3.7.1, ", "MooTools 1.4.5, with its old names, "
	for _, c := range []struct {
		from, to      string
		worse, better []string
	}{
		{"\n", "\r\n", nil, nil},
		{"Chrome 159", "Chrome 160", nil, nil},
		{"  jQuery 3.7.1                        nothing goes wrong\n  MooTools 1.4.5, with its old names\n    nobody is told: after", "  jQuery 3.7.1\n    the visitor is told: a list; a form\n  MooTools 1.4.5, with its old names\n    nobody is told: after", []string{jquery + pages + "a list", jquery + pages + "a form"}, nil},
		{"    nobody is told: a new list; a table\n    the visitor is told: counting\n", "    nobody is told: a new list; counting\n    the visitor is told: a table\n", []string{mootools + small + "counting"}, []string{mootools + small + "a table"}},
		{"    nobody is told: after Back\n", "", nil, []string{mootools + pages + "after Back"}},
		{"fails, too: a clock", "fails, too: a clock; a menu", nil, nil},
		{"is told for 1: Array.isArray", "is told for 2: Array.isArray, Array.of", nil, nil},
	} {
		now := strings.ReplaceAll(recorded, c.from, c.to)
		if now == recorded {
			t.Fatalf("%q isn't there", c.from)
		}
		worse, better := compare(recorded, now)
		if !slices.Equal(worse, c.worse) || !slices.Equal(better, c.better) {
			t.Errorf("with %q instead of %q: worse %q, better %q", c.to, c.from, worse, better)
		}
	}
}

func TestScenarios(t *testing.T) {
	got := scenarios(`
What a visitor does
  works    a letter as a shortcut
  fails    two fields
             nothing is shown (NOBODY says that something is wrong)
  fails    a list
             it is empty (the page says that something is wrong)
  ?        a file
             made by hand: nothing, instead of 2
  refused  a price
             page code can't use strconv.ParseFloat

1 work, 2 fail, 1 are refused when they are built. All of them work when they are made by hand.

Well-known test apps, made with Go Web
  7GUIs, list of names: 2 of 5 right
             create: "" instead of "Ada"
`)
	want := map[string]string{"a letter as a shortcut": "works", "two fields": "fails", "a list": told, "a file": "by hand", "7GUIs, list of names": "2 of 5 right"}
	if !maps.Equal(got, want) {
		t.Errorf("%q instead of %q", got, want)
	}
}
