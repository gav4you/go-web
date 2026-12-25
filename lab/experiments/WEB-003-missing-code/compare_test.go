package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	text, err := os.ReadFile("result.txt")
	if err != nil {
		t.Fatal(err)
	}
	recorded := string(text)
	const what = "The code that opens the page, gets an error (500)"
	line := func(said string) string { return "  gets an error (500)                      " + said }
	at := func(said string) string { return strings.Replace(recorded, line("it says so"), line(said), 1) }
	for _, test := range []struct {
		now           string
		worse, better []string
	}{
		{now: recorded},
		{now: strings.ReplaceAll(recorded, "\n", "\r\n")},
		{now: strings.Replace(recorded, "~ Chrome 159", "~ Chrome 160", 1)},
		{now: at("it works"), better: []string{what}},
		{now: at("SILENT"), worse: []string{what}},
		{now: at("the browser shows nothing of it"), worse: []string{what}},
		{now: at("it says so after 9 seconds"), worse: []string{what}},
		{now: at("it says so, and doesn't work when somebody tries it again"), worse: []string{what}},
		{now: strings.Replace(recorded, line("it says so")+"\n", "", 1), worse: []string{what}},
	} {
		if worse, better := compare(recorded, test.now); !reflect.DeepEqual(worse, test.worse) || !reflect.DeepEqual(better, test.better) {
			t.Errorf("worse %q, better %q, want %q and %q", worse, better, test.worse, test.better)
		}
	}
}
