package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A platform is one version of the Go Web Platform.
type platform struct {
	c      *checker
	dir    string // where its Go module is
	module string // the name of this module, which stands for PLATFORM in the files below
	tool   string // the program that translates pages with it
	args   []string
	limit  time.Duration // for translating a batch of pages, and for running it
	flags  string        // for Go's compiler
	ends   bool          // every page has to get to its end
}

func (p platform) write(name, text string) error {
	return writeFile(name, strings.ReplaceAll(text, "PLATFORM", p.module))
}

const notePath = "example.test/note"

// batch is how many pages run together. A page is in the package page, and gets a name of the same
// length here, so that the places in it stay the same.
const batch = 100

// rounds is how often the translator is asked again about a page, without what it has just refused.
const rounds = 40

// most is how many results a page can write down, so that it can't fill the memory with them. The longest one so far
// has 324,000, and nobody would compare what comes after this.
const most = 1 << 20

// notePackage is what the pages write down with.
var notePackage = strings.ReplaceAll(`package note

type State struct{ Notes []Note }

type Note struct {
	Kind  int
	Int   int
	Float float64
	Text  string
	Bool  bool
}

// To is nil while the packages start.
var To *State

func add(n Note) {
	if To != nil && len(To.Notes) < MOST {
		To.Notes = append(To.Notes, n)
	}
}

func Int(n int)       { add(Note{Kind: 0, Int: n}) }
func Float(x float64) { add(Note{Kind: 1, Float: x}) }
func Text(s string)   { add(Note{Kind: 2, Text: s}) }
func Bool(b bool)     { add(Note{Kind: 3, Bool: b}) }
`, "MOST", strconv.Itoa(most))

// alarm ends the program when a page never ends, or before it fills the memory of the whole computer, and says
// which one it was. It is there before any page starts. Go Web doesn't see it, because it reads the files for a
// browser.
const alarm = `//go:build !js

package note

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

var begin atomic.Int64

// Begin says that the next page begins.
func Begin() { begin.Store(time.Now().UnixNano()) }

func init() {
	Begin()
	go func() {
		for range time.Tick(10 * time.Millisecond) {
			var now runtime.MemStats
			if runtime.ReadMemStats(&now); now.HeapAlloc > 1<<30 {
				end("it needs more than 1 GB of memory")
			}
			if time.Now().UnixNano()-begin.Load() > int64(20*time.Second) {
				end("it never ends")
			}
		}
	}()
}

func end(why string) {
	all := make([]byte, 1<<20)
	all = all[:runtime.Stack(all, true)]
	for line := range strings.Lines(string(all)) {
		if strings.HasPrefix(line, "example.test/p") {
			why += ", in " + line
			break
		}
	}
	fmt.Fprintln(os.Stderr, "alarm: "+why)
	os.Exit(1)
}
`

// alarmed finds the page that an alarm was about.
var alarmed = regexp.MustCompile(`(?m)^alarm: (.*), in example\.test/p(\d+)\b`)

// files returns the Go files of a page, with those that connect it with the platform.
func files(page string, parts []part) map[string]string {
	all := map[string]string{}
	imports, table, starts := "", "", ""
	for i, p := range parts {
		dir := strings.TrimPrefix(p.path, "example.test/")
		all[dir+"/body.go"] = p.code
		text := ""
		for _, name := range slices.Sorted(maps.Keys(p.acts)) {
			start := "Start" + name
			text += fmt.Sprintf("\nfunc %s(s *note.State, b *web.Browser, e web.Event) {\n\tnote.To = s\n\t%s()\n}\n", start, p.acts[name])
			if i < len(parts)-1 {
				// It can load later.
				imports += fmt.Sprintf("\t%s %q\n", name, p.path)
				start = name + "." + start
			}
			table += fmt.Sprintf("\t{Name: %q, Do: %s},\n", name, start)
		}
		if i == len(parts)-1 {
			starts = text
			break
		}
		if imports += fmt.Sprintf("\t_ %q\n", p.path); text != "" {
			all[dir+"/table.go"] = "package " + p.name + "\n\nimport (\n\t\"example.test/note\"\n\t\"PLATFORM/web\"\n)\n" + text
		}
	}
	all[page+"/page.go"] = "package " + page + "\n\nimport (\n\t\"example.test/note\"\n\t\"PLATFORM/web\"\n" + imports + `)

var Page = web.Page[note.State]{Open: open, Actions: []web.Action[note.State]{
	{Name: "run", Do: run},
` + table + `}}

func open(s *note.State, b *web.Browser, start web.Start) {}

func run(s *note.State, b *web.Browser, e web.Event) {
	note.To = s
	body()
}
` + starts
	return all
}

