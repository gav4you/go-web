package emit

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// goweb has these functions for patterns that stand in the page's code, and the page has them for
// all others. They have to find the same.
func TestPatternsTwice(t *testing.T) {
	code := func(file, name string) string {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(regexp.MustCompile(`(?ms)^func `+name+`\(.*?^}$`).FindString(string(data)), "regexp.QuoteMeta", "QuoteMeta")
	}
	for _, name := range strings.Fields("ahead firstUnits unit letters") {
		if one := code("patterns.go", name); one == "" || one != code("library/regexp/compile.go", name) {
			t.Errorf("%s isn't the same in patterns.go and library/regexp/compile.go", name)
		}
	}
}
