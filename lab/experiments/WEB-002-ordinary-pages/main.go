// Command WEB-002-ordinary-pages makes small pages that do what ordinary websites do, each by hand in
// JavaScript and with the Go Web Platform of this repository, and uses them in Chrome, Firefox and Safari
// as a visitor does. It needs Node.js 24, and Firefox needs geckodriver.
//
//	go run .                fail if anything works less well than in chrome.txt, firefox.txt or safari.txt
//	go run . -update        write these files, for the browsers that are here
//	go run . -browser NAME  only this one
//	go run . -program FILE  this program is the browser, together with -browser
//	go run . -only TEXT     only the scenarios with this text in their name, without comparing
//	go run . -goweb DIR     ask the platform in DIR, such as another copy of the repository
//	go run . -list FILE     only write the pages into FILE, as run.mjs reads them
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
	"strconv"
	"strings"
)

//go:embed _pages/*.go _pages/*/*.go _pages/*/*.js _release/*.go _release/*/*.go _build/*.go
var files embed.FS

func main() {
	update := flag.Bool("update", false, "write the results instead of comparing with them")
	browser := flag.String("browser", "", "chrome, firefox or safari")
	program := flag.String("program", "", "the browser's file")
	only := flag.String("only", "", "only the scenarios with this text in their name")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	list := flag.String("list", "", "only write the pages into this file")
	flag.Parse()
	browsers := []string{"chrome", "firefox", "safari"}
	if *browser != "" {
		browsers = []string{*browser}
	}
	work, err := os.MkdirTemp("", "WEB-002")
	if err == nil && *list != "" {
		var pages string
		if pages, err = build(filepath.Join(work, "build"), *goweb); err == nil {
			err = write(*list, pages)
		}
	} else if err == nil {
		err = run(work, *goweb, browsers, *program, *only, *update)
	}
	os.RemoveAll(work)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(work, goweb string, browsers []string, program, only string, update bool) error {
	pages, err := build(filepath.Join(work, "build"), goweb)
	if err != nil {
		return err
	}
	list := filepath.Join(work, "pages.json")
	if err := write(list, pages); err != nil {
		return err
	}
	worse := 0
	for _, name := range browsers {
		cmd := exec.Command("node", "run.mjs", list, filepath.Join(work, name), name, program, only)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		text := string(out)
		fmt.Printf("== %s\n\n%s\n", name, text)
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
		file := name + ".txt"
		if update {
			if err := write(file, text); err != nil {
				return err
			}
			continue
		}
		recorded, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		down, up := compare(string(recorded), text)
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
		return fmt.Errorf("%d things got worse", worse)
	}
	return nil
}

var (
	scenario = regexp.MustCompile(`(?m)^  (works|fails|refused|-) +(.*?)\r?$`)
	app      = regexp.MustCompile(`(?m)^  (.*): (\d+) of \d+ right\r?$`)
)

// compare says what works less well than in the recorded text, and what works better. The platform gets
// better all the time, so only the first is a mistake.
func compare(recorded, now string) (worse, better []string) {
	// points has a number for each scenario and test app, and more is better.
	points := func(text string) (map[string]int, []string) {
		p, names := map[string]int{}, []string{}
		for _, m := range scenario.FindAllStringSubmatch(text, -1) {
			if names = append(names, m[2]); m[1] == "works" {
				p[m[2]] = 1
			}
		}
		for _, m := range app.FindAllStringSubmatch(text, -1) {
			names = append(names, m[1])
			p[m[1]], _ = strconv.Atoi(m[2])
		}
		return p, names
	}
	old, names := points(recorded)
	current, _ := points(now)
	for _, name := range names {
		if current[name] < old[name] {
			worse = append(worse, name)
		}
	}
	for name, n := range current {
		if n > old[name] {
			better = append(better, name)
		}
	}
	slices.Sort(better)
	return worse, better
}

// build turns all pages into JavaScript in dir, with the platform of the repository goweb.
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
	err = fs.WalkDir(files, ".", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text, err := files.ReadFile(file)
		if err != nil {
			return err
		}
		to := strings.TrimPrefix(strings.TrimPrefix(file, "_build/"), "_")
		return write(filepath.Join(dir, to), strings.ReplaceAll(string(text), "PLATFORM", path))
	})
	if err != nil {
		return "", err
	}
	mod := fmt.Sprintf("module example.test/build\n\ngo 1.26\n\nrequire %s v0.0.0\n\nreplace %s => %q\n", path, path, filepath.ToSlash(platform))
	if err := write(filepath.Join(dir, "go.mod"), mod); err != nil {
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
