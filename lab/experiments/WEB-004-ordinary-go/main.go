// Command WEB-004-ordinary-go shows how much ordinary Go the Go Web Platform of this repository accepts,
// and whether all of that gives the same results as Go. It takes its programs from places that know nothing
// of the platform: Go's own tests, Go's specification, examples that people copy, and popular modules.
//
//	go run .                 fail if more is wrong than in programs.txt, or if page code can do less
//	go run . -update         write programs.txt and result.txt
//	go run . -only language  only one part: language, library, names, examples, tests, packages, folders, loops, modules, functions or older
//	go run . -v              also name each refused program and the reasons
//	go run . -goweb DIR      ask the platform in DIR, such as another copy of the repository
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

func main() {
	update := flag.Bool("update", false, "write the results instead of comparing with them")
	only := flag.String("only", "", "only this part: language, library, names, examples, tests, packages, folders, loops, modules, functions or older")
	all := flag.Bool("v", false, "name each refused program and the reasons")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	flag.Parse()
	if *update && *only != "" {
		fmt.Fprintln(os.Stderr, "-update writes the results of all parts, so it can't go with -only")
		os.Exit(2)
	}
	r := &result{all: *all}
	err := r.run(*goweb, *only)
	fmt.Print(&r.text)
	if err == nil && *update {
		err = r.write()
	} else if err == nil {
		err = r.compare()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// A result has a text for people, and what became of each program.
type result struct {
	all      bool // the text also has what is refused, with the reasons
	text     strings.Builder
	programs []program
}

type program struct{ part, name, result string }

func (r *result) run(goweb, only string) error {
	work, err := os.MkdirTemp("", "WEB-004")
	if err != nil {
		return err
	}
	defer remove(work)
	p, err := newPlatform(work, goweb)
	if err != nil {
		return err
	}
	fmt.Fprintf(&r.text, "~ %s\n", runtime.Version())
	for _, part := range []struct {
		name string
		run  func(p *platform, part, dir string) error
	}{
		{"language", r.language},
		{"library", r.library},
		{"names", r.names},
		{"examples", r.examples},
		{"tests", r.tests},
		{"packages", r.libraryTests},
		{"folders", r.folders},
		{"loops", r.loops},
		{"modules", r.modules},
		{"functions", r.functions},
		{"older", r.older},
	} {
		if only != "" && only != part.name {
			continue
		}
		if err := part.run(p, part.name, filepath.Join(work, part.name)); err != nil {
			return fmt.Errorf("%s: %w", part.name, err)
		}
	}
	return nil
}

func (r *result) language(p *platform, part, dir string) error {
	tests := cases(language)
	err := p.compareIn(dir, "1.26", tests)
	fmt.Fprintf(&r.text, "\nThe language: %d features of Go's specification\n", len(tests))
	r.add(part, tests)
	group := ""
	for _, t := range tests {
		if t.group != group {
			group = t.group
			fmt.Fprintf(&r.text, "  %s\n", group)
		}
		r.line(t)
	}
	return err
}

func (r *result) library(p *platform, part, dir string) error {
	tests := cases(library)
	err := p.compareIn(dir, "1.26", tests)
	fmt.Fprintf(&r.text, "\nThe library: the %d functions that most of the 64 modules call\n", len(tests))
	r.add(part, tests)
	works := map[bool][]string{}
	for _, t := range tests {
		ok := t.result != refused && t.result != crashed
		works[ok] = append(works[ok], t.name)
		if t.result == wrong || t.result == crashed {
			r.line(t)
		}
	}
	fmt.Fprintf(&r.text, "  page code can use %s\n", strings.Join(works[true], ", "))
	fmt.Fprintf(&r.text, "  the most used of the others: %s\n", strings.Join(works[false][:min(40, len(works[false]))], ", "))
	return err
}

func (r *result) tests(p *platform, part, dir string) error {
	tests, err := goTests()
	if err != nil {
		return err
	}
	err = p.compareIn(dir, "1.26", tests)
	fmt.Fprintf(&r.text, "\nGo's own tests: %d programs, without what they print\n", len(tests))
	r.add(part, tests)
	var units []unit
	for _, t := range tests {
		if t.result != useless {
			units = append(units, newUnit(t.refused, 1))
		}
		r.unusual(t)
	}
	r.ranking(units)
	return err
}

// loops asks for the same in a module for an older Go, where all rounds of a loop share its variables.
func (r *result) loops(p *platform, part, dir string) error {
	tests, err := goTests()
	if err != nil {
		return err
	}
	tests = append(tests, cases(language)...)
	err = p.compareIn(dir, "1.21", tests)
	fmt.Fprintf(&r.text, "\nThe same tests and features in a module for Go 1.21\n")
	r.add(part, tests)
	for _, t := range tests {
		r.unusual(t)
	}
	return err
}

func (r *result) modules(p *platform, part, dir string) error {
	s, err := p.askModules(dir)
	if err != nil {
		return err
	}
	per := map[string]int{}
	for _, f := range s.functions {
		per[f.module]++
	}
	usable, some := 0, map[string]bool{}
	var units []unit
	for _, f := range s.functions {
		// Every module counts the same, however many functions it has.
		units = append(units, newUnit(f.refused, 1/float64(per[f.module])))
		if len(f.refused) == 0 {
			usable++
			some[f.module] = true
			r.programs = append(r.programs, program{part, f.name, right})
		}
		if r.all {
			fmt.Fprintf(&r.text, "    %s\n", f.name)
			for _, reason := range f.refused {
				fmt.Fprintf(&r.text, "               %s\n", reason)
			}
		}
	}
	fmt.Fprintf(&r.text, "\nPopular modules: %d modules, %d packages, %d exported functions and methods\n", s.modules, s.packages, len(s.functions))
	fmt.Fprintf(&r.text, "  %d modules ask for Go 1.21 or older, and %d name no version, which Go reads as 1.16\n", s.old, s.silent)
	fmt.Fprintf(&r.text, "  page code can use %d functions, of %d modules\n", usable, len(some))
	r.ranking(units)
	return nil
}

// older asks an older version of the platform about the language. A test that finds nothing wrong only
// counts if it finds what is known to be wrong.
func (r *result) older(_ *platform, part, dir string) error {
	repo, err := get(filepath.Join(dir, "platform"), older)
	if err != nil {
		return err
	}
	p, err := newPlatform(filepath.Join(dir, "tool"), repo)
	if err != nil {
		return err
	}
	tests := cases(language)
	err = p.compareIn(filepath.Join(dir, "programs"), "1.26", tests)
	fmt.Fprintf(&r.text, "\nThe language with an older version, %s, which makes mistakes\n", older[:7])
	r.add(part, tests)
	for _, t := range tests {
		if t.result == wrong || t.result == crashed {
			r.line(t)
		}
	}
	return err
}

// add keeps what became of the tests, and says how many there are of each kind.
func (r *result) add(part string, tests []*test) {
	n := map[string]int{}
	for _, t := range tests {
		n[t.result]++
		r.programs = append(r.programs, program{part, t.name, t.result})
	}
	for _, result := range []string{right, refused, limited, wrong, crashed, useless} {
		if n[result] > 0 {
			fmt.Fprintf(&r.text, "  %4d  %s\n", n[result], long[result])
		}
	}
}

// unusual names a test that is neither right nor refused.
func (r *result) unusual(t *test) {
	if r.all || !slices.Contains([]string{right, refused, useless}, t.result) {
		r.line(t)
	}
}

func (r *result) line(t *test) {
	fmt.Fprintf(&r.text, "    %-10s %s\n", t.result, t.name)
	if t.detail != "" {
		fmt.Fprintf(&r.text, "               %s\n", t.detail)
	}
	if r.all || t.result == crashed {
		for _, reason := range t.refused {
			fmt.Fprintf(&r.text, "               %s\n", reason)
		}
	}
}

func (r *result) ranking(units []unit) {
	now, order := rank(units)
	fmt.Fprintf(&r.text, "  %.0f%% are accepted now. What would help most, one after the other:\n", 100*now)
	fmt.Fprintf(&r.text, "    accepted with it   need it\n")
	for _, s := range order {
		if s.needed >= 0.01 {
			fmt.Fprintf(&r.text, "    %14.0f%%   %6.0f%%   %s\n", 100*s.accepted, 100*s.needed, s.feature)
		}
	}
}

// write writes result.txt for people, and programs.txt for compare.
func (r *result) write() error {
	var lines strings.Builder
	for _, p := range r.programs {
		fmt.Fprintf(&lines, "%-8s %s | %s\n", p.result, p.part, p.name)
	}
	if err := write("programs.txt", lines.String()); err != nil {
		return err
	}
	return write("result.txt", r.text.String())
}

// compare looks for wrong answers that programs.txt doesn't have yet, and for programs that did better there. Page
// code can use more and more of Go, so anything else that is new is only worth a line.
func (r *result) compare() error {
	text, err := os.ReadFile("programs.txt")
	if err != nil {
		return err
	}
	type key struct{ part, name string }
	before := map[key]string{}
	for line := range strings.Lines(plain(string(text))) {
		result, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
		part, name, _ := strings.Cut(strings.TrimSpace(rest), " | ")
		before[key{part, name}] = result
	}
	// The older version has to make its mistakes. Everywhere else, they are the worst.
	points := func(part, result string) int {
		if part == "older" {
			return slices.Index([]string{right, wrong}, result)
		}
		return slices.Index([]string{crashed, wrong, refused, limited, right}, result)
	}
	bad, better, parts := 0, 0, map[string]bool{}
	nothing := "Nothing is wrong"
	fmt.Println()
	for _, p := range r.programs {
		parts[p.part] = true
		old := before[key{p.part, p.name}]
		delete(before, key{p.part, p.name})
		was, is := points(p.part, old), points(p.part, p.result)
		switch {
		case p.part != "older" && (p.result == wrong || p.result == crashed) && p.result == old:
			fmt.Printf("still %s, as in programs.txt: %s, %s\n", p.result, p.part, p.name)
			nothing = "Nothing else is wrong"
		case p.part != "older" && (p.result == wrong || p.result == crashed):
			fmt.Printf("%s: %s, %s\n", p.result, p.part, p.name)
			bad++
		case p.result != useless && is < was:
			fmt.Printf("WORSE: %s, %s was %q, and is %q now\n", p.part, p.name, old, p.result)
			bad++
		case is > was && old != useless:
			better++
		}
	}
	for k, old := range before {
		switch {
		case !parts[k.part]:
		case (k.part == "modules" || k.part == "names") && old == right:
			fmt.Printf("WORSE: %s, page code can't use %s any more\n", k.part, k.name)
			bad++
		case k.part == "functions":
			better++ // the translator doesn't fail with it any more
		}
	}
	switch {
	case bad > 0:
		return fmt.Errorf("%d programs are wrong or got worse", bad)
	case better > 0:
		fmt.Printf("%s, and %d programs do better than in programs.txt. Write the new results with -update.\n", nothing, better)
	default:
		fmt.Printf("%s, and page code can do all that is in programs.txt.\n", nothing)
	}
	return nil
}

// plain takes out the carriage returns that Git can add on Windows.
func plain(text string) string { return strings.ReplaceAll(text, "\r\n", "\n") }

// oldModule is a module that names no version of Go. All rounds of its loop share one variable.
const oldModule = `package old

func Sum() int {
	var list []func() int
	for i := 0; i < 3; i++ {
		list = append(list, func() int { return i })
	}
	sum := 0
	for _, f := range list {
		sum += f()
	}
	return sum
}
`

// compareIn makes the modules for the tests, and runs them. The programs are in a module that asks for this
// version of Go.
func (p *platform) compareIn(dir, version string, tests []*test) error {
	uses := "\nrequire (\n\texample.test/old v0.0.0\n\texample.test/top v0.0.0\n)\n"
	places := "\nreplace (\n\texample.test/old => ./old\n\texample.test/programs => ./programs\n\texample.test/top => ./top\n)\n"
	for file, text := range map[string]string{
		"go.mod":          p.mod("site") + uses + "\nrequire example.test/programs v0.0.0\n" + places,
		"programs/go.mod": "module example.test/programs\n\ngo " + version + "\n" + uses,
		"top/go.mod":      "module example.test/top\n\ngo 1.26\n",
		"top/top.go":      declarations,
		"old/go.mod":      "module example.test/old\n",
		"old/old.go":      oldModule,
	} {
		if err := write(filepath.Join(dir, file), text); err != nil {
			return err
		}
	}
	return p.compare(dir, tests)
}

// remove deletes a folder with all that is in it, also what the go command protects.
func remove(dir string) error {
	filepath.WalkDir(dir, func(file string, d os.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			os.Chmod(file, 0o755)
		}
		return nil
	})
	return os.RemoveAll(dir)
}