// native runs all pages as ordinary Go.
const native = `package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"

	"example.test/note"
	"PLATFORM/web"
)

type result struct {
	Notes   []string
	Stopped string
}

func main() {
	out := json.NewEncoder(os.Stdout)
	for _, page := range pages {
		note.Begin()
		var s note.State
		var r result
		func() {
			defer func() {
				if why := recover(); why != nil {
					r.Stopped = fmt.Sprint(why)
				}
			}()
			for _, a := range page.Actions {
				a.Do(&s, &web.Browser{}, web.Event{})
			}
		}()
		for _, n := range s.Notes {
			text := ""
			switch n.Kind {
			case 0:
				text = fmt.Sprint(n.Int)
			case 1:
				if text = fmt.Sprintf("float %016x", math.Float64bits(n.Float)); math.IsNaN(n.Float) {
					text = "float NaN"
				}
			case 2:
				text = "text " + n.Text
			case 3:
				text = fmt.Sprint(n.Bool)
			}
			r.Notes = append(r.Notes, text)
		}
		out.Encode(r)
	}
}
`

//go:embed between/main.go
var between string

// translate turns a page into JavaScript, or says why and where it was refused.
const translate = `package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"PLATFORM/emit"
)

type refusal struct {
	Refused string
	At      []int
}

func init() {
	// Go Web asks the program between and not the go command itself.
	self, _ := os.Executable()
	os.Setenv("PATH", filepath.Join(filepath.Dir(self), "between")+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func load(names ...string) (*emit.Program, error) {
	var packages []string
	for _, name := range names {
		packages = append(packages, "./"+name)
	}
	return emit.Load(".", packages...)
}

func translate(prog *emit.Program, name string) (code string, r refusal) {
	page, _ := os.ReadFile(filepath.Join(name, "body.go"))
	readable := strings.HasPrefix(string(page), "// Readable")
	options := emit.Options{Readable: readable, Browser: "export default (page) => globalThis['a page'](page)"}
	DIVIDE
	out, err := prog.Page("example.test/"+name, "Page", options)
	if err == nil {
		// The modules that load later come first, because the page starts at once.
		for _, m := range out.Modules[1:] {
			late, _ := strings.CutPrefix(strings.TrimSpace(m.Code), "export default ")
			code += fmt.Sprintf("globalThis['a module'](%q, (%s));\n", m.Name, late)
		}
		return code + out.Modules[0].Code, r
	}
	r.Refused = err.Error()
	if _, why, failed := strings.Cut(r.Refused, "the translator itself failed near this place. Please report it: "); failed {
		// Without a place nobody takes it out of the page.
		why, _, _ = strings.Cut(why, "\n")
		return "", refusal{Refused: "crash: " + why}
	}
	var list emit.Errors
	var one *emit.Error
	if errors.As(err, &one) {
		list = emit.Errors{one}
	}
	errors.As(err, &list)
	for _, e := range list {
		r.At = append(r.At, e.Pos.Offset)
	}
	return "", r
}

// write leaves the page, or why it was refused, for the program that runs it.
func write(name, code string, r refusal) error {
	if r.Refused == "" {
		return os.WriteFile(filepath.Join(name, "page.mjs"), []byte(code), 0o644)
	}
	text, _ := json.Marshal(r)
	return os.WriteFile(filepath.Join(name, "refused.json"), text, 0o644)
}
`

