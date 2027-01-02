// Package later has actions of a page in package waits, and a job. Their code comes when
// somebody needs it.
package later

import (
	"strconv"
	"sync"
	"time"

	"github.com/gav4you/go-web/platform/internal/conform/waits/kit"
	"github.com/gav4you/go-web/platform/web"
)

var (
	lock  sync.Mutex
	asked int
)

// Ask waits for an answer, which another action of the page gives, or one in this package.
func Ask(s *kit.State, b *web.Browser, e web.Event) {
	lock.Lock()
	defer lock.Unlock()
	asked++
	n := strconv.Itoa(asked)
	kit.Say(s, b, "question", n)
	if yes := <-s.Answers; yes {
		kit.Say(s, b, "yes to", n)
	} else {
		kit.Say(s, b, "no to", n)
	}
	time.Sleep(time.Millisecond)
	kit.Say(s, b, "end of", n)
}

func No(s *kit.State, b *web.Browser, e web.Event) {
	s.Answers <- false
	kit.Say(s, b, "said no")
}

// Add adds what several goroutines have calculated.
func Add(input string, tell func(string)) (string, error) {
	n, err := strconv.Atoi(input)
	sums := make(chan int)
	for i := range n {
		go func() {
			sum := 0
			for k := range 100_000 {
				sum += k % (i + 2)
			}
			sums <- sum
		}()
	}
	all := 0
	for range n {
		all += <-sums
	}
	return strconv.Itoa(all), err
}
