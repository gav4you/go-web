// Command WEB-003-missing-code builds a small website with the Go Web Platform of this repository, lets its
// files get lost in every way that we could think of, and looks whether the page tells its visitor. It uses
// Chrome, Firefox and Safari, and needs Node.js 24. Firefox needs geckodriver.
//
//	go run .                fail if the visitor hears less than in chrome.txt, firefox.txt or safari.txt
//	go run . -update        write these files, for the browsers that are here
//	go run . -browser NAME  only chrome, firefox or safari
//	go run . -program FILE  this program is the browser, together with -browser
//	go run . -only TEXT     only the accidents with this text in their name, without comparing
//	go run . -goweb DIR     test the platform in DIR, such as another copy of the repository
package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

//go:embed _site
var files embed.FS

func main() {
	update := flag.Bool("update", false, "write the results instead of comparing with them")
	browser := flag.String("browser", "", "chrome, firefox or safari")
	program := flag.String("program", "", "the browser's file")
	only := flag.String("only", "", "only the accidents with this text in their name")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	flag.Parse()
	browsers := []string{"chrome", "firefox", "safari"}
	if *browser != "" {
		browsers = []string{*browser}
	}
	work, err := os.MkdirTemp("", "WEB-003")
	if err == nil {
		err = run(work, *goweb, browsers, *program, *only, *update)
	}
	os.RemoveAll(work)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(work, goweb string, browsers []string, program, only string, update bool) error {
	site := filepath.Join(work, "site.json")
	text, err := build(filepath.Join(work, "site"), goweb)
	if err == nil {
		err = write(site, text)
	}
	if err != nil {
		return err
	}
	worse := 0
	for _, name := range browsers {
		cmd := exec.Command("node", "run.mjs", site, name, program, only)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		fmt.Printf("== %s\n\n%s\n", name, out)
		if failed, ok := errors.AsType[*exec.ExitError](err); ok && failed.ExitCode() == 3 {
			// GitHub's computers have all three, apart from Safari.
			if os.Getenv("CI") != "" && (name != "safari" || runtime.GOOS == "darwin") {
				return fmt.Errorf("%s has to be here", name)
			}
			continue
		}
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if only != "" {
			continue
		}
		if !strings.Contains(string(out), "when its code is gone: SILENT\n") {
			return fmt.Errorf("%s: a page that can't tell anything has to come out as silent. This test finds nothing", name)
		}
		file := name + ".txt"
		if update {
			if err := write(file, string(out)); err != nil {
				return err
			}
			continue
		}
		recorded, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		down, up := compare(string(recorded), string(out))
		for _, what := range down {
			fmt.Printf("WORSE than in %s: %s\n", file, what)
		}
		for _, what := range up {
			fmt.Printf("Better than in %s: %s\n", file, what)
		}
		switch worse += len(down); {
		case len(down) > 0:
		case len(up) > 0:
			fmt.Printf("\nNothing is worse than in %s. Write the new result with -update.\n\n", file)
		default:
			fmt.Printf("This is the same as in %s.\n\n", file)
		}
	}
	if worse > 0 {
		return fmt.Errorf("after %d accidents, the visitor hears less than before", worse)
	}
	return nil
}

var accident = regexp.MustCompile(`^  (.{41})(.*)`)

// compare says after which accidents visitors are worse off than in the recorded text, and after which better.
// The platform gets better all the time, so only the first is a mistake.
func compare(recorded, now string) (worse, better []string) {
	old, names := points(recorded)
	current, more := points(now)
	for _, name := range names {
		if current[name] < old[name] {
			worse = append(worse, name)
		}
	}
	for _, name := range more {
		if current[name] > old[name] {
			better = append(better, name)
		}
	}
	return worse, better
}

// points says for each accident how well the page serves its visitor then, and more is better.
func points(text string) (map[string]int, []string) {
	p, names, place := map[string]int{}, []string{}, ""
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		m := accident.FindStringSubmatch(line)
		if m == nil {
			place = line
			continue
		}
		name := place + ", " + strings.TrimSpace(m[1])
		names = append(names, name)
		// Whatever isn't in this list is silence, or a page that doesn't recover.
		p[name] = 1 + slices.IndexFunc([]*regexp.Regexp{late, told, works}, func(r *regexp.Regexp) bool { return r.MatchString(m[2]) })
	}
	return p, names
}

var (
	late  = regexp.MustCompile(`^it says so after \d+ seconds$`)
	told  = regexp.MustCompile(`^(it says so|the server hears of it)$`)
	works = regexp.MustCompile(`^(it works|the server hears of it, and the line in Go)$`)
)

// build makes the website in dir, with the platform of the repository goweb, and returns its files.
func build(dir, goweb string) (string, error) {
	platform, err := filepath.Abs(filepath.Join(goweb, "platform"))
	if err != nil {
		return "", err
	}
	name, err := command(platform, "go", "list", "-m")
	if err != nil {
		return "", err
	}
	path := strings.TrimSpace(name)
	err = fs.WalkDir(files, "_site", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text, err := files.ReadFile(file)
		if err != nil {
			return err
		}
		return write(filepath.Join(dir, strings.TrimPrefix(file, "_site/")), strings.ReplaceAll(string(text), "PLATFORM", path))
	})
	if err != nil {
		return "", err
	}
	mod := fmt.Sprintf("module example.test/site\n\ngo 1.26\n\nrequire %s v0.0.0\n\nreplace %s => %q\n", path, path, filepath.ToSlash(platform))
	if err := write(filepath.Join(dir, "go.mod"), mod); err != nil {
		return "", err
	}
	if _, err := command(dir, "go", "generate", "."); err != nil {
		return "", err
	}
	return command(dir, "go", "run", ".")
}

func command(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if failed, ok := errors.AsType[*exec.ExitError](err); ok {
		err = fmt.Errorf("%s: %w\n%s", name, err, failed.Stderr)
	}
	return string(out), err
}

func write(file, text string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(text), 0o644)
}
