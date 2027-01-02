// Command grid tries every operation that page code can use, each with the
// values that are most likely to go wrong, in native Go and in a browser.
//
//	grid DIR [PAGE...]
//
// writes a page to DIR that runs all cases and compares them with what native Go
// gave. When it is done, it leaves what it found in globalThis.grid. A second page,
// in the directory interfaces, does the same for values in interfaces, and a third
// one, in printing, for what package fmt prints and what package strconv writes and reads.
// The fourth one, in generic, has the operations of the first one once more, in
// generic functions, and what else can depend on the types that such a function is used
// with. The fifth one, in loops, has loops inside of each other, most of them over
// functions, and every way to leave them, also with goto. The sixth one, in pointers, has
// pointers to every kind of value in every place. The seventh one, in packages, asks everything
// that Go's own packages have for page code. The eighth one, in ends, has functions with
// deferred calls, the ways to leave them and to go on after a panic. The ninth one, in order,
// has statements in which several things can fail or be noticed, to compare which of them comes
// first. The tenth one, in letters, asks what others ask about texts once more, but without
// bytes that are no letter, because a page without them gets other code. Three parts of Go's own
// packages have pages of their own: times has package time, numbers has packages math and
// math/cmplx and numbers by chance, and json has package encoding/json. The page reads has statements
// with a call that changes what the same statement reads, keys has maps with keys of every type,
// copies has structs that come to a second place, where one of the two changes, and busy has formulas,
// lists and bits in loops in loops, which get other code. The page patterns has package regexp, and big
// has package math/big. The page turns has statements with channels and programs with goroutines. Native Go runs these with one
// processor, as page code does.
//
// Some of the pages have a second one in their directory paused, in which other goroutines go on in
// the middle of a third of all functions. That must not change what they do.
//
// With GRID_FULL=1 in the environment, a page says which lines of a long text differ, and with
// GRID_ONLY=Read_.* it has only the functions with these names.
//
// Run it in the directory of this module. The functions of the pages are written
// to out/_grid, out/_interfaces and so on first, which are none of the module's packages
// because of their names.
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"go/build"
	"go/token"
	"hash/fnv"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/gav4you/go-web/platform/emit"
)

const module = "github.com/gav4you/go-web/platform"

