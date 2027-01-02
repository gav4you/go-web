//go:build js

package web

// Browser is what page code gets. browser.go has the same for native Go.
type Browser struct {
	effects []Effect
}

// Do adds a request. Adapter packages use it to offer new operations.
func (b *Browser) Do(e Effect) { b.effects = append(b.effects, e) }

// Take returns the collected requests and forgets them.
func (b *Browser) Take() []Effect {
	list := b.effects
	b.effects = nil
	return list
}
