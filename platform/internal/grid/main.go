// Command grid tries every operation that page code can use, each with the
// values that are most likely to go wrong, in native Go and in a browser.
//
//	grid DIR
//
// writes a page to DIR that runs all cases and compares them with what native Go
// gave. When it is done, it leaves what it found in globalThis.grid.
//
// Run it in the directory of this module. The functions of the page are written
// to out/_grid first, which is not one of the module's packages because of its
// name.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/emit"
)

const module = "github.com/gav4you/Golang-Development-Project/go-web-platform/platform"

//go:embed grid.js
var driver string

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "run grid DIR")
		os.Exit(2)
	}
	if err := write(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "grid:", err)
		os.Exit(1)
	}
}

func write(dir string) error {
	list()
	source := filepath.Join("out", "_grid")
	for _, d := range []string{source, dir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(source, "main.go"), []byte(program()), 0o644); err != nil {
		return err
	}
	// Both sides work at the same time.
	native := make(chan error)
	go func() { native <- run(source, filepath.Join(dir, "go.json")) }()
	prog, err := emit.Load(".", "./out/_grid")
	if err != nil {
		return err
	}
	page, err := prog.Page(module+"/out/_grid", "Page", emit.Options{Browser: driver})
	if err != nil {
		return err
	}
	for name, text := range map[string]string{
		"page.js":    page.Modules[0].Code,
		"index.html": "<!doctype html>\n<html lang=\"en\">\n<meta charset=\"utf-8\">\n<title>Every operation</title>\n<link rel=\"icon\" href=\"data:,\">\n<script type=\"module\" src=\"page.js\"></script>\n</html>\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	return <-native
}

// run compiles the page as ordinary Go and keeps what it prints.
func run(source, to string) error {
	program := filepath.Join(source, "native.exe")
	if text, err := exec.Command("go", "build", "-gcflags=-N -l", "-o", program, "./"+filepath.ToSlash(source)).CombinedOutput(); err != nil {
		return fmt.Errorf("%w\n%s", err, text)
	}
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	defer out.Close()
	cmd := exec.Command(program)
	cmd.Stdout, cmd.Stderr = out, os.Stderr
	return cmd.Run()
}

// program writes the page as Go code.
func program() string {
	slices.SortFunc(fns, func(a, b fn) int { return strings.Compare(a.name, b.name) })
	var cases, actions, code strings.Builder
	for _, f := range fns {
		name, sizes, picks := "do_"+f.name, []string{}, ""
		for i := 0; i < len(f.over); i += 2 {
			v, from := f.over[i], f.over[i+1]
			size, pick := from, "n%"+from
			if from[0] > '9' {
				size = "len(" + from + ")"
				pick = from + "[n%" + size + "]"
			}
			sizes = append(sizes, size)
			picks += fmt.Sprintf("%s := %s\nn /= %s\n", v, pick, size)
		}
		fmt.Fprintf(&cases, "%q: %s,\n", f.name, strings.Join(sizes, "*"))
		fmt.Fprintf(&actions, "{Name: %q, Do: %s},\n", f.name, name)
		fmt.Fprintf(&code, "\nfunc %s(s *State, _ *web.Browser, e web.Event) {\nn := e.Num\n%s%s\n}\n", name, picks, f.body)
	}
	return `package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"` + module + `/internal/grid/native"
	. "` + module + `/internal/grid/values"
	"` + module + `/web"
)

func main() {
	if err := native.Run(Page, cases, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func open(s *State, b *web.Browser, start web.Start) {}

// Page has an action for each function.
var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
` + actions.String() + `}}

var cases = map[string]int{
` + cases.String() + `}
` + code.String()
}
