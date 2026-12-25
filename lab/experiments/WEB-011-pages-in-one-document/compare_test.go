package main

import (
	"slices"
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	const recorded = `Does a visitor see the same as when the browser loads each page?

  same    yes
  told    no, and the page says that it stopped
  SILENT  no, and nobody is told

                                    Turbo   HTMX,   HTMX,   HTMX,
                                            head    body    part
back and forward                    same    told    told    same
an address, for code that is new    SILENT  same    same    same
random way 2                        told    same    same    same

1 random ways, of them the same     0       1       1       1

~ The steps up to the first look that is different, and what is different there
~   back and forward: HTMX, with its extension for the head; HTMX, all in the body
~     open plain, go shop, back
~     told: true instead of false
~ Chrome 159
`
	for _, c := range []struct {
		from, to      string
		worse, better []string
	}{
		{"\n", "\r\n", nil, nil},
		{"Chrome 159", "Chrome 160", nil, nil},
		{"same    told    told    same", "same    SILENT  same    told",
			[]string{"back and forward, HTMX with its extension for the head: SILENT instead of told", "back and forward, HTMX with only the main part: told instead of same"},
			[]string{"back and forward, HTMX with all in the body: same instead of told"}},
		{"SILENT  same    same    same", "told    same    same    same", nil, []string{"an address, for code that is new, Turbo: told instead of SILENT"}},
		{"random way 2                        told ", "random way 2                        SILENT ", []string{"random way 2, Turbo: SILENT instead of told"}, nil},
		{"random way 2 ", "random way 3 ", nil, nil}, // another one can be worse, and nobody knows
		{"~     told: true", "~     same same same same", nil, nil},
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
