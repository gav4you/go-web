// Package words has a function for everything that can happen.
package words

import "strings"

// A Kind says what a word is.
type Kind int

const (
	Plain Kind = iota
	Name
	Number
)

// A Word is a part of a text.
type Word struct {
	Text string
	Kind Kind
}

// A List has words in order.
type List struct {
	Words []Word
	first *Word
	seen  map[string]int
}

// Add puts a word at the end.
func (l *List) Add(w Word) int {
	if l.seen == nil {
		l.seen = map[string]int{}
	}
	l.seen[w.Text]++
	l.Words = append(l.Words, w)
	if l.first == nil && w.Kind != Plain {
		l.first = &l.Words[len(l.Words)-1]
	}
	return l.seen[w.Text]
}

// Count says how many words a text has.
func Count(s string) int {
	n := 0
	for _, w := range strings.Fields(s) {
		if len(w) > 1 {
			n++
		}
	}
	return n
}

// Share is a part of a whole, and Go's result for 0 of 0 isn't a number.
func Share(part, all float64) float64 { return part / all }

// Greeting gives the first n bytes of a text. In the middle of a character, a page has to stop.
func Greeting(n int) string {
	const all = "日本語 é"
	if n < 0 || n >= len(all) {
		return all
	}
	return all[:n]
}

// Size needs an interface, which page code can't use.
func Size(v any) int {
	if s, ok := v.(string); ok {
		return len(s)
	}
	return 0
}

// Before needs a function of the standard library that page code can't use.
func Before(s string) string {
	before, _, _ := strings.Cut(s, " ")
	return before
}

// Initial has nothing in it that is refused, but calls something that is.
func Initial(s string) string { return Before(s) + "." }

// Last is generic, which page code can't use.
func Last[T any](list []T) T { return list[len(list)-1] }
