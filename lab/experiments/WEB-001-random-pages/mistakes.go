package main

import (
	"bufio"
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"
)

// With -mistakes, this program puts small mistakes into Go Web, one at a time, and says which of them its
// pages notice.

//go:embed mistakes.mjs
var listMistakes string

// asked is the program that translates pages with mistakes. With names it does the same as translateAll.
// Without, it answers questions.
const translateAsked = `package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"PLATFORM/emit"
)

type question struct {
	Mistake      int
	Piece, Code  string
	Names, Among []string
	Again, Learn bool
	Blank        bool // every page gets a blank line at its end
	Out          string
}

type reply struct {
	Refused, Accepted, Changed []string
	Asked                      map[string][]int
	Pieces                     map[string][]string
	Refusals                   map[string]refusal
	Crashed                    string
}

type known struct {
	code string
	refusal
}

var (
	right    = map[string]known{}
	programs = map[string]*emit.Program{} // by the first of their names
	full     bool                         // no more of them fit into the memory
)

func main() {
	debug.SetMaxStack(64 << 20)
	mistake := flag.Int("mistake", -1, "")
	piece := flag.String("piece", "", "")
	file := flag.String("code", "", "")
	flag.Parse()
	emit.Mistake = *mistake
	if *piece != "" {
		code, err := os.ReadFile(*file)
		check(err)
		emit.Pieces[*piece] = string(code)
	}
	if names := flag.Args(); len(names) > 0 {
		prog, err := load(names...)
		check(err)
		for _, name := range names {
			code, r := translate(prog, name)
			check(write(name, code, r))
		}
		return
	}
	json.NewEncoder(os.Stdout).Encode(emit.Pieces)
	debug.SetMemoryLimit(5 << 29)
	go func() {
		// A mistake can fill the memory. Without one, two thirds of this are enough.
		for range time.Tick(50 * time.Millisecond) {
			if inUse() > 7<<29 {
				os.Exit(3)
			}
		}
	}()
	in := json.NewDecoder(bufio.NewReader(os.Stdin))
	out := json.NewEncoder(os.Stdout)
	for {
		var q question
		if in.Decode(&q) != nil {
			return
		}
		out.Encode(answer(q))
	}
}

func inUse() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func answer(q question) (r reply) {
	defer func() {
		if why := recover(); why != nil {
			r.Crashed = fmt.Sprint(why)
		}
	}()
	if q.Learn {
		return learn(q.Names)
	}
	for _, name := range q.Names {
		if _, ok := right[name]; !ok {
			var k known
			if text, err := os.ReadFile(filepath.Join(name, "refused.json")); err == nil {
				json.Unmarshal(text, &k.refusal)
			} else {
				code, err := os.ReadFile(filepath.Join(name, "page.mjs"))
				check(err)
				k.code = string(code)
			}
			right[name] = k
		}
	}
	before := emit.Pieces[q.Piece]
	emit.Mistake = q.Mistake
	if q.Piece != "" {
		emit.Pieces[q.Piece] = q.Code
	}
	defer func() {
		emit.Mistake = -1
		if q.Piece != "" {
			emit.Pieces[q.Piece] = before
		}
	}()
	r.Refusals = map[string]refusal{}
	prog, err := program(q)
	if err != nil {
		r.Crashed = err.Error()
		return r
	}
	for _, name := range q.Names {
		code, now := translate(prog, name)
		if q.Blank && code != "" {
			code += "\n"
		}
		k := right[name]
		switch {
		case strings.HasPrefix(now.Refused, "crash: "):
			r.Crashed = now.Refused
			return r
		case now.Refused == k.Refused && code == k.code:
		case !all(k.Refused, now.Refused):
			r.Accepted = append(r.Accepted, name)
		case now.Refused != k.Refused:
			r.Refused = append(r.Refused, name)
			r.Refusals[name] = now
		default:
			r.Changed = append(r.Changed, name)
			os.MkdirAll(filepath.Join(q.Out, name), 0o755)
			check(os.WriteFile(filepath.Join(q.Out, name, "page.mjs"), []byte(code), 0o644))
		}
	}
	return r
}

// program returns pages that were read together. They stay in the memory while there is room, unless the mistake is
// in the code that reads them.
func program(q question) (*emit.Program, error) {
	first := q.Among[0]
	if prog := programs[first]; prog != nil && !q.Again {
		return prog, nil
	}
	wanted := map[string]bool{}
	for _, name := range q.Among {
		wanted[name] = true
	}
	emit.Want(func(path string) bool {
		if !strings.HasPrefix(path, "example.test/p") {
			return true
		}
		page, _, _ := strings.Cut(path[len("example.test/"):], "/")
		return wanted[page]
	})
	if !q.Again {
		defer func(n int) { emit.Mistake = n }(emit.Mistake)
		emit.Mistake = -1
	}
	prog, err := load("...")
	if err == nil && !q.Again && !full { // a page takes about 6 MB
		runtime.GC()
		if full = inUse() > 3<<29; !full {
			programs[first] = prog
		}
	}
	return prog, err
}

// all says whether every reason in old is also in now.
func all(old, now string) bool {
	reasons := strings.Split(now, "\n")
	for _, reason := range strings.Split(old, "\n") {
		if reason != "" && !slices.Contains(reasons, reason) {
			return false
		}
	}
	return true
}

// learn translates pages without a mistake, and says which switches and which pieces each of them needs.
func learn(names []string) (r reply) {
	r.Asked, r.Pieces, r.Refusals = map[string][]int{}, map[string][]string{}, map[string]refusal{}
	note := func(name string) {
		for i, n := range emit.Asked {
			if n > 0 {
				r.Asked[name] = append(r.Asked[name], i)
			}
		}
		clear(emit.Asked[:])
	}
	clear(emit.Asked[:])
	prog, err := load(names...)
	check(err)
	note("")
	for _, name := range names {
		code, now := translate(prog, name)
		note(name)
		check(write(name, code, now))
		if now.Refused != "" {
			r.Refusals[name] = now
			continue
		}
		out, err := prog.Page("example.test/"+name, "Page", emit.Options{})
		check(err)
		for _, m := range out.Modules {
			for _, p := range m.Parts {
				if p.Kind == "runtime" {
					r.Pieces[name] = append(r.Pieces[name], p.Name)
				}
			}
		}
	}
	return r
}
`

