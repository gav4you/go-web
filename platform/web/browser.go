//go:build !js

package web

import "sync"

// Browser collects what page code asks for. Requests are carried out in order,
// after the function returns, or when it waits for something.
//
// Several goroutines can use the same Browser.
type Browser struct {
	mu      sync.Mutex // page code runs one goroutine at a time, but a test can run several
	effects []Effect
}

// Do adds a request. Adapter packages use it to offer new operations.
func (b *Browser) Do(e Effect) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.effects = append(b.effects, e)
}

// Take returns the collected requests and forgets them.
func (b *Browser) Take() []Effect {
	b.mu.Lock()
	defer b.mu.Unlock()
	list := b.effects
	b.effects = nil
	return list
}
