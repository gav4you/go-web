package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// What can become of a function that a page can use.
const (
	right    = "right"
	limited  = "stops at a limit that the guide names"
	wrong    = "WRONG"
	unstable = "not compared: Go itself gives another result each time"
	unmade   = "not run: this program can't make inputs for it"
	unshown  = "not run: the page that calls it is refused"
	browsers = "not run: Go itself builds it only for browsers"
)

const (
	calls    = 24          // how often each function is called, each time with other inputs
	patience = time.Minute // how long all calls of one function may take
)

// limits are the errors that a page stops with where the guide says that it doesn't go on as Go does.
var limits = []string{"doesn't fit the integer type", "not valid UTF-8", "slicing past the length", "Maximum call stack"}

// runDriver takes the place of the platform's code for the browser. It makes every call, and writes a line for each.
const runDriver = `export default async (page) => {
	const { state, browser, actions, event, start } = page;
	start?.();
	let out = "";
	for (const [name, run] of actions) {
		try {
			state.Out = "";
			run(state, browser, Object.assign(event(), { Name: name }));
			out += "gives " + JSON.stringify(state.Out) + "\n";
		} catch (e) {
			out += "stops " + JSON.stringify(String(e?.message ?? e)) + "\n";
		}
	}
	process.stdout.write(out);
};`

const nativeMain = `// Command goweb_native makes the same calls as ordinary Go.
package main

import (
	"encoding/json"
	"fmt"
	"os"
%s)

var all = map[string]func(call int) string{
%s}

func main() {
	out := json.NewEncoder(os.Stdout)
	out.SetEscapeHTML(false)
	for call := range %d {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Print("stops ")
					out.Encode(fmt.Sprint(r))
				}
			}()
			text := all[os.Args[1]](call)
			fmt.Print("gives ")
			out.Encode(text)
		}()
	}
}
`

// compare calls every function that a page can use, with Go and with Node.js. alter may change the program after
// the platform has read it, and before Go does.
func (a *app) compare(alter func() error) (text string, bad int, err error) {
	native := a.native()
	var tested []*function
	imports, entries := "", ""
	for _, p := range a.packages {
		m := newMaker(a, p)
		some := false
		for i, f := range a.functions {
			if f.pkg != p || p.layer || len(f.all) > 0 {
				continue
			}
			switch {
			case !native[p]:
				f.result = browsers
			case !m.add(f, i+1):
				f.result = unmade
			default:
				tested = append(tested, f)
				entries += fmt.Sprintf("\t%q: p%d.GoWebCall%d,\n", f.page, slices.Index(a.packages, p), i+1)
				some = true
			}
		}
		if some {
			imports += fmt.Sprintf("\tp%d %q\n", slices.Index(a.packages, p), p.path)
			if err := write(filepath.Join(a.dir, p.folder, "goweb_calls.go"), m.file()); err != nil {
				return "", 0, err
			}
		}
	}
	var pages []page
	for _, f := range tested {
		pages = append(pages, page{f.pkg.path, "GoWebRun" + strings.TrimPrefix(f.page, "GoWeb"), filepath.Join(a.dir, f.page+".mjs")})
	}
	refused, err := a.translate(runDriver, pages)
	if err != nil {
		return "", 0, err
	}
	if alter != nil {
		if err := alter(); err != nil {
			return "", 0, err
		}
	}
	if err := write(filepath.Join(a.dir, "goweb_native", "main.go"), fmt.Sprintf(nativeMain, imports, entries, calls)); err != nil {
		return "", 0, err
	}
	program := filepath.Join(a.dir, "native.exe")
	if _, err := command(a.dir, nil, "go", "build", "-o", program, "./goweb_native"); err != nil {
		return "", 0, err
	}

	made, same, stopped := make([]int, len(tested)), make([]int, len(tested)), make([]int, len(tested))
	errs := make([]error, len(tested))
	gate := make(chan bool, runtime.NumCPU())
	var group sync.WaitGroup
	for i, f := range tested {
		if len(refused[i]) > 0 {
			f.result, f.detail = unshown, refused[i][0].Why
			continue
		}
		group.Go(func() {
			gate <- true
			defer func() { <-gate }()
			want, err1 := a.lines(program, f.page)
			again, err2 := a.lines(program, f.page)
			got, err3 := a.lines("node", pages[i].File)
			if errs[i] = errors.Join(err1, err2, err3); errs[i] != nil {
				errs[i] = fmt.Errorf("%s in %s: %w", f.name, f.file, errs[i])
				return
			}
			if !slices.Equal(want, again) {
				f.result = unstable
				return
			}
			f.result, made[i] = right, len(want)
			for call := range want {
				w, g := want[call], got[call]
				switch {
				case w == g:
					same[i]++
				case strings.HasPrefix(w, "stops") && strings.HasPrefix(g, "stops"):
					stopped[i]++
				case strings.HasPrefix(g, "stops") && slices.ContainsFunc(limits, func(s string) bool { return strings.Contains(g, s) }):
					if f.result == right {
						f.result, f.detail = limited, fmt.Sprintf("call %d: Go %s, Go Web %s", call, w, g)
					}
				case f.result != wrong:
					f.result, f.detail = wrong, fmt.Sprintf("call %d: Go %s, Go Web %s", call, w, g)
				}
			}
		})
	}
	group.Wait()
	if err := errors.Join(errs...); err != nil {
		return "", 0, err
	}

	var out strings.Builder
	usable := slices.DeleteFunc(a.rest(), func(f *function) bool { return len(f.all) > 0 })
	fmt.Fprintf(&out, "\nThe %d functions that a page can use, each called %d times with Go and with Node.js\n", len(usable), calls)
	for _, result := range []string{right, limited, wrong, unstable, unmade, unshown, browsers} {
		n := 0
		for _, f := range usable {
			if f.result == result {
				n++
			}
		}
		fmt.Fprintf(&out, "  %5d  %s\n", n, result)
		if result == wrong {
			bad = n
		}
	}
	sum := func(list []int) (n int) {
		for _, x := range list {
			n += x
		}
		return n
	}
	fmt.Fprintf(&out, "Of %d calls, %d gave the same result, and in %d both stopped\n", sum(made), sum(same), sum(stopped))
	return out.String(), bad, nil
}

// lines runs a program that makes all calls of one function.
func (a *app) lines(program string, argument string) ([]string, error) {
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	out, err := exec.CommandContext(ctx, program, argument).Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			err = fmt.Errorf("%w\n%.500s", err, e.Stderr)
		}
		return nil, err
	}
	list := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(list) != calls {
		return nil, fmt.Errorf("%d lines for %d calls", len(list), calls)
	}
	return list, nil
}

// native names the packages that Go can build for this computer: those that don't import syscall/js, and that a
// program can import.
func (a *app) native() map[*pkg]bool {
	all := map[*pkg]bool{}
	for _, p := range a.packages { // each comes after what it imports
		all[p] = !p.layer && p.name != "main"
		for _, q := range a.packages {
			if slices.Contains(p.imports, q.path) && !all[q] {
				all[p] = false
			}
		}
	}
	return all
}

func random(n int) *rand.Rand { return rand.New(rand.NewPCG(12, uint64(n))) }