type question struct {
	Mistake      int
	Piece, Code  string
	Names, Among []string // the pages, and those that are read together with them
	Again, Learn bool     // read them again, or find out what they need
	Blank        bool     // put a blank line at the end of each of them
	Out          string
}

type refusal struct {
	Refused string
	At      []int
}

type reply struct {
	Refused, Accepted, Changed []string // than without a mistake: more was refused, less, or there is other JavaScript
	Asked                      map[string][]int
	Pieces                     map[string][]string
	Refusals                   map[string]refusal
	Crashed                    string
}

// A translator is a running program that answers questions. It starts again after a mistake that ends it.
type translator struct {
	dir, tool string
	cmd       *exec.Cmd
	in        io.WriteCloser
	out       *bufio.Reader
	pieces    map[string]string
	crashed   string // why, when it did for the last time
	errs      *beginning
}

// A beginning keeps the first bytes that are written to it.
type beginning struct{ text []byte }

func (b *beginning) Write(p []byte) (int, error) {
	b.text = append(b.text, p[:min(len(p), 300-len(b.text))]...)
	return len(p), nil
}

func (t *translator) start() error {
	t.cmd = exec.Command(t.tool)
	t.cmd.Dir = t.dir
	t.cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
	t.errs = &beginning{}
	t.cmd.Stderr = t.errs
	in, err1 := t.cmd.StdinPipe()
	out, err2 := t.cmd.StdoutPipe()
	if err := errors.Join(err1, err2, t.cmd.Start()); err != nil {
		return err
	}
	t.in, t.out = in, bufio.NewReader(out)
	line, err := t.out.ReadBytes('\n')
	return errors.Join(err, json.Unmarshal(line, &t.pieces))
}

// stop ends the program, and returns how it ended if that was before.
func (t *translator) stop() (err error) {
	if t.cmd != nil {
		t.cmd.Process.Kill()
		err = t.cmd.Wait()
		t.cmd = nil
	}
	return err
}

// ask returns the reply to a question. If the program ends, or never does, that's the reply.
func (t *translator) ask(q question, limit time.Duration) (r reply, err error) {
	late, err := again(limit, func(limit time.Duration) (late bool, err error) {
		r, late, err = t.once(q, limit)
		return late, err
	})
	if late {
		r.Crashed = "the program hangs"
	}
	return r, err
}

