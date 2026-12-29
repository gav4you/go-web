package main

import (
	"slices"
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	const recorded = `Does a page still do the same when Firefox has this extension?

  same    yes
  told    no, and the page says that it stopped or that a part is missing
  SILENT  no, and nobody is told

Keeps the same 1.0            same
No scripts here 2.1           told
Is told 3                     SILENT

~ What is different
~   Is told 3, when the visitor has opened
~     tip: "" instead of same
~ Firefox 162
`
	for _, c := range []struct {
		from, to      string
		worse, better []string
	}{
		{"\n", "\r\n", nil, nil},
		{"Firefox 162", "Firefox 163", nil, nil},
		{"1.0            same", "1.0            told", []string{"Keeps the same 1.0, with it: told instead of same"}, nil},
		{"3                     SILENT", "3                     same", nil, []string{"Is told 3, with it: same instead of SILENT"}},
		{"here 2.1           told", "here 2.1           SILENT", []string{"No scripts here 2.1, with it: SILENT instead of told"}, nil},
		{"here 2.1", "here 2.2", nil, nil}, // another version can be worse, and nobody knows
		{"~     tip", "~ Keeps the same 1.0   told", nil, nil},
	} {
		now := strings.ReplaceAll(recorded, c.from, c.to)
		if now == recorded {
			t.Fatalf("%q isn't there", c.from)
		}
		worse, better := compare(recorded, now, []string{"with it"})
		if !slices.Equal(worse, c.worse) || !slices.Equal(better, c.better) {
			t.Errorf("with %q instead of %q: worse %q, better %q", c.to, c.from, worse, better)
		}
	}
}