//go:embed grid.js
var driver string

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "run grid DIR [PAGE...], where PAGE is grid, interfaces, printing, generic, loops, pointers, packages, ends, order, letters, times, numbers, json, reads, keys, copies, busy, patterns, big or turns")
		os.Exit(2)
	}
	if build.Default.GOROOT == "" { // built with -trimpath
		root, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			fmt.Fprintln(os.Stderr, "grid:", err)
			os.Exit(1)
		}
		build.Default.GOROOT = strings.TrimSpace(string(root))
	}
	// All pages work at the same time, but no more than two go commands, and each of these compiles
	// no more than two packages at a time. Some of the computers that run this have little memory.
	os.Setenv("GOFLAGS", strings.TrimSpace(os.Getenv("GOFLAGS")+" -p=2"))
	done := make(chan error)
	pages := []page{{"", "_grid", list}, {"interfaces", "_interfaces", listAny}, {"printing", "_printing", listPrint}, {"generic", "_generic", listGeneric}, {"loops", "_loops", listLoops}, {"pointers", "_pointers", listPointers}, {"packages", "_packages", listPackages}, {"ends", "_ends", listEnds}, {"order", "_order", listOrder}, {"letters", "_letters", listLetters}, {"times", "_times", listTimes}, {"numbers", "_numbers", listNumbers}, {"json", "_json", listJSON}, {"reads", "_reads", listReads}, {"keys", "_keys", listKeys}, {"copies", "_copies", listCopies}, {"busy", "_busy", listBusy}, {"patterns", "_patterns", listPatterns}, {"big", "_big", listBig}, {"library", "_library", listStandard}, {"turns", "_turns", listTurns}}
	if only := os.Args[2:]; len(only) > 0 {
		pages = slices.DeleteFunc(pages, func(p page) bool { return !slices.Contains(only, p.name[1:]) })
	}
	for _, p := range pages {
		fns = nil
		p.list()
		if only := os.Getenv("GRID_ONLY"); only != "" {
			fns = slices.DeleteFunc(fns, func(f fn) bool { return !regexp.MustCompile("^(" + only + ")$").MatchString(f.name) })
		}
		files := program(p.name)
		go func() { done <- write(filepath.Join(os.Args[1], p.dir), p.name, files) }()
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

func write(dir, name string, files map[string]string) error {
	source := filepath.Join("out", name)
	if err := errors.Join(os.RemoveAll(source), os.MkdirAll(dir, 0o755)); err != nil {
		return err
	}
	for name, text := range files {
		file := filepath.Join(source, filepath.FromSlash(name))
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(text), 0o644)); err != nil {
			return err
		}
	}
	// Load has the program compiled once, too.
	compilers <- true
	prog, err := emit.Load(".", "./out/"+name)
	<-compilers
	if err != nil {
		return err
	}
	native := make(chan error)
	go func() { native <- ask(source, dir) }()
	opts := emit.Options{Mode: emit.Bundle, Browser: driver, Trace: true}
	page, err := prog.Page(module+"/out/"+name, "Page", opts)
	if err != nil {
		return err
	}
	// This is in every page with code for loose bytes, see $stray in loose.go of package emit.
	if loose := regexp.MustCompile(`\bconst \S+=56320\b`).MatchString(page.Modules[0].Code); loose == (name == "_letters") {
		return fmt.Errorf("%s: only the page letters has to do without texts with loose bytes", name)
	}
	const html = "<!doctype html>\n<html lang=\"en\">\n<meta charset=\"utf-8\">\n%s<title>Every operation</title>\n<link rel=\"icon\" href=\"data:,\">\n<script type=\"module\" src=\"%spage.js\"></script>\n</html>\n"
	files = map[string]string{"page.js": page.Modules[0].Code, "index.html": fmt.Sprintf(html, "", "")}
	if slices.Contains([]string{"_ends", "_interfaces", "_loops", "_order"}, name) {
		opts.Pause = func(at token.Position) bool {
			h := fnv.New32a()
			fmt.Fprintf(h, "%s:%d:%d", filepath.Base(at.Filename), at.Line, at.Column)
			return h.Sum32()>>8%3 == 0
		}
		if page, err = prog.Page(module+"/out/"+name, "Page", opts); err != nil {
			return err
		}
		files["paused/page.js"] = page.Modules[0].Code
		files["paused/index.html"] = fmt.Sprintf(html, "<base href=\"../\">\n", "paused/") // for go.json
	}
	for name, text := range files {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(text), 0o644)); err != nil {
			return err
		}
	}
	return <-native
}

// compilers lets two go commands work at the same time.
var compilers = make(chan bool, 2)

// ask compiles the page as ordinary Go and writes what it says to the file go.json in dir.
// It is compiled without optimizations, because these can change which one of two mistakes
// in one statement is found first. Page code finds the same one as Go without them.
//
// The page numbers is compiled as Go's own WebAssembly, and Node.js runs it, see listNumbers. On
// Windows, so is the page library, because package path/filepath works in another way there.
func ask(source, dir string) error {
	program := filepath.Join(source, "native.exe")
	args := []string{"build", "-o", program, "-gcflags=" + module + "/out/...=-N -l"}
	if runtime.GOARCH != "amd64" {
		// Other processors can round x*y + z only once, as one step, and browsers never do. Every
		// product of complex numbers has such steps.
		args[3] += " -d=fmahash=qn"
		args = slices.Insert(args, 3, "-gcflags=all=-d=fmahash=qn")
	}
	compile := exec.Command("go", append(args, "./"+filepath.ToSlash(source))...)
	cmd := exec.Command(program)
	// Page code has the time zones of the installed Go. Without this, Go takes those of the computer.
	cmd.Env = append(cmd.Environ(), "ZONEINFO="+filepath.Join(build.Default.GOROOT, "lib", "time", "zoneinfo.zip"), "GODEBUG=gcshrinkstackoff=1") // see room in package native
	if filepath.Base(source) == "_turns" {
		cmd.Env = append(cmd.Env, "GRID_TURNS=1", "GOMAXPROCS=1", "GODEBUG=gcshrinkstackoff=1,asyncpreemptoff=1")
	}
	if name := filepath.Base(source); name == "_numbers" || name == "_library" && runtime.GOOS == "windows" {
		compile.Env = append(compile.Environ(), "GOOS=js", "GOARCH=wasm")
		cmd = exec.Command("node", "--stack-size=8192", filepath.Join(build.Default.GOROOT, "lib", "wasm", "wasm_exec_node.js"), program)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "SYSTEMROOT=" + os.Getenv("SYSTEMROOT")} // it has room for only a few
	}
	compilers <- true
	text, err := compile.CombinedOutput()
	<-compilers
	if err != nil {
		return fmt.Errorf("%w\n%s", err, text)
	}
	out, err := os.Create(filepath.Join(dir, "go.json"))
	if err != nil {
		return err
	}
	defer out.Close()
	cmd.Stdout, cmd.Stderr = out, os.Stderr
	// Each of these programs ends within a minute or two, also on a busy computer. Go says where
	// a program is when it gets this signal. Windows has none.
	late := time.AfterFunc(10*time.Minute, func() {
		fmt.Fprintf(os.Stderr, "grid: the program of %s doesn't end\n", source)
		if runtime.GOOS == "windows" {
			cmd.Process.Kill()
		} else {
			cmd.Process.Signal(syscall.SIGQUIT)
		}
	})
	defer late.Stop()
	return cmd.Run()
}

