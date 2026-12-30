package emit

import (
	"fmt"
	"strings"
	"testing"
)

// A format that ends with a line's end isn't enough: in "100%\n" this end is a verb, and Go
// names values that are too many behind it.
func TestEndsLine(t *testing.T) {
	parts := []string{"", "a", "%d", "%%", "%", "% ", "%+", "%[1]d", "%[3]d", "%[x]d", "%*d", "%-5.2f", "%.*f", "%[2]*[1]d", "%!", "é", "\n"}
	values := []any{1, 2, 3, 4}
	whole := 0
	for _, a := range parts {
		for _, b := range parts {
			for _, c := range parts {
				for n := range len(values) + 1 {
					format := a + b + c + "\n"
					if !endsLine(format, n) {
						continue
					}
					whole++
					if text := fmt.Sprintf(format, values[:n]...); !strings.HasSuffix(text, "\n") {
						t.Errorf("Printf(%q) with %d values prints %q", format, n, text)
					}
				}
			}
		}
	}
	if whole < 1000 {
		t.Errorf("only %d of the formats end a line", whole)
	}
}
