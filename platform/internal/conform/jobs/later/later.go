// Package later has an action and a job of a page in package jobs.
package later

import (
	"strconv"

	"github.com/gav4you/go-web/platform/internal/conform/jobs/kit"
	"github.com/gav4you/go-web/platform/internal/conform/parts"
	"github.com/gav4you/go-web/platform/web"
)

// begun counts how often this package starts: once in the page, and once in each program of a
// job.
var begun int

func init() { begun++ }

func Result(s *parts.State, b *web.Browser, e web.Event) {
	kit.Event(s, b, e)
	b.SetAttr("out", "title", "later")
}

// Slow answers with its input, after some work.
func Slow(input string, tell func(string)) (string, error) {
	n, err := strconv.Atoi(input)
	if err != nil {
		return "", err
	}
	for i := range 3 {
		tell(input + "." + strconv.Itoa(i))
	}
	sum := 0
	for i := range 1_000_000 {
		sum += i % n
	}
	return input + " " + strconv.Itoa(sum) + " " + strconv.Itoa(begun), nil
}
