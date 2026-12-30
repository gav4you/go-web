package build

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/gav4you/go-web/platform/internal/sourcemap"
)

// secret finds the password in an address such as postgres://user:password@host,
// and private keys. No page needs either.
var secret = regexp.MustCompile(`[a-z][a-z0-9+.-]*://[^\s/:@"'` + "`" + `]*:[^\s/:@"'` + "`" + `]+@|-----BEGIN [A-Z ]*PRIVATE KEY-----`)

// Secrets returns the lines of Go that bring a password or a private key into the
// code of a page, where every visitor can read it.
func Secrets(pages []Page) []string {
	var places []string
	for _, p := range pages {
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
