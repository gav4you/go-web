// Package note has what the packages of the page share.
package note

import "github.com/gav4you/go-web/platform/web"

// State is what the page shows.
type State struct{ Text string }

// Add shows one more line.
func (s *State) Add(b *web.Browser, line string) {
	s.Text += line + "|"
	b.SetText("out", s.Text)
}
