package main

import (
	"fmt"
	"strings"
)

// changes are the columns of chrome.txt and firefox.txt.
var changes = []string{"smaller HTML", "smaller JavaScript", "scripts from another address", "a bar and scripts of somebody else", "Rocket Loader"}

// compare says which results are worse than in the recorded table, and which are better.
func compare(recorded, now string, columns []string) (worse, better []string) {
	// table gives the results of each row, and the names in their order.
	table := func(text string) (map[string][]string, []string) {
		all, names := map[string][]string{}, []string{}
	lines:
		for line := range strings.Lines(text) {
			words := strings.Fields(line)
			if strings.HasPrefix(line, "~") || len(words) <= len(columns) {
				continue
			}
			results := words[len(words)-len(columns):]
			for _, result := range results {
				if bad(result) < 0 {
					continue lines
				}
			}
			name := strings.Join(words[:len(words)-len(columns)], " ")
			all[name] = results
			names = append(names, name)
		}
		return all, names
	}
	old, names := table(recorded)
	current, _ := table(now)
	for _, name := range names {
		for i, result := range current[name] {
			what := fmt.Sprintf("%s, %s: %s instead of %s", name, columns[i], result, old[name][i])
			switch before := bad(old[name][i]); {
			case bad(result) > before:
				worse = append(worse, what)
			case bad(result) < before:
				better = append(better, what)
			}
		}
	}
	return worse, better
}

// bad says how bad a result is, or -1 if it isn't one.
func bad(result string) int {
	switch result {
	case "same":
		return 0
	case "told":
		return 1
	case "SILENT":
		return 2
	}
	return -1
}
