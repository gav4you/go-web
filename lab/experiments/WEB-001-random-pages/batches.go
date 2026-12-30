package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// A sample is a page with a name.
type sample struct{ name, code string }

func readSample(file string) (sample, error) {
	text, err := os.ReadFile(file)
	return sample{filepath.Base(file), strings.ReplaceAll(string(text), "\r\n", "\n")}, err
}

// readSamples reads all pages in dir.
func readSamples(dir string) ([]sample, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	var list []sample
	for _, file := range files {
		s, err := readSample(file)
		if err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

// samples writes count random pages. It leaves out those that Go wouldn't accept.
func (c *checker) samples(seed uint64, count int) []sample {
	list := make([]sample, count)
	each(count, 4, func(i int) error {
		n := seed + uint64(i)
		code := c.without(generate(n))
		if c.split && code != "" {
			code = c.apart(code, n)
		}
		list[i] = sample{fmt.Sprint("page ", n), code}
		return nil
	})
	return slices.DeleteFunc(list, func(s sample) bool { return s.code == "" })
}

// each calls f with 0 to count-1, at most limit at the same time.
func each(count, limit int, f func(int) error) error {
	errs := make([]error, count)
	var group sync.WaitGroup
	slots := make(chan bool, limit)
	for i := range count {
		slots <- true
		group.Go(func() {
			errs[i] = f(i)
			<-slots
		})
	}
	group.Wait()
	return errors.Join(errs...)
}

// newPlatform builds the translator of the Go Web in the directory goweb.
func newPlatform(c *checker, dir, goweb string) (platform, error) {
	path, err := filepath.Abs(filepath.Join(goweb, "platform"))
	if err != nil {
		return platform{}, err
	}
	text, err := os.ReadFile(filepath.Join(path, "go.mod"))
	if err != nil {
		return platform{}, err
	}
	_, module, _ := strings.Cut(string(text), "module ")
	module, _, _ = strings.Cut(module, "\n")
	p := platform{c: c, dir: path, module: strings.TrimSpace(module), limit: usual}
	return p, p.build(filepath.Join(dir, "translate"), translateAll)
}

// build builds a program that translates pages.
func (p *platform) build(dir, main string) error {
	p.tool = filepath.Join(dir, "translate.exe")
	options, err := os.ReadFile(filepath.Join(p.dir, "emit", "page.go"))
	if err != nil {
		return err
	}
	divide := ""
	if strings.Contains(string(options), "\tDivided\n") {
		divide = divideAll
	}
	for name, text := range map[string]string{"translate.go": strings.Replace(translate, "DIVIDE", divide, 1), "main.go": main, "between/main.go": between, "go.mod": p.goMod("example.test/translate")} {
		if err := p.write(filepath.Join(dir, name), text); err != nil {
			return err
		}
	}
	name := "go"
	if runtime.GOOS == "windows" {
		name = "go.exe"
	}
	_, err1 := command(dir, usual, "go", "build", "-o", filepath.Join(dir, "between", name), "./between")
	_, err2 := command(dir, usual, "go", "build", "-o", p.tool, ".")
	return errors.Join(err1, err2)
}

// compareAll compares any number of pages, see compare. Go has to accept all of them. Otherwise the repair would take
// out what is wrong in them, and the rest would seem to be right.
func (p platform) compareAll(pages []sample, repair func(string, ...int) string) ([]answer, error) {
	answers := make([]answer, len(pages))
	err := each((len(pages)+batch-1)/batch, 3, func(i int) error {
		first := i * batch
		var codes []string
		for _, s := range pages[first:min(first+batch, len(pages))] {
			if errs := p.c.check(s.code).errs; len(errs) > 0 {
				return fmt.Errorf("Go doesn't accept the page %s: %w", s.name, errs[0])
			}
			codes = append(codes, s.code)
		}
		some, err := p.compare(codes, repair)
		copy(answers[first:], some)
		return err
	})
	return answers, err
}

// count counts the answers. Each list has a column.
func count(titles []string, lists ...[]answer) string {
	var b strings.Builder
	line := func(first string, cells ...string) {
		text := fmt.Sprintf("%-25s", first)
		for _, cell := range cells {
			text += fmt.Sprintf("  %-16s", cell)
		}
		b.WriteString(strings.TrimRight(text, " ") + "\n")
	}
	line("", titles...)
	for v := same; v <= wrong; v++ {
		var cells []string
		for _, list := range lists {
			n := 0
			for _, a := range list {
				if a.verdict == v {
					n++
				}
			}
			cells = append(cells, fmt.Sprint(n))
		}
		line(v.String(), cells...)
	}
	var cells []string
	for _, list := range lists {
		n := 0
		for _, a := range list {
			n += a.results
		}
		cells = append(cells, fmt.Sprint(n))
	}
	line("Results compared", cells...)
	return b.String()
}