// again tries something a second time if it was late, with much more time. On a busy computer, everything is slow.
func again(limit time.Duration, try func(limit time.Duration) (late bool, err error)) (late bool, err error) {
	if late, err = try(limit); late {
		late, err = try(5 * limit)
	}
	return late, err
}

// once asks only once, and says whether the program was too late.
func (t *translator) once(q question, limit time.Duration) (r reply, late bool, err error) {
	if t.cmd == nil {
		if err := t.start(); err != nil {
			return r, false, err
		}
	}
	text, err := json.Marshal(q)
	if err != nil {
		return r, false, err
	}
	end := time.AfterFunc(limit, func() { t.cmd.Process.Kill() })
	_, err = t.in.Write(append(text, '\n'))
	var line []byte
	if err == nil {
		line, err = t.out.ReadBytes('\n')
	}
	if intime := end.Stop(); err != nil {
		r.Crashed = fmt.Sprintf("the program ends with %v: %q", t.stop(), t.errs.text)
		return r, !intime, nil
	}
	return r, false, json.Unmarshal(line, &r)
}

// A lesson is a page, with everything that Go Web refused on the way to a page that it accepts.
type lesson struct {
	versions []string // the names of their directories
	code     string   // of the first version
	real     result   // what the last version does in Go
	limited  bool     // and Go Web stops it with a message that the guide lists
}

// An outcome says what a mistake did.
type outcome int

const (
	unclear  outcome = iota // the exam itself failed here
	never                   // no page came to its place
	nothing                 // every page got the same JavaScript as before
	harmless                // a page got other JavaScript, but not another answer
	counted                 // more is refused, or stops with a message that the guide lists
	refusing                // something is refused for a new reason
	broken                  // the translator crashes or never ends, or a page stops or never ends
	answered                // another answer
)

// noticed returns the outcome for a page on which Go Web is wrong.
func noticed(v verdict) outcome {
	switch v {
	case wrong:
		return answered
	case surprise:
		return refusing
	}
	return broken
}

func (o outcome) String() string {
	return []string{"Unclear, because the exam itself failed here", "No page needs this place", "The JavaScript stays the same", "Other JavaScript, but the same answers", "Only more refused, or stopped with a message that the guide lists", "Noticed: refuses something for a new reason", "Noticed: crashes, hangs, or stops where Go doesn't", "Noticed: another answer"}[o]
}

// An exam asks pages about mistakes.
type exam struct {
	c       *checker
	p       platform // with switches for mistakes
	dir     string   // where all versions of the pages are
	lessons []lesson
	rows    [][]string          // versions that the translator reads together, first those that Go Web accepts
	names   map[string]int      // of the versions, and to which lesson they belong
	came    map[string][]uint64 // for each version, one bit for every mistake in Go to whose place it came
	uses    map[string][]string // for each version, the pieces of JavaScript that it needs
	reading []int               // the mistakes that already matter when pages are read
}

// needs says whether a version of a page comes to the place of a mistake.
func (e *exam) needs(version string, q question) bool {
	switch {
	case q.Piece != "":
		return slices.Contains(e.uses[version], q.Piece)
	case q.Mistake < 0:
		return true
	}
	return e.came[version][q.Mistake/64]>>(q.Mistake%64)&1 == 1
}

// arrange puts the versions into rows. Those that Go Web accepts come first, because they notice the most.
func (e *exam) arrange() {
	for _, accepted := range []bool{true, false} {
		for from, size := 0, 10; from < len(e.lessons); from, size = from+size, min(size*2, 40) {
			var row []string
			for _, l := range e.lessons[from:min(from+size, len(e.lessons))] {
				if last := len(l.versions) - 1; accepted {
					row = append(row, l.versions[last])
				} else {
					row = append(row, l.versions[:last]...)
				}
			}
			if len(row) > 0 {
				e.rows = append(e.rows, row)
			}
		}
	}
}

