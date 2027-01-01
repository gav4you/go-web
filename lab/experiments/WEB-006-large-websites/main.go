// Command WEB-006-large-websites builds websites with 10, 100 and 1,000 pages with the Go Web Platform of this
// repository, and looks how long that takes and how much code each page opens with.
//
//	go run .             fail if a page grows with its website, or if building takes much longer than it should
//	go run . -goweb DIR  ask the platform in DIR, such as another copy of the repository
package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	flag.Parse()
	work, err := os.MkdirTemp("", "WEB-006")
	if err == nil {
		err = run(work, *goweb)
	}
	os.RemoveAll(work)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(work, goweb string) error {
	platform, err := filepath.Abs(filepath.Join(goweb, "platform"))
	if err != nil {
		return err
	}
	name, err := command(platform, "go", "list", "-m")
	if err != nil {
		return err
	}
	path := strings.TrimSpace(name)
	tool := filepath.Join(work, "goweb.exe")
	if _, err := command(platform, "go", "build", "-o", tool, "./cmd/goweb"); err != nil {
		return err
	}
	fmt.Println("Pages  Functions  Bytes with which a page opens, compressed  A page that uses all shared functions")
	var first, last measure
	for i, n := range []int{10, 100, 1000} {
		dir := filepath.Join(work, fmt.Sprint(n))
		functions, err := website(dir, path, platform, n)
		if err != nil {
			return err
		}
		// The first time, Go also has to build its own packages, and nobody measures that.
		if i == 0 {
			if _, err := command(dir, tool, "build", "--out", "warm", "./..."); err != nil {
				return err
			}
		}
		var times [2]time.Duration
		for j := range times {
			start := time.Now()
			if _, err := command(dir, tool, "build", "--out", "static", "./..."); err != nil {
				return err
			}
			times[j] = time.Since(start)
		}
		m, err := look(filepath.Join(dir, "static"))
		if err != nil {
			return err
		}
		m.time = times[0]
		fmt.Printf("%5d  %9d  %37s  %36d\n", n, functions, fmt.Sprintf("%d to %d", m.min, m.max), m.all)
		fmt.Printf("~ %d pages were built in %.1f seconds, and again in %.1f\n", n, times[0].Seconds(), times[1].Seconds())
		// The name of a file has a digest of what is in it.
		for name, file := range last.files {
			if m.files[name] != file && name != everything {
				return fmt.Errorf("%s is another file in a website with %d pages", name, n)
			}
		}
		if last = m; i == 0 {
			first = m
		}
	}
	switch {
	case last.max > first.max+first.max/20:
		return fmt.Errorf("a page opens with %d bytes in a large website, and with %d in a small one", last.max, first.max)
	case last.all < 5*last.max:
		return errors.New("a page that uses everything has to be much larger. This test finds nothing")
	case last.time > time.Minute:
		return fmt.Errorf("1,000 pages took %.0f seconds", last.time.Seconds())
	}
	fmt.Println("\nA page doesn't grow with its website. The same page is the same file in all three.")
	return nil
}

// A measure has the bytes with which the ordinary pages of a website open, and the page that uses everything.
type measure struct {
	files         map[string]string // the code with which each page opens
	min, max, all int
	time          time.Duration // of the first build, in which Go compiles all packages, too
}

const everything = "everything"

func look(dir string) (measure, error) {
	var list struct {
		Pages map[string]struct{ Opening string }
	}
	text, err := os.ReadFile(filepath.Join(dir, "goweb.json"))
	if err != nil {
		return measure{}, err
	}
	if err := json.Unmarshal(text, &list); err != nil {
		return measure{}, err
	}
	m := measure{files: map[string]string{}}
	for name, page := range list.Pages {
		m.files[name] = page.Opening
		code, err := os.ReadFile(filepath.Join(dir, page.Opening))
		if err != nil {
			return m, err
		}
		var b bytes.Buffer
		w, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
		w.Write(code)
		w.Close()
		if name == everything {
			m.all = b.Len()
			continue
		}
		if m.min == 0 || b.Len() < m.min {
			m.min = b.Len()
		}
		m.max = max(m.max, b.Len())
	}
	return m, nil
}

