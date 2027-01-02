package values

import (
	"crypto/rand"
	"io"
	"strings"
)

// Secrets asks for numbers that nobody can guess.
func Secrets(s *State) {
	text, other := rand.Text(), rand.Text()
	s.Show(len(text), strings.Trim(text, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"), text == other)
	b := make([]byte, 70000) // more than a browser gives at once
	n, err := rand.Read(b)
	s.Show(n, err)
	n, err = rand.Reader.Read(b[1000:2000])
	s.Show(n, err)
	n, err = io.ReadFull(rand.Reader, b[:10])
	s.Show(n, err)
	n, err = rand.Read(nil)
	s.Show(n, err)
	var seen [256]int
	for _, x := range b {
		seen[x]++
	}
	usual := true
	for _, n := range seen {
		usual = usual && n > 100 && n < 500
	}
	s.B(usual)
}
