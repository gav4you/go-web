package main

import (
	_ "embed"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	// A small program for each feature of Go's specification.
	//go:embed language.txt
	language string
	//go:embed declarations.txt
	declarations string
	// A call of each of the standard functions that most of the 64 modules call.
	//go:embed library.txt
	library string
)

// helpers shows results as one text, with nothing that a page can't use.
const helpers = `
var GoWebOut string

func say(parts ...string) { GoWebOut += strings.Join(parts, " ") + "\n" }

func whole(n int) string { return strconv.Itoa(n) }

func truth(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

type number struct{ X float64 }

func decimal(x float64) string {
	b, err := json.Marshal(number{x})
	if err != nil {
		return "not a number"
	}
	return string(b)
}
`

// The packages that the programs use, by the name that they have there.
var packages = map[string]string{
	"big": "math/big", "bits": "math/bits", "bytes": "bytes", "errors": "errors", "fmt": "fmt", "image": "image", "io": "io",
	"json": "encoding/json", "math": "math", "old": "example.test/old", "rand": "math/rand", "regexp": "regexp", "slices": "slices", "sort": "sort",
	"str": "strings", "strconv": "strconv", "strings": "strings", "sync": "sync", "time": "time", "top": "example.test/top",
	"unicode": "unicode", "unsafe": "unsafe", "url": "net/url", "utf8": "unicode/utf8",
}

var selector = regexp.MustCompile(`\b([a-z][a-z0-9]*)\.[A-Z]`)

// cases reads a list of small programs. Before each there is a line "== group | name". If the name is
// that of a function, such as "crypto/rand.Read", the program uses that package.
func cases(list string) []*test {
	var tests []*test
	for _, part := range strings.Split("\n"+plain(list), "\n== ")[1:] {
		head, body, _ := strings.Cut(part, "\n")
		group, name, _ := strings.Cut(head, " | ")
		imports := map[string]string{"strings": "strings", "strconv": "strconv", "json": "encoding/json"}
		for _, found := range selector.FindAllStringSubmatch(body, -1) {
			if path := packages[found[1]]; path != "" { // otherwise it's a variable
				imports[found[1]] = path
			}
		}
		if i := strings.LastIndex(name, "."); i > 0 && !strings.Contains(name, " ") {
			imports[path.Base(name[:i])] = name[:i]
		}
		var code strings.Builder
		code.WriteString("package prog\n\nimport (\n")
		for _, name := range slices.Sorted(maps.Keys(imports)) {
			fmt.Fprintf(&code, "\t%s %q\n", name, imports[name])
		}
		fmt.Fprintf(&code, ")\n%s\nfunc GoWebRun() {\n%s\n}\n", helpers, body)
		tests = append(tests, &test{group: group, name: name, code: code.String()})
	}
	return tests
}
