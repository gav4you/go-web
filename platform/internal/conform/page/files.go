package page

import (
	_ "embed"
	"strings"

	"github.com/gav4you/go-web/platform/internal/conform"
	"github.com/gav4you/go-web/platform/web"
)

//go:embed files.txt
var notice string

//go:embed "files.txt"

var raw []byte

// files uses the text of a file that is part of the program.
func files(s *conform.State, b *web.Browser, e web.Event) {
	s.Text(notice, notice[3:11], strings.ToUpper(notice))
	s.Int(len(notice), len(raw), strings.Index(notice, "\n"))
	for i, c := range raw {
		s.Bool(c == notice[i])
	}
	raw[3]++
	s.Text(string(raw[3:11]))
	notice = strings.TrimSpace(notice[3:])
	s.Text(notice)
}
