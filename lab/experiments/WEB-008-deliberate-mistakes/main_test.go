package main

import (
	"os"
	"strings"
	"testing"
)

// Each mistake that no test notices has its reason in why.txt, and nothing else is there.
func TestReasons(t *testing.T) {
	read := func(file string) []string {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	}
	reasons := map[string]int{}
	for _, l := range read("why.txt") {
		if what, ok := strings.CutPrefix(l, "  "); ok {
			reasons[what]++
		}
	}
	for _, l := range read("result.txt") {
		if m := line.FindStringSubmatch(l); m != nil && strings.TrimSpace(m[1]) == nothing {
			what := m[2] + ": " + m[4]
			if reasons[what] != 1 {
				t.Errorf("why.txt has %d reasons for %s", reasons[what], what)
			}
			delete(reasons, what)
		}
	}
	for what := range reasons {
		t.Errorf("why.txt has a reason for %s, which a test notices or which isn't in result.txt", what)
	}
}

func TestMerge(t *testing.T) {
	const recorded = "NOTHING                 web.js 5: if ([a -> true]) b();\n" +
		"order                   web.js 9: c([1 -> 2]);\n" +
		"keys                    first.js 2: d([1 -> 2]);\n"
	now := []string{
		"WEB-017                 web.js 7: if ([a -> true]) b();", // the same one, two lines further down
		"NOTHING                 start.js 1: e([1 -> 2]);",
	}
	const want = "WEB-017                 web.js 7: if ([a -> true]) b();\n" +
		"order                   web.js 9: c([1 -> 2]);\n" +
		"NOTHING                 start.js 1: e([1 -> 2]);\n" +
		"keys                    first.js 2: d([1 -> 2]);\n"
	if got := merge(recorded, now); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
