package build

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/sourcemap"
)

// secret finds the password in an address such as postgres://user:password@host,
// and private keys. No page needs either.
var secret = regexp.MustCompile(`[a-z][a-z0-9+.-]*://[^\s/:@"'` + "`" + `]*:[^\s/:@"'` + "`" + `]+@|-----BEGIN [A-Z ]*PRIVATE KEY-----`)

// Secrets returns the lines of Go that bring a password or a private key into the
// code of a page, where every visitor can read it. Besides what looks like one, that
// is a text whose name says so, such as the field Password of a struct.
func Secrets(pages []Page) []string {
	var places []string
	for _, p := range pages {
		if p.From != nil {
			for _, s := range p.From.Secrets() {
				if slices.ContainsFunc(p.Code.Modules, func(m *emit.Module) bool { return holds(m.Code, s.Text) }) {
					places = append(places, s.Place)
				}
			}
		}
		for _, m := range p.Code.Modules {
			lines, err := sourcemap.Decode(m.Map)
			if err != nil {
				continue
			}
			row := 0
			for line := range strings.Lines(m.Code) {
				for _, at := range secret.FindAllStringIndex(line, -1) {
					from := lines.Find(row, len(utf16.Encode([]rune(line[:at[0]]))))
					places = append(places, fmt.Sprintf("%s:%d", from.File, from.Line))
				}
				row++
			}
		}
	}
	slices.Sort(places)
	return slices.Compact(places)
}

// holds says whether JavaScript has a text that begins and ends with this one.
func holds(code, text string) bool {
	quoted, err := json.Marshal(text)
	return err == nil && strings.Contains(code, string(quoted))
}