// mistakes puts every nth mistake into the platform and writes down what the pages say. Pages of a table are only asked
// about the JavaScript that the platform adds to them.
func mistakes(c *checker, dir, goweb string, seed uint64, pages []sample, nth int, table bool) error {
	// The folder gets a copy, because the switches go into its files.
	if err := os.CopyFS(filepath.Join(dir, "spoiled", "platform"), os.DirFS(filepath.Join(goweb, "platform"))); err != nil {
		return err
	}
	list, err := spoil(filepath.Join(dir, "spoiled", "platform", "emit"))
	if err != nil {
		return err
	}
	e := &exam{c: c, dir: filepath.Join(dir, "pages"), names: map[string]int{}, came: map[string][]uint64{}, uses: map[string][]string{}}
	if e.p, err = newPlatform(c, filepath.Join(dir, "new"), filepath.Join(dir, "spoiled")); err != nil {
		return err
	}
	if err := e.p.build(filepath.Join(dir, "asked"), translateAsked); err != nil {
		return err
	}
	right, err := newPlatform(c, filepath.Join(dir, "right"), goweb)
	if err != nil {
		return err
	}
	first := &translator{dir: e.dir, tool: e.p.tool}
	defer first.stop()
	if err := e.learn(first, right, pages, len(list)); err != nil {
		return err
	}
	if table {
		list = nil
	}
	inGo := len(list)
	more, err := pieceMistakes(dir, first.pieces)
	if err != nil {
		return err
	}
	list = append(list, more...)
	fmt.Printf("%d pages, %d mistakes in the translator's Go code and %d in its JavaScript\n", len(e.lessons), inGo, len(more))

	// Without a mistake nothing may change, otherwise the comparison is wrong.
	unchanged := func(t *translator, out string) error {
		if o, _, err := e.ask(t, question{Mistake: -1}, out); err != nil || o != nothing {
			return fmt.Errorf("without a mistake: %v, %v", o, err)
		}
		return nil
	}
	if err := unchanged(first, filepath.Join(dir, "none")); err != nil {
		return err
	}
	// What can't matter may not be noticed, either.
	if o, after, err := e.ask(first, question{Mistake: -1, Blank: true}, filepath.Join(dir, "none")); err != nil || o != harmless {
		return fmt.Errorf("with a blank line at the end of every page: %v, on page %d, %v", o, after, err)
	}
	first.stop() // it has all pages in its memory

	type finding struct {
		mistake
		outcome
		pages int // that came to its place
		after int // so many pages it was noticed
	}
	findings := make([]finding, (len(list)+nth-1)/nth)
	jobs := make(chan int)
	var group sync.WaitGroup
	var after [workers]error
	for w := range workers {
		group.Go(func() {
			t := &translator{dir: e.dir, tool: e.p.tool}
			defer t.stop()
			out := filepath.Join(dir, fmt.Sprint("out", w))
			for i := range jobs {
				n := i * nth
				q := question{Mistake: n, Again: slices.Contains(e.reading, n)}
				if n >= inGo {
					q = question{Mistake: -1, Piece: list[n].Place, Code: list[n].Piece}
				}
				on := 0
				for _, l := range e.lessons {
					if slices.ContainsFunc(l.versions, func(name string) bool { return e.needs(name, q) }) {
						on++
					}
				}
				o, after, err := e.ask(t, q, out)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					o = unclear
				}
				findings[i] = finding{list[n], o, on, after}
				// This takes long, so what is known already comes at once.
				fmt.Fprintf(os.Stderr, "%d of %d: %s: %s (%d pages, after %d) %s\n", i, len(findings), list[n], o, on, after, t.crashed)
				t.crashed = ""
			}
			after[w] = unchanged(t, out) // no mistake may leave something behind
		})
	}
	// In this order, also a part of them is a fair sample.
	for _, i := range rand.New(rand.NewPCG(seed, 0)).Perm(len(findings)) {
		jobs <- i
	}
	close(jobs)
	group.Wait()
	if err := errors.Join(after[:]...); err != nil {
		return err
	}

	fmt.Printf("\n%-68s%10s%12s\n", "", "in Go", "JavaScript")
	inPieces := func(f finding) bool { return f.Piece != "" }
	for o := answered; o >= unclear; o-- {
		var n [2]int
		for _, f := range findings {
			if f.outcome == o {
				if inPieces(f) {
					n[1]++
				} else {
					n[0]++
				}
			}
		}
		fmt.Printf("%-68s%10d%12d\n", o, n[0], n[1])
	}
	fmt.Println("\nNoticed after so many pages, of those that any page came to:")
	for _, n := range []int{10, 30, 100, 300, 1000, 3000, 10000} {
		var some, found int
		for _, f := range findings {
			if f.outcome > never {
				some++
				if f.outcome >= refusing && f.after <= n {
					found++
				}
			}
		}
		if fmt.Printf("%6d  %5.1f%%\n", n, 100*float64(found)/float64(max(some, 1))); n >= len(pages) {
			break
		}
	}
	for _, o := range []outcome{counted, harmless, nothing, never, unclear} {
		fmt.Printf("\n%s\n", o)
		for _, f := range findings {
			if f.outcome == o {
				fmt.Printf("  %s (%s, %d pages)\n", f.mistake, f.Kind, f.pages)
			}
		}
	}
	return nil
}