// goPackages are those of Go's library that the functions use.
const goPackages = `bufio bytes cmp compress/bzip2 compress/flate compress/gzip compress/lzw compress/zlib context crypto crypto/hkdf crypto/hmac
	crypto/md5 crypto/pbkdf2 crypto/sha1 crypto/sha256 crypto/sha512 crypto/subtle encoding/ascii85 encoding/base32 encoding/binary
	encoding/csv encoding/hex encoding/json encoding/pem errors fmt hash/adler32 hash/crc32 hash/crc64 hash/fnv html image image/color
	image/color/palette image/draw image/gif image/jpeg image/png index/suffixarray io io/fs log log/slog maps math math/big math/bits
	math/cmplx math/rand/v2 mime mime/quotedprintable net net/mail net/textproto net/url os path path/filepath regexp regexp/syntax
	slices sort strconv strings text/scanner text/tabwriter time unicode unicode/utf16 unicode/utf8 uuid`

// imports lists the packages of Go that the code needs.
func imports(code string) string {
	var list strings.Builder
	for _, p := range append(strings.Fields(goPackages), module+"/internal/grid/marshal") {
		if regexp.MustCompile(`\b` + path.Base(strings.TrimSuffix(p, "/v2")) + `\.`).MatchString(code) {
			fmt.Fprintf(&list, "%q\n", p)
		}
	}
	for name, path := range map[string]string{"rand1": "math/rand", "secret": "crypto/rand"} {
		if strings.Contains(code, name+".") {
			fmt.Fprintf(&list, "%s %q\n", name, path)
		}
	}
	return list.String()
}

// age puts functions in files for Go 1.21 behind the others.
var age = map[bool]int{true: 1}

// program writes the page as Go code and returns its files. The functions are in packages of
// about half a megabyte, because Go's compiler needs a lot of memory for a larger one.
func program(page string) map[string]string {
	slices.SortFunc(fns, func(a, b fn) int { return strings.Compare(a.name, b.name) })
	slices.SortStableFunc(fns, func(a, b fn) int { return age[a.old] - age[b.old] })
	files := map[string]string{}
	lists := ""
	if page == "_letters" {
		lists = `"` + module + `/out/_letters/whole"`
		files["whole/whole.go"] = wholeLists()
	}
	var parts, cases, actions, code strings.Builder
	for i, f := range fns {
		part := fmt.Sprintf("part%d", len(files))
		if code.Len() == 0 {
			fmt.Fprintf(&parts, "%q\n", module+"/out/"+page+"/"+part)
		}
		name, sizes, picks := "Do_"+f.name, []string{}, ""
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
		fmt.Fprintf(&actions, "{Name: %q, Do: %s.%s},\n", f.name, part, name)
		fmt.Fprintf(&code, "\nfunc %s(s *State, _ *web.Browser, e web.Event) {\nn := e.Num\n%s%s\n}\n", name, picks, body)
		if code.Len() < 1<<19 && i+1 < len(fns) && fns[i+1].old == f.old {
			continue
		}
		version := ""
		if f.old {
			version = "//go:build go1.21\n\n"
		}
		files[part+"/"+part+".go"] = version + `package ` + part + `

import (
	` + imports(code.String()) + `
	. "` + module + `/internal/grid/values"
	` + lists + `
	"` + module + `/web"
)
` + code.String()
		code.Reset()
	}
	files["main.go"] = `package main

import (
	` + imports("fmt."+cases.String()) + `
	"os"

	"` + module + `/internal/grid/native"
	. "` + module + `/internal/grid/values"
	` + lists + `
	` + parts.String() + `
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
`
	return files
}
