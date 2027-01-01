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
	const what = "In the list of actions, two actions have the same name"
	line := func(said string) string {
		return "  two actions have the same name                            " + said + "\n"
	}
	at := func(said string) string { return strings.Replace(recorded, line("goweb build"), said, 1) }
	for _, test := range []struct {
		now           string
		worse, better []string
	}{
		{now: recorded},
		{now: strings.ReplaceAll(recorded, "\n", "\r\n")},
		{now: strings.Replace(recorded, "~ Chrome 1", "~ Chrome 2", 1)},
		{now: at(line("the console"))},
		{now: at(line("goweb build, but not what it is")), worse: []string{what}},
		{now: at(line("NOBODY, and the page stops")), worse: []string{what}},
		{now: at(""), worse: []string{what}},
	} {
		if worse, better := compare(recorded, test.now); !reflect.DeepEqual(worse, test.worse) || !reflect.DeepEqual(better, test.better) {
			t.Errorf("worse %q, better %q, want %q and %q", worse, better, test.worse, test.better)
		}
		if _, better := compare(test.now, recorded); !reflect.DeepEqual(better, test.worse) {
			t.Errorf("the other way round, better %q, want %q", better, test.worse)
		}
	}
	if recorded == at("") {
		t.Error("the line with the mistake isn't in result.txt")
	}
}
