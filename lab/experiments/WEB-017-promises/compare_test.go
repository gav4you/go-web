package main

import (
	"slices"
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	const recorded = `Forms
  kept     with Native, and its code is there: the page gets it
  kept     a form that the page doesn't have

Code that comes later
  BROKEN   the attempt after a slow one starts anew
             starts, slow, read 3, instead of: starts, read 3

2 of 3 promises are kept.
~ Chrome 159
`
	for _, c := range []struct {
		from, to      string
		worse, better []string
	}{
		{"\n", "\r\n", nil, nil},
		{"starts, slow, read 3, instead", "nothing, instead", nil, nil},
		{"Chrome 159", "Chrome 160", nil, nil},
		{"kept     a form that", "BROKEN   a form that", []string{"a form that the page doesn't have"}, nil},
		{"BROKEN ", "kept   ", nil, []string{"the attempt after a slow one starts anew"}},
		{"kept     a form that the page doesn't have\n", "\n", []string{"a form that the page doesn't have, which isn't tried any more"}, nil},
		{"\n\nCode", "\n  kept     a new one\n\nCode", nil, []string{"a new one"}},
		{"\n\nCode", "\n  BROKEN   a new one\n\nCode", nil, nil}, // everybody sees it, and it was never better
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