// website writes a website with n pages, and says how many functions it has. Each page has code of its own, a
// dialog whose code can wait, and uses 5 of the functions that all pages share.
func website(dir, path, platform string, n int) (int, error) {
	fill := strings.NewReplacer("PLATFORM", path).Replace
	files := map[string]string{
		"go.mod": fmt.Sprintf("module example.test/large\n\ngo 1.26\n\nrequire %s v0.0.0\n\nreplace %s => %q\n", path, path, filepath.ToSlash(platform)),
	}
	var shared, all strings.Builder
	shared.WriteString(fill(sharedStart))
	all.WriteString(fill(everythingStart))
	for i := range n * 5 {
		fmt.Fprintf(&shared, sharedFunction, i, 'a'+rune(i%26), i+1)
		fmt.Fprintf(&all, "\ts.N += shared.Row%d(b, \"list\", nil, s.N)\n", i)
	}
	all.WriteString("}\n")
	files["shared/shared.go"] = shared.String()
	files["everything/everything.go"] = all.String()
	for i := range n {
		var b strings.Builder
		fmt.Fprintf(&b, fill(pageStart), i)
		for j := range 5 {
			fmt.Fprintf(&b, "\ts.N += shared.Row%d(b, \"list%d\", d.Items, step%d(s.N))\n", i*5+j, j, j)
		}
		b.WriteString("}\n")
		for j := range 5 {
			fmt.Fprintf(&b, pageStep, j, i+j)
		}
		fmt.Fprintf(&b, pageEnd, i)
		files[fmt.Sprintf("page%04d/page.go", i)] = b.String()
		files[fmt.Sprintf("page%04d/dialog%04d/dialog.go", i, i)] = fmt.Sprintf(fill(dialog), i)
	}
	for file, text := range files {
		file = filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return 0, err
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			return 0, err
		}
	}
	return n*5 + n*7 + 1, nil
}

const sharedStart = `// Package shared has what all pages share.
package shared

import (
	"strconv"
	"strings"

	"PLATFORM/web"
)
`

const sharedFunction = `
func Row%[1]d(b *web.Browser, id string, list []string, n int) int {
	total := n
	for i, x := range list {
		if strings.HasPrefix(x, "%[2]c") {
			total += len(x) * %[3]d
		}
		row := id + strconv.Itoa(i)
		b.Add(id, "li", row)
		b.SetText(row, x+" "+strconv.Itoa(total))
	}
	return total
}
`

const everythingStart = `// Package everything is a page that uses all shared functions.
package everything

import (
	"example.test/large/shared"
	"PLATFORM/web"
)

type State struct{ N int }

var Page = web.Page[State]{Open: open}

func open(s *State, b *web.Browser, start web.Start) {
`

const pageStart = `// Package page%04[1]d is a page.
package page%04[1]d

import (
	"encoding/json"

	"example.test/large/page%04[1]d/dialog%04[1]d"
	"example.test/large/shared"
	"PLATFORM/web"
)

type data struct{ Items []string }

func open(s *dialog%04[1]d.State, b *web.Browser, start web.Start) {
	var d data
	if json.Unmarshal([]byte(start.Data), &d) != nil {
		return
	}
	s.Items = d.Items
`

const pageStep = `
func step%d(n int) int {
	for i := range n {
		if i*i > n+%d {
			return i
		}
	}
	return n
}
`

const pageEnd = `
var Page = web.Page[dialog%04[1]d.State]{Open: open, Actions: []web.Action[dialog%04[1]d.State]{
	{Name: "ask", On: "click", ID: "ask", Do: dialog%04[1]d.Ask},
}}
`

const dialog = `// Package dialog%04[1]d has code that can wait until somebody needs it.
package dialog%04[1]d

import (
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct {
	N     int
	Items []string
}

func Ask(s *State, b *web.Browser, e web.Event) {
	b.SetText("dialog", strings.Join(s.Items, ", ")+": "+strconv.Itoa(s.N+%[1]d))
	for i := range s.N {
		if i%%7 == 3 {
			b.SetAttr("dialog", "data-"+strconv.Itoa(i), strings.Repeat("x", i))
		}
	}
	b.Show("dialog", true)
	b.Focus("dialog")
}
`

func command(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if failed, ok := errors.AsType[*exec.ExitError](err); ok {
		err = fmt.Errorf("%s: %w\n%s", name, err, failed.Stderr)
	}
	return string(out), err
}
