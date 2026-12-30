// Command WEB-017-promises tries what the guide and package web promise in moments that no other test looks at,
// in Chrome, Firefox and Safari. It needs Node.js 24. Firefox needs geckodriver.
//
//	go run .                fail if fewer promises are kept than in chrome.txt, firefox.txt or safari.txt, or if
//	                        a check doesn't notice the mistake that belongs to it
//	go run . -update        write these files, for the browsers that are here
//	go run . -mistakes      only put the mistakes into the platform, one after the other
//	go run . -browser NAME  only chrome, firefox or safari
//	go run . -program FILE  this program is the browser, together with -browser
//	go run . -only TEXT     only the promises with this text in their name, without comparing
//	go run . -goweb DIR     test the platform in DIR, such as another copy of the repository
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"maps"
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
	mistakes := flag.Bool("mistakes", false, "put mistakes into the platform, which the checks have to notice")
	browser := flag.String("browser", "", "chrome, firefox or safari")
	program := flag.String("program", "", "the browser's file")
	only := flag.String("only", "", "only the promises with this text in their name")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	flag.Parse()
	browsers := []string{"chrome", "firefox", "safari"}
	if *browser != "" {
		browsers = []string{*browser}
	}
	work, err := os.MkdirTemp("", "WEB-017")
	if err == nil {
		if !*mistakes {
			err = run(work, *goweb, browsers, *program, *only, *update)
		}
		if err == nil && (*mistakes || flag.NFlag() == 0) {
			err = control(work, *goweb, browsers[0], *program, *only)
		}
	}
	os.RemoveAll(work)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// A Site is what the website's own program prints. With a mistake, it also has the numbers of the promise and of
// the mistake in promises.mjs.
type Site struct {
	Files   json.RawMessage
	Promise *int `json:",omitempty"`
	Mistake *int `json:",omitempty"`
}

func run(work, goweb string, browsers []string, program, only string, update bool) error {
	platform, err := filepath.Abs(filepath.Join(goweb, "platform"))
	if err != nil {
		return err
	}
	text, err := build(filepath.Join(work, "site"), platform)
	if err != nil {
		return err
	}
	worse := 0
	for _, name := range browsers {
		out, err := try(work, []Site{{Files: json.RawMessage(text)}}, name, program, only)
		fmt.Printf("== %s\n\n%s\n", name, out)
		if errors.Is(err, errMissing) {
			// GitHub's computers have all three, apart from Safari.
			if os.Getenv("CI") != "" && (name != "safari" || runtime.GOOS == "darwin") {
				return fmt.Errorf("%s has to be here", name)
			}
			continue
		}
		if err != nil {
			return err
		}
		if only != "" {
			continue
		}
		file := name + ".txt"
		if update {
			if err := write(file, out); err != nil {
				return err
			}
			continue
		}
		recorded, err := os.ReadFile(file) // nothing, if nobody has written it yet
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		down, up := compare(string(recorded), out)
		for _, what := range down {
			fmt.Printf("WORSE than in %s: %s\n", file, what)
		}
		for _, what := range up {
			fmt.Printf("Better than in %s: %s\n", file, what)
		}
		if worse += len(down); len(down)+len(up) == 0 {
			fmt.Printf("This is the same as in %s.\n\n", file)
		}
	}
	if worse > 0 {
		return fmt.Errorf("%d promises were kept before, and aren't any more", worse)
	}
	return nil
}

// control builds the website once for each mistake, with a copy of the platform that has it.
func control(work, goweb, browser, program, only string) error {
	list, err := command(".", "node", "run.mjs")
	if err != nil {
		return err
	}
	var mistakes []struct {
		Promise, Mistake int
		File, From, To   string
	}
	if err := json.Unmarshal([]byte(list), &mistakes); err != nil {
		return err
	}
	// The place of the copy stays the same, so Go builds only again what has changed.
	platform := filepath.Join(work, "platform")
	if err := copyTo(platform, filepath.Join(goweb, "platform")); err != nil {
		return err
	}
	site := filepath.Join(work, "site")
	again := func() (string, error) {
		if err := os.RemoveAll(site); err != nil {
			return "", err
		}
		return build(site, platform)
	}
	text, err := again()
	if err != nil {
		return err
	}
	sites := []Site{{Files: json.RawMessage(text)}}
	for _, m := range mistakes {
		file := filepath.Join(platform, filepath.FromSlash(m.File))
		text, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		// The platform may have changed there since.
		if n := strings.Count(string(text), m.From); n != 1 {
			fmt.Printf("%s has %d places with %q. Change this mistake in promises.mjs\n\n", m.File, n, m.From)
			continue
		}
		if err := write(file, strings.Replace(string(text), m.From, m.To, 1)); err != nil {
			return err
		}
		out, err := again()
		if err != nil {
			return fmt.Errorf("with %q in %s: %w", m.To, m.File, err)
		}
		if err := write(file, string(text)); err != nil {
			return err
		}
		sites = append(sites, Site{json.RawMessage(out), &m.Promise, &m.Mistake})
	}
	out, err := try(work, sites, browser, program, only)
	fmt.Println(out)
	if err != nil {
		return err
	}
	if n := strings.Count(out, "\n  MISSED "); n > 0 {
		return fmt.Errorf("%d mistakes were not noticed", n)
	}
	return nil
}

var errMissing = errors.New("the browser isn't here")

// try visits the websites in a browser.
func try(work string, sites []Site, browser, program, only string) (string, error) {
	text, err := json.Marshal(sites)
	if err != nil {
		return "", err
	}
	file := filepath.Join(work, "sites.json")
	if err := write(file, string(text)); err != nil {
		return "", err
	}
	cmd := exec.Command("node", "run.mjs", file, browser, program, only)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if failed, ok := errors.AsType[*exec.ExitError](err); ok && failed.ExitCode() == 3 {
		err = errMissing
	} else if err != nil {
		err = fmt.Errorf("%s: %w", browser, err)
	}
	return string(out), err
}

var line = regexp.MustCompile(`^  (kept|BROKEN|-) +(.*)$`)

// compare says which promises are broken that were kept in the recorded text, and the other way round. The
// platform gets better all the time, so only the first is a mistake.
func compare(recorded, now string) (worse, better []string) {
	before := map[string]string{}
	for l := range strings.Lines(recorded) {
		if m := line.FindStringSubmatch(strings.TrimRight(l, "\r\n")); m != nil {
			before[m[2]] = m[1]
		}
	}
	for l := range strings.Lines(now) {
		m := line.FindStringSubmatch(strings.TrimRight(l, "\r\n"))
		switch {
		case m == nil:
		case before[m[2]] == "kept" && m[1] == "BROKEN":
			worse = append(worse, m[2])
		case before[m[2]] != "kept" && m[1] == "kept":
			better = append(better, m[2])
		}
		if m != nil {
			delete(before, m[2])
		}
	}
	for _, name := range slices.Sorted(maps.Keys(before)) {
		if before[name] == "kept" {
			worse = append(worse, name+", which isn't tried any more")
		}
	}
	return worse, better
}

// build makes the website in dir with a platform, and returns its files.
func build(dir, platform string) (string, error) {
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

// copyTo copies the platform, without what its builds have left there.
func copyTo(to, from string) error {
	return filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name == "out" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return write(filepath.Join(to, name), string(text))
	})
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