// learn finds the versions of all pages, and what the last ones do in Go. There are count mistakes in Go code.
func (e *exam) learn(t *translator, right platform, samples []sample, count int) error {
	for name, text := range map[string]string{"go.mod": e.p.goMod("example.test"), "note/note.go": notePackage, "run.mjs": script} {
		if err := e.p.write(filepath.Join(e.dir, name), text); err != nil {
			return err
		}
	}
	type page struct {
		lesson
		now      string // the code of the last version
		accepted bool   // but not divided yet
		done     bool
	}
	pages := make([]page, len(samples))
	for i, s := range samples {
		pages[i] = page{lesson: lesson{code: s.code}, now: s.code}
	}
	asked, uses := map[string][]int{}, map[string][]string{}
	last := 0
	for round := 0; ; round++ {
		var names []string
		at := map[string]int{}
		for i := range pages {
			if p := &pages[i]; !p.done {
				last++
				name := "p" + strconv.FormatInt(int64(36*36+last), 36) // as long as the word page
				p.versions = append(p.versions, name)
				at[name] = i
				names = append(names, name)
				code := p.now
				if !p.accepted {
					code = undivided(code)
				}
				for file, text := range files(name, e.c.parts(name, code)) {
					if err := e.p.write(filepath.Join(e.dir, file), text); err != nil {
						return err
					}
				}
			}
		}
		if len(names) == 0 {
			break
		}
		fmt.Fprintln(os.Stderr, "round", round, "with", len(names), "pages")
		refusals := map[string]refusal{}
		for some := range slices.Chunk(names, atOnce) {
			r, err := t.ask(question{Learn: true, Names: some}, 10*time.Minute)
			if err != nil {
				return err
			}
			if r.Crashed != "" {
				return fmt.Errorf("without a mistake: %s", r.Crashed)
			}
			for name, list := range r.Asked {
				asked[name] = append(asked[name], list...)
			}
			maps.Copy(uses, r.Pieces)
			maps.Copy(refusals, r.Refusals)
		}
		for _, name := range names {
			p := &pages[at[name]]
			refused, is := refusals[name]
			if p.accepted {
				if p.done = true; is {
					// Only the whole page was accepted, and that has to stay the last version.
					slices.Reverse(p.versions[len(p.versions)-2:])
					p.now = undivided(p.now)
				}
				continue
			}
			if !is {
				p.accepted, p.done = true, !divided.MatchString(p.now)
				continue
			}
			next := ""
			if len(refused.At) > 0 && round < rounds {
				next = e.c.without(p.now, refused.At...)
			}
			if p.now, p.done = next, next == ""; next == "" {
				p.versions = nil
			}
		}
	}
	pages = slices.DeleteFunc(pages, func(p page) bool { return p.versions == nil })

	var finals []sample
	for _, p := range pages {
		finals = append(finals, sample{code: p.now})
	}
	answers, err := right.compareAll(finals, nil)
	if err != nil {
		return err
	}
	e.reading = slices.Compact(slices.Sorted(slices.Values(asked[""])))
	for i, p := range pages {
		if answers[i].verdict != same && answers[i].verdict != limit {
			continue
		}
		p.real, p.limited = answers[i].real, answers[i].verdict == limit
		n := len(e.lessons)
		e.lessons = append(e.lessons, p.lesson)
		for _, name := range p.versions {
			e.names[name], e.uses[name], e.came[name] = n, uses[name], make([]uint64, count/64+1)
			for _, m := range slices.Concat(asked[name], e.reading) {
				e.came[name][m/64] |= 1 << (m % 64)
			}
		}
	}
	e.arrange()
	return nil
}

// atOnce is how many pages the translator reads together, and workers is how many translators work.
const (
	atOnce  = 150
	workers = 4
)

