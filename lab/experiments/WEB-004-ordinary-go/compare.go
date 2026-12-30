package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// A test is a small program that runs twice: as ordinary Go, and in Node.js as the JavaScript that the
// platform makes of it.
type test struct {
	group, name string
	code        string // package prog, with a function GoWebRun that leaves what it shows in GoWebOut
	shuffled    bool   // what it prints comes in any order, because it goes through a map
	result      string
	refused     []string // the platform's reasons
	detail      string
}

// What can become of a test.
const (
	right   = "right"
	refused = "refused"
	limited = "limit"
	wrong   = "WRONG"
	crashed = "CRASH"
	useless = "-"
)

var long = map[string]string{
	right: right, refused: refused, wrong: wrong,
	limited: "stops at a limit that the guide names",
	crashed: "crashes the translator",
	useless: "can't be compared, because it doesn't build for a browser",
}

// patience is how long a page, a program or 60 translations may take. Nothing here takes forever, and a slow
// computer isn't a wrong answer: one of Go's tests has a list of 100 million bytes, which takes a page
// 10 seconds on one computer and more than 20 on another.
const patience = 10 * time.Minute

// println writes to the error output in Go, and to the console in a page. So the driver sends the console
// there, too.
const testDriver = `export default async (page) => {
	console.log = console.error;
	const { state, browser, actions, event, start } = page;
	start?.(); // later versions of the platform leave this to their code for the browser
	for (const [name, run] of actions) run(state, browser, Object.assign(event(), { Name: name }));
	process.stdout.write(state.Out);
};`

const testPage = `package page

import (
	prog "example.test/programs/TEST/prog"

	"PLATFORM/web"
)

type State struct{ Out string }

func open(s *State, b *web.Browser, start web.Start) {}

func act(s *State, b *web.Browser, e web.Event) {
	prog.GoWebRun()
	s.Out = prog.GoWebOut
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{{Name: "act", Do: act}}}
`

const testMain = `package main

import (
	"os"

	prog "example.test/programs/TEST/prog"
)

func main() {
	out := os.Stdout
	os.Stdout = os.Stderr // where println writes, because a page has one console for both
	prog.GoWebRun()
	out.WriteString(prog.GoWebOut)
}
`

// folderOf is where the test with this number is.
func folderOf(i int) string { return fmt.Sprintf("t%04d", i) }

// compare runs every test both ways. The module in dir is there already, and so are its go.mod and
// the packages that the tests share.
func (p *platform) compare(dir string, tests []*test) error {
	folder := folderOf
	ask := func(i int) page {
		return page{"site/" + folder(i) + "/page", "Page", filepath.Join(dir, folder(i), "page.mjs")}
	}
	for i, t := range tests {
		fill := strings.NewReplacer("TEST", folder(i), "PLATFORM", p.path)
		for name, text := range map[string]string{
			"programs/" + folder(i) + "/prog/prog.go": t.code,
			folder(i) + "/page/page.go":               fill.Replace(testPage),
			folder(i) + "/main/main.go":               fill.Replace(testMain),
		} {
			if err := write(filepath.Join(dir, name), text); err != nil {
				return err
			}
		}
	}
	// Only the pages, since Go would also link each main, and that takes longer than all the rest.
	broken, err := unbuildable(dir, []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"}, "./.../page")
	if err != nil {
		return err
	}
	var pages []page
	for i, t := range tests {
		if slices.Contains(broken, folder(i)) {
			t.result = useless
		} else {
			pages = append(pages, ask(i))
		}
	}
	answers, err := p.translate(dir, testDriver, slices.Collect(slices.Chunk(pages, 60)), patience)
	if err != nil {
		return err
	}
	return parallel(len(tests), func(i int) error {
		t := tests[i]
		if t.result != "" {
			return nil
		}
		t.refused = answers[ask(i)]
		if len(t.refused) > 0 {
			t.result = refused
			if slices.ContainsFunc(t.refused, func(s string) bool { return strings.HasPrefix(s, crash) }) {
				t.result = crashed
			}
			return nil
		}
		js, jsPrints, jsErr := timed(patience, dir, nil, "node", folder(i)+"/page.mjs")
		native, nativePrints, nativeErr := runGo(dir, folder(i)+"/main")
		if nativePrints != "" && !strings.HasSuffix(nativePrints, "\n") {
			nativePrints += "\n" // a console only has whole lines
		}
		if t.shuffled {
			jsPrints, nativePrints = sorted(jsPrints), sorted(nativePrints)
		}
		switch {
		case jsErr == nil && nativeErr == nil && js == native && jsPrints == nativePrints, jsErr != nil && nativeErr != nil:
			t.result = right
		case jsErr != nil && slices.ContainsFunc(limits, func(s string) bool { return strings.Contains(jsErr.Error(), s) }):
			t.result = limited
		case jsErr != nil:
			t.result, t.detail = wrong, "only Go Web stops: "+reason(jsErr)
		case nativeErr != nil:
			t.result, t.detail = wrong, "only Go stops: "+reason(nativeErr)
		case js != native:
			t.result, t.detail = wrong, fmt.Sprintf("Go says %q, Go Web says %q", native, js)
		default:
			t.result, t.detail = wrong, fmt.Sprintf("Go prints %q, Go Web prints %q", nativePrints, jsPrints)
		}
		return nil
	})
}

// runGo builds the program in this folder, runs it and removes it. "go run" would keep it in Go's cache, and with 2 MB
// for each program, that fills a disk after some runs.
func runGo(dir, folder string) (out, prints string, err error) {
	program := filepath.Join(dir, filepath.FromSlash(folder), "program.exe")
	defer os.Remove(program)
	if _, _, err := timed(patience, dir, nil, "go", "build", "-o", program, "./"+folder); err != nil {
		return "", "", err
	}
	return timed(patience, dir, nil, program)
}

func sorted(lines string) string {
	return strings.Join(slices.Sorted(strings.Lines(lines)), "")
}

// unbuildable takes the tests out of dir that Go itself can't build, and names them.
func unbuildable(dir string, env []string, packages string) ([]string, error) {
	var broken []string
	for {
		_, err := command(dir, env, "go", "build", packages)
		if err == nil {
			return broken, nil
		}
		before := len(broken)
		for line := range strings.Lines(err.Error()) {
			line = filepath.ToSlash(line)
			for _, start := range []string{"# site/", "package site/", "site/", "# example.test/programs/", "package example.test/programs/", "programs/", ""} {
				name, found := strings.CutPrefix(line, start)
				if name, _, _ = strings.Cut(name, "/"); found && len(name) == len("t0000") && name[0] == 't' && !slices.Contains(broken, name) {
					broken = append(broken, name)
					break
				}
			}
		}
		if len(broken) == before {
			return nil, err
		}
		for _, name := range broken[before:] {
			if err := remove(filepath.Join(dir, name)); err != nil {
				return nil, err
			}
		}
	}
}

// reason is the line of an error message that says what went wrong. The text of JavaScript's own errors
// changes with the version of Node.js, so only their name counts.
func reason(err error) string {
	for line := range strings.Lines(err.Error()) {
		if name, _, found := strings.Cut(line, "Error: "); found && name != "" && !strings.Contains(name, " ") {
			return name + "Error"
		}
		if strings.HasPrefix(line, "Error: ") || strings.HasPrefix(line, "panic: ") || strings.HasPrefix(line, "fatal error: ") {
			return strings.TrimSpace(line)
		}
	}
	first, _, _ := strings.Cut(err.Error(), "\n")
	return first
}