// divideAll stands in place of DIVIDE, if the platform can do that: every second page that has several packages
// downloads them later also where that makes it larger.
const divideAll = `if _, n, ok := strings.Cut(string(page), "// Divided "); ok && n[strings.Index(n, ":")-1]%2 == 0 {
		options.Mode = emit.Divided
	}`

const translateAll = `package main

import (
	"fmt"
	"os"
	"runtime/debug"
)

func main() {
	debug.SetMaxStack(64 << 20) // an old version can call itself for ever
	names := os.Args[1:]
	prog, err := load(names...)
	for i := 0; err == nil && i < len(names); i++ {
		code, r := translate(prog, names[i])
		err = write(names[i], code, r)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
`

// script runs pages in Node.js, by the names of their directories.
const script = `import fs from "node:fs";
import url from "node:url";
const bits = new DataView(new ArrayBuffer(8));
const say = ({ Kind, Int, Float, Text, Bool }) => {
	const type = typeof [Int, Float, Text, Bool][Kind];
	if (Kind == 0 && type == "bigint" && !Number.isSafeInteger(Number(Int))) return String(Int); // since version 0673984
	if (type != ["number", "number", "string", "boolean"][Kind]) return "a value of type " + type;
	if (Kind == 0) return Object.is(Int, -0) ? "integer -0" : Number.isSafeInteger(Int) ? String(Int) : "integer " + Int;
	if (Kind == 2) return "text " + Text;
	if (Kind == 3) return String(Bool);
	bits.setFloat64(0, Float);
	return "float " + (Number.isNaN(Float) ? "NaN" : bits.getBigUint64(0).toString(16).padStart(16, "0"));
};
for (const name of process.argv.slice(2)) {
	const dir = process.cwd() + "/" + name;
	const result = { Notes: [], Stopped: "", Refused: "" };
	const stop = (e) => { result.Stopped = e?.constructor == Error ? e.message || "stopped" : "JavaScript: " + e; };
	if (name == "-") {
		// Go doesn't get to the end of this page.
	} else if (fs.existsSync(dir + "/refused.json")) {
		Object.assign(result, JSON.parse(fs.readFileSync(dir + "/refused.json", "utf8")));
	} else {
		let state;
		const later = {}; // the modules that load later, by the names of their packages
		globalThis["a module"] = (name, module) => (later[name] = { module });
		globalThis["a page"] = (page) => { // no page can change something with this name
			state = page.state;
			try {
				page.start?.();
				for (const [name, run] of page.actions) {
					if (typeof run == "string") (later[run].actions ??= later[run].module(page.shared).actions)[name](state, page.browser, page.event());
					else run(state, page.browser, page.event());
				}
			} catch (e) {
				stop(e);
			}
		};
		await import(url.pathToFileURL(dir + "/page.mjs")).catch(stop);
		if (state) {
			const { a, o, n } = state.Notes;
			result.Notes = Array.from({ length: n }, (_, i) => say(a[o + i]));
		}
	}
	fs.writeSync(1, JSON.stringify(result) + "\n");
}
`

// A result is what a page wrote down until it was done or stopped.
type result struct {
	Notes            []string
	Stopped, Refused string
	At               []int // where in the page it was refused
}

type verdict int

const (
	same     verdict = iota // or both stopped at the same place
	refused                 // with a reason
	limit                   // stopped with a message that the guide of the platform lists
	itself                  // Go gives another answer when it doesn't optimize, and Go Web gives that one
	sooner                  // both stop for the same reason, but Go first does the calls that come after it
	lost                    // Go gives no answer: the page ends the whole program, or Go itself fails
	crashed                 // there is no page, because the translator stopped in the middle
	surprise                // refused for a reason that isn't in reasons
	stopped                 // stopped with another message, where Go goes on
	wrong                   // another answer, and no message
)