// ask says what the pages notice of a mistake, and how many of them that needs.
func (e *exam) ask(t *translator, q question, out string) (outcome, int, error) {
	best := never
	var accepted []int
	for _, row := range e.rows {
		q.Names, q.Among, q.Out = nil, row, out
		for _, name := range row {
			if e.needs(name, q) {
				q.Names = append(q.Names, name)
			}
		}
		if len(q.Names) == 0 {
			continue
		}
		best = max(best, nothing)
		if err := os.RemoveAll(out); err != nil {
			return best, 0, err
		}
		r, err := t.ask(q, patience(len(row)))
		if err != nil {
			return best, 0, err
		}
		if t.crashed = r.Crashed; r.Crashed != "" {
			return broken, e.names[q.Names[0]] + 1, nil
		}
		after := 1 << 30
		for _, name := range r.Refused {
			best = max(best, counted)
			if surprising(r.Refusals[name].Refused) != "" {
				best, after = max(best, refusing), min(after, e.names[name]+1)
			}
		}
		for _, name := range r.Accepted {
			if n := e.names[name]; !slices.Contains(accepted, n) {
				accepted = append(accepted, n)
			}
		}
		if len(r.Changed) > 0 {
			best = max(best, harmless)
		}
		// In one package, a page starts in another order than in several, in Go, too. Only the last version is compared.
		last := slices.DeleteFunc(r.Changed, func(name string) bool {
			versions := e.lessons[e.names[name]].versions
			return name != versions[len(versions)-1]
		})
		answers, err := runChanged(out, last)
		if err != nil {
			return broken, e.names[last[0]] + 1, nil // it never ends, or it fills the memory
		}
		for i, name := range last {
			n := e.names[name]
			v, _ := judge(e.lessons[n].real, answers[i])
			if v == limit && !e.lessons[n].limited {
				best = max(best, counted)
			}
			if v.bad() {
				best = max(best, noticed(v))
				after = min(after, n+1)
			}
		}
		if best >= refusing {
			return best, after, nil
		}
	}
	// What Go Web accepts by mistake can only be compared with Go anew.
	p := e.p
	p.args, p.limit, p.flags = []string{"-mistake", fmt.Sprint(q.Mistake)}, 30*time.Second, plainly
	for some := range slices.Chunk(accepted[:min(len(accepted), 30)], 10) {
		var codes []string
		for _, n := range some {
			codes = append(codes, e.lessons[n].code)
		}
		answers, err := p.compare(codes, e.c.without)
		if err != nil {
			return best, 0, err
		}
		best = max(best, harmless)
		after := 1 << 30
		for i, a := range answers {
			if a.verdict.bad() {
				best = max(best, noticed(a.verdict))
				after = min(after, some[i]+1)
			}
		}
		if best >= refusing {
			return best, after, nil
		}
	}
	return best, 0, nil
}

// patience is how long a mistake may take with n pages, before it gets a second try. Without one, 40 pages need about
// three seconds.
func patience(n int) time.Duration { return 10*time.Second + time.Duration(n)*100*time.Millisecond }

// runChanged runs the JavaScript of some pages in dir.
func runChanged(dir string, names []string) ([]result, error) {
	if len(names) == 0 {
		return nil, nil
	}
	if err := writeFile(filepath.Join(dir, "run.mjs"), script); err != nil {
		return nil, err
	}
	var out []byte
	_, err := again(patience(len(names)), func(limit time.Duration) (late bool, err error) {
		ctx, cancel := context.WithTimeout(context.Background(), limit)
		defer cancel()
		cmd := exec.CommandContext(ctx, "node", append([]string{"--max-old-space-size=1500", "run.mjs"}, names...)...)
		cmd.Dir = dir
		out, err = cmd.Output()
		return ctx.Err() != nil, err
	})
	if err != nil {
		return nil, err
	}
	return parseResults(string(out), len(names))
}

// pieceMistakes lists small mistakes in the JavaScript that translated pages need.
func pieceMistakes(dir string, pieces map[string]string) ([]mistake, error) {
	text, err := json.Marshal(pieces)
	if err != nil {
		return nil, err
	}
	if err := errors.Join(writeFile(filepath.Join(dir, "mistakes.mjs"), listMistakes), writeFile(filepath.Join(dir, "pieces.json"), string(text))); err != nil {
		return nil, err
	}
	out, err := command(dir, usual, "node", "--expose-internals", "mistakes.mjs", "pieces.json")
	if err != nil {
		return nil, err
	}
	var list []mistake
	err = json.Unmarshal([]byte(out), &list)
	slices.SortStableFunc(list, func(a, b mistake) int { return cmp.Compare(a.Place, b.Place) })
	return list, err
}
