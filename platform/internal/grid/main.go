// Command grid tries every operation that page code can use, each with the
// values that are most likely to go wrong, in native Go and in a browser.
//
//	grid DIR [PAGE...]
//
// writes a page to DIR that runs all cases and compares them with what native Go
// gave. When it is done, it leaves what it found in globalThis.grid. A second page,
// in the directory interfaces, does the same for values in interfaces, and a third
// one, in printing, for what package fmt prints and what package strconv writes and reads.
// With GRID_FULL=1 in the environment the third one says which lines of a long text
// differ. The fourth one, in generic, has the operations of the first one once more, in
// generic functions, and what else can depend on the types that such a function is used
// with. The fifth one, in loops, has loops inside of each other, most of them over
// functions, and every way to leave them. The sixth one, in pointers, has pointers to every
// kind of value in every place. The seventh one, in packages, asks everything that Go's own
// packages have for page code. And the eighth one, in ends, has functions with deferred calls,
// the ways to leave them and to go on after a panic.
//
// Run it in the directory of this module. The functions of the pages are written
// to out/_grid, out/_interfaces and so on first, which are none of the module's packages
// because of their names.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/gav4you/go-web/platform/emit"
)

const module = "github.com/gav4you/go-web/platform"

//go:embed grid.js
var driver string

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "run grid DIR [PAGE...], where PAGE is grid, interfaces, printing, generic, loops, pointers, packages or ends")
		os.Exit(2)
	}
	// All pages work at the same time.
	done := make(chan error)
	pages := []page{{"", "_grid", list}, {"interfaces", "_interfaces", listAny}, {"printing", "_printing", listPrint}, {"generic", "_generic", listGeneric}, {"loops", "_loops", listLoops}, {"pointers", "_pointers", listPointers}, {"packages", "_packages", listPackages}, {"ends", "_ends", listEnds}}
	if only := os.Args[2:]; len(only) > 0 {
		pages = slices.DeleteFunc(pages, func(p page) bool { return !slices.Contains(only, p.name[1:]) })
	}
	for _, p := range pages {
		fns = nil
		p.list()
		code := program()
		go func() { done <- write(filepath.Join(os.Args[1], p.dir), p.name, code) }()
	}
	var err error
	for range pages {
		err = errors.Join(err, <-done)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "grid:", err)
		os.Exit(1)
	}
}

// page is one of the pages: the directory for it, its package and what lists its functions.
type page struct {
	dir, name string
	list      func()
}

func write(dir, name, code string) error {
	source := filepath.Join("out", name)
	for _, d := range []string{source, dir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(source, "main.go"), []byte(code), 0o644); err != nil {
		return err
	}
	// Both sides work at the same time.
	native := make(chan error)
	go func() { native <- run(source, filepath.Join(dir, "go.json")) }()
	prog, err := emit.Load(".", "./out/"+name)
	if err != nil {
		return err
	}
	page, err := prog.Page(module+"/out/"+name, "Page", emit.Options{Browser: driver, Trace: true})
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

// compilers lets two programs be compiled at the same time. One can take 2.5 GB of memory.
var compilers = make(chan bool, 2)

// run compiles the page as ordinary Go and keeps what it prints.
func run(source, to string) error {
	program := filepath.Join(source, "native.exe")
	compilers <- true
	text, err := exec.Command("go", "build", "-gcflags=-N -l", "-o", program, "./"+filepath.ToSlash(source)).CombinedOutput()
	<-compilers
	if err != nil {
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
			if from[0] > '9' || from[0] == '"' {
				size = "len(" + from + ")"
				pick = from + "[n%" + size + "]"
			}
			sizes = append(sizes, size)
			picks += fmt.Sprintf("%s := %s\nn /= %s\n", v, pick, size)
		}
		body := f.body
		if f.of != "" {
			body = f.call("body_" + f.name)
			fmt.Fprintf(&code, "\nfunc body_%s[T ~%s](s *State%s) {%s\n}\n", f.name, f.under, f.params(), f.body)
		}
		if f.code != "" {
			code.WriteString("\n" + f.code)
		}
		fmt.Fprintf(&cases, "%q: %s,\n", f.name, strings.Join(append(sizes, "1"), "*"))
		fmt.Fprintf(&actions, "{Name: %q, Do: %s},\n", f.name, name)
		fmt.Fprintf(&code, "\nfunc %s(s *State, _ *web.Browser, e web.Event) {\nn := e.Num\n%s%s\n}\n", name, picks, body)
	}
	var imports strings.Builder
	for _, p := range []string{"bytes", "cmp", "encoding/json", "errors", "io", "maps", "math", "math/bits", "slices", "sort", "strconv", "strings", "unicode", "unicode/utf16", "unicode/utf8"} {
		if regexp.MustCompile(`\b` + path.Base(p) + `\.`).MatchString(code.String()) {
			fmt.Fprintf(&imports, "%q\n", p)
		}
	}
	return `package main

import (
	"fmt"
	"os"
	` + imports.String() + `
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