func (v verdict) String() string {
	return []string{"The same", "Refused", "Stops with a message", "Go disagrees with itself", "Both stop, Go Web sooner", "Go itself gives no answer", "The translator crashes", "REFUSED, BUT NEW", "STOPS, and Go doesn't", "ANOTHER ANSWER"}[v]
}

var limits = []string{"too large for exact arithmetic", "wraps around in Go", "doesn't fit the integer type", "not valid UTF-8", "slicing past the length"}

// reasons are all for which Go Web refused something in random pages. Where a new one comes up, Go Web refuses
// more than before by mistake, or a person adds it here.
var reasons = regexp.MustCompile(`^and \d+ more$|page code can't use (` + strings.Join([]string{
	`this value next to the call on line \d+, which can change it: `,
	`.+ in the start-up code of .+, because one of them changes `,
	`a left side that depends on another one: `,
	`a label here$`,
	`a pointer to a .+: only pointers to structs work$`,
	`\S+ between two calls: `,
	`[!=]= between values of type \*\[\d+\]\w+$`,
	`a switch on (error|\*.+|\w+\.P|(\[\d\])+int)$`,
	`(a slice of \[\d\]int|len here)$`,
	`a value for a field called _ that is not a constant$`,
	`json\.Unmarshal into ([^*].*|\*[*\[].*|\*[a-z]\w*(\[.+)?|\*\w+\.[LN]\d+): only pointers to structs work$`,
	`.+ \(only pointers to structs work\)$`,
	`an assignment to this$`, // *w = v for a pointer to anything else
	`(.+ )?map\[(error|float64|\*?\w+\.P|(\[\d\])+int)\]int( \(map keys have to be strings, integers or booleans\))?$`,
	`a slice expression with a capacity$`,
	`JSON for (error|float32|func\(.+|map\[(bool|\w+\.N\d+)\].+|\[\]uint8|(\[\])?\w+\.[LN]\d+|.+, which has an embedded field)$`,
	`this loop: its file is for Go 1\.21 or older, `,
	`.*one struct would have two types`, // a converted pointer
}, "|") + `)`)

// surprising returns the first reason that is new.
func surprising(refused string) string {
	for line := range strings.Lines(refused) {
		if line = strings.TrimSpace(line); line != "" && !reasons.MatchString(line) {
			return line
		}
	}
	return ""
}

// bad says whether Go Web did something wrong.
func (v verdict) bad() bool { return v >= crashed }

// crash is the beginning of the reason for a page that the translator doesn't survive.
const crash = "crash: "

// judge compares what a page did with what it does in Go, and says where they differ.
func judge(real, web result) (verdict, string) {
	if strings.HasPrefix(web.Refused, crash) {
		return crashed, web.Refused
	}
	if why := surprising(web.Refused); why != "" {
		return surprise, why
	}
	if web.Refused != "" {
		return refused, web.Refused
	}
	at := 0
	for at < len(real.Notes) && at < len(web.Notes) && real.Notes[at] == web.Notes[at] {
		at++
	}
	next := func(r result) string {
		switch {
		case at < len(r.Notes):
			return fmt.Sprintf("%q", r.Notes[at])
		case r.Stopped != "":
			return "stops, " + r.Stopped
		}
		return "is done"
	}
	why := fmt.Sprintf("after %d notes, Go says %s and Go Web says %s", at, next(real), next(web))
	switch {
	case at == len(real.Notes) && strings.HasPrefix(real.Stopped, "reflect: "): // JSON into a list that holds itself
		return lost, "Go stops with " + real.Stopped
	case at < len(web.Notes):
		return wrong, why
	case web.Stopped == "" && (at < len(real.Notes) || real.Stopped != ""):
		return wrong, why
	case web.Stopped == "" || at == len(real.Notes) && real.Stopped != "":
		return same, ""
	case slices.ContainsFunc(limits, func(l string) bool { return strings.Contains(web.Stopped, l) }):
		return limit, web.Stopped
	case alike(real.Stopped, web.Stopped):
		return sooner, fmt.Sprintf("after %d notes instead of %d, %s", at, len(real.Notes), real.Stopped)
	}
	return stopped, why
}

