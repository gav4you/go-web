// Package kit has what the pages of package waits share with their code that comes later.
package kit

import (
	"strings"
	"sync"
	"time"

	"github.com/gav4you/go-web/platform/web"
)

// State is what these pages keep. Its channels are made when a page opens.
type State struct {
	Log     []string
	Count   int
	Answers chan bool
	Asks    chan Ask
	Replies map[string]chan string
	Stop    chan struct{}
	Timer   *time.Timer
	Lock    sync.Mutex
}

// Ask is a word for the goroutine that counts words, which sends its answer to Reply.
type Ask struct {
	Word  string
	Reply chan int
}

func Say(s *State, b *web.Browser, words ...string) {
	s.Log = append(s.Log, strings.Join(words, " "))
	b.SetText("out", strings.Join(s.Log, "|"))
}

// Turns lets all others go on that can, twice.
func Turns() {
	for range 2 {
		c := make(chan bool)
		go close(c)
		<-c
	}
}