// stops has what Go says when it stops a page, and what Go Web says for the same reason.
var stops = [][]string{
	{"nil pointer dereference", "nil pointer dereference", "TypeError: Cannot read properties of null", "TypeError: Cannot set properties of null"},
	{"index out of range", "index out of range"},
	{"slice bounds out of range", "slice bounds out of range"},
	{"divide by zero", "divide by zero"},
	{"nil map", "nil map"},
	{"negative shift amount", "negative shift amount"},
}

// alike says whether both stop for the same reason. In f(p.x, g()), Go calls g before it finds out that p is
// nil, and Go Web finds it out first. Go's specification allows both. Nobody who looks at the page can see it,
// because an action that stops doesn't change anything there.
func alike(real, web string) bool {
	return slices.ContainsFunc(stops, func(s []string) bool {
		return strings.Contains(real, s[0]) && slices.ContainsFunc(s[1:], func(w string) bool { return strings.Contains(web, w) })
	})
}

func writeFile(name, text string) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, []byte(text), 0o644)
}

func (p platform) goMod(name string) string {
	return fmt.Sprintf("module %s\n\ngo 1.26\n\nrequire PLATFORM v0.0.0\n\nreplace PLATFORM => %q\n", name, filepath.ToSlash(p.dir))
}

// startup finds the page that stopped a Go program while it started, and the reason.
var startup = regexp.MustCompile(`(?s)\npanic: (.*?)\n.*?\nexample\.test/p(\d+)(?:/\w+)*\.init\b`)

// usual is how long a program may take, if nothing else is said.
const usual = 5 * time.Minute

// command runs a program in dir and returns what it prints.
func command(dir string, limit time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
	var errs strings.Builder
	cmd.Stderr = &errs
	out, err := cmd.Output()
	if err != nil {
		text := errs.String()
		return "", fmt.Errorf("%s: %w\n%s", filepath.Base(name), err, text[:min(len(text), 4000)])
	}
	return string(out), nil
}

// An answer says how a page did in comparison with Go.
type answer struct {
	verdict verdict
	why     string
	code    string // of the page, after the repair
	real    result // what it does in Go
	lines   int    // of the page before the repair
	cut     int    // and how many of them the repair took out
}

// hidden says why nobody compares all of a page, or returns "". ends says that no page may stop.
func (a answer) hidden(ends bool) string {
	switch {
	case len(a.real.Notes) == most:
		return "it writes down too much"
	case ends && a.verdict == same && a.real.Stopped != "":
		return "it stops: " + a.real.Stopped
	case ends && a.verdict == limit:
		return "it stops: " + a.why
	}
	return ""
}

// like says whether two pages seem to fail for the same reason: with the same messages, if any.
func (a answer) like(b answer) bool {
	stops := func(a answer) []string {
		_, real, _ := strings.Cut(a.why, " Go says ")
		real, web, _ := strings.Cut(real, " and Go Web says ")
		var list []string
		for _, s := range []string{real, web} {
			if !strings.HasPrefix(s, "stops, ") {
				s = ""
			}
			list = append(list, s)
		}
		return list
	}
	return a.verdict == b.verdict && slices.Equal(stops(a), stops(b))
}

// compare runs at most batch pages with Go and with the platform. If there is a function repair, it
// returns a page without what the platform refuses, or "".
func (p platform) compare(pages []string, repair func(code string, at ...int) string) ([]answer, error) {
	pages = slices.Clone(pages)
	before := make([]int, len(pages))
	for i, code := range pages {
		before[i] = strings.Count(code, "\n")
	}
	answers, err := p.together(pages, repair)
	if err != nil {
		return nil, err
	}
	for i := range answers {
		a := &answers[i]
		a.lines, a.cut = before[i], before[i]-strings.Count(a.code, "\n")
	}
	return answers, nil
}

// together is what compare does.
func (p platform) together(pages []string, repair func(code string, at ...int) string) ([]answer, error) {
	dir, err := os.MkdirTemp("", "WEB-001")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	name := func(i int) string { return fmt.Sprintf("p%03d", i) }
	writeAll := func(files map[string]string) error {
		for file, text := range files {
			if err := p.write(filepath.Join(dir, file), text); err != nil {
				return err
			}
		}
		return nil
	}
	// A page is only divided when the platform accepts it, because the places of what was refused belong to
	// the whole one.
	put := func(i int, whole bool) error {
		code := pages[i]
		if whole {
			code = undivided(code)
		}
		return writeAll(files(name(i), p.c.parts(name(i), code)))
	}
	if err := writeAll(map[string]string{"go.mod": p.goMod("example.test"), "note/note.go": notePackage, "note/alarm.go": alarm, "main.go": native, "run.mjs": script}); err != nil {
		return nil, err
	}
	for i := range pages {
		if err := put(i, repair != nil); err != nil {
			return nil, err
		}
	}
	// translate takes the pages in list, and returns those that were refused and could be repaired.
	var translate func(list []int, repair func(string, ...int) string) (again []int, err error)
	translate = func(list []int, repair func(string, ...int) string) (again []int, err error) {
		args := []string{}
		for _, i := range list {
			args = append(args, name(i))
		}
		if _, err := command(dir, p.limit, p.tool, append(p.args[:len(p.args):len(p.args)], args...)...); err != nil {
			if n := len(list) / 2; n > 0 { // one of them does it
				a, err1 := translate(list[:n], repair)
				b, err2 := translate(list[n:], repair)
				return append(a, b...), errors.Join(err1, err2)
			}
			lines := strings.SplitN(err.Error(), "\n", 3) // how it ended, and why
			text, err := json.Marshal(result{Refused: crash + strings.Join(lines[:min(len(lines), 2)], ": ")})
			return nil, errors.Join(err, writeFile(filepath.Join(dir, args[0], "refused.json"), string(text)))
		}
		if repair == nil {
			return nil, nil
		}
		for _, i := range list {
			file := filepath.Join(dir, name(i), "refused.json")
			text, err := os.ReadFile(file)
			if err != nil {
				continue // it wasn't refused
			}
			var r result
			if err := json.Unmarshal(text, &r); err != nil {
				return nil, err
			}
			if surprising(r.Refused) != "" {
				continue // so the page stays refused
			}
			if next := repair(pages[i], r.At...); len(r.At) > 0 && next != "" {
				pages[i] = next
				if err := errors.Join(put(i, true), os.Remove(file)); err != nil {
					return nil, err
				}
				again = append(again, i)
			}
		}
		return again, nil
	}
	list, names := make([]int, len(pages)), make([]string, len(pages))
	for i := range list {
		list[i], names[i] = i, name(i)
	}
	for round := 0; repair != nil && round < rounds && len(list) > 0; round++ {
		if list, err = translate(list, repair); err != nil {
			return nil, err
		}
	}
	for i, code := range pages {
		if repair != nil && divided.MatchString(code) && !slices.Contains(list, i) {
			if err := errors.Join(put(i, false), os.RemoveAll(filepath.Join(dir, name(i), "page.mjs")), os.RemoveAll(filepath.Join(dir, name(i), "refused.json"))); err != nil {
				return nil, err
			}
			list = append(list, i)
		}
	}

	early := map[int]string{} // the pages that stop in Go while they start, and why
	gone := map[int]string{}  // the pages that end the whole program, and why
	native := func(flags string) ([]result, error) {
		for {
			imports, uses := "", ""
			for i := range pages {
				if early[i]+gone[i] != "" {
					uses += "\t{},\n"
					continue
				}
				imports += "\t\"example.test/" + name(i) + "\"\n"
				uses += "\t" + name(i) + ".Page,\n"
			}
			text := "package main\n\nimport (\n\t\"example.test/note\"\n\t\"PLATFORM/web\"\n" + imports +
				")\n\nvar pages = []web.Page[note.State]{\n" + uses + "}\n"
			if err := p.write(filepath.Join(dir, "list.go"), text); err != nil {
				return nil, err
			}
			if _, err := command(dir, usual, "go", "build", "-gcflags="+flags, "-o", "native.exe", "."); err != nil {
				if strings.Contains(err.Error(), "internal compiler error") {
					return nil, fmt.Errorf("%w: %w", errRun, err) // one of the pages is too much for Go's own compiler
				}
				return nil, err
			}
			all, err := results(dir, p.limit, len(pages), filepath.Join(dir, "native.exe"))
			if err != nil {
				// Such a page stops the whole program, so the others have to run without it.
				if m := alarmed.FindStringSubmatch(err.Error()); m != nil {
					i, _ := strconv.Atoi(m[2])
					gone[i] = m[1]
					names[i] = "-"
					continue
				}
				if m := startup.FindStringSubmatch(err.Error()); m != nil {
					i, _ := strconv.Atoi(m[2])
					early[i] = "while it starts: " + m[1]
					continue
				}
				return nil, err
			}
			for i, why := range early {
				all[i] = result{Stopped: why}
			}
			return all, nil
		}
	}
	var real, web []result
	var errs [2]error
	var group sync.WaitGroup
	group.Go(func() { real, errs[0] = native(p.flags) })
	group.Go(func() {
		if len(list) > 0 {
			_, errs[1] = translate(list, nil)
		}
	})
	group.Wait()
	if errs[0] == nil && errs[1] == nil {
		web, errs[1] = results(dir, p.limit, len(pages), "node", append([]string{"--max-old-space-size=1500", "run.mjs"}, names...)...)
	}
	if err := errors.Join(errs[:]...); err != nil {
		var end *exec.ExitError
		if !errors.As(err, &end) || !errors.Is(err, errRun) {
			return nil, err
		}
		// One of the pages ended the whole program, such as one that needs all of the memory.
		if n := len(pages) / 2; n > 0 {
			a, err1 := p.together(pages[:n], repair)
			b, err2 := p.together(pages[n:], repair)
			return append(a, b...), errors.Join(err1, err2)
		}
		if errs[0] != nil {
			return []answer{{verdict: lost, why: "Go says: " + errs[0].Error(), code: pages[0]}}, nil
		}
		return []answer{{verdict: stopped, why: "Go goes on, and Go Web says: " + errs[1].Error(), code: pages[0]}}, nil
	}
	answers := make([]answer, len(pages))
	differ := false
	for i := range pages {
		a := &answers[i]
		if a.verdict, a.why = judge(real[i], web[i]); gone[i] != "" {
			a.verdict, a.why = lost, "Go says: "+gone[i]
		}
		a.code, a.real = pages[i], real[i]
		differ = differ || a.verdict.bad()
	}
	if differ && p.flags != plainly {
		// Go's own compiler can be wrong, too. Then it usually disagrees with itself.
		if real, err = native(plainly); err != nil {
			return nil, err
		}
		for i := range pages {
			if a := &answers[i]; a.verdict.bad() {
				if v, _ := judge(real[i], web[i]); v < itself {
					a.verdict = itself
				}
			}
		}
	}
	return answers, nil
}

// plainly makes Go's compiler not optimize the pages.
const plainly = "example.test/...=-N -l"

// errRun says that a program with pages ended before it was through.
var errRun = errors.New("the pages were not done")

// results runs a program that prints one result for every page.
func results(dir string, limit time.Duration, count int, name string, args ...string) ([]result, error) {
	out, err := command(dir, min(limit, time.Minute), name, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errRun, err)
	}
	return parseResults(out, count)
}

func parseResults(out string, count int) ([]result, error) {
	var all []result
	for line := range strings.Lines(out) {
		var r result
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return nil, err
		}
		all = append(all, r)
	}
	if len(all) != count {
		return nil, fmt.Errorf("%d results for %d pages", len(all), count)
	}
	return all, nil
}
