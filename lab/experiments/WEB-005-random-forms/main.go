// Command WEB-005-random-forms makes random forms, and compares what page code gets from each with what the
// browser sends by itself. It uses the Go Web Platform of this repository in Chrome, Firefox and Safari, and
// needs Node.js 24. Firefox needs geckodriver.
//
//	go run .                400 new forms in every browser that is here
//	go run . -seed N        the same forms as in the run that printed this number
//	go run . -browser NAME  only chrome, firefox or safari
//	go run . -program FILE  this program is the browser, together with -browser
//	go run . -goweb DIR     test the platform in DIR, such as another copy of the repository
package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

//go:embed _site
var files embed.FS

func main() {
	browser := flag.String("browser", "", "chrome, firefox or safari")
	program := flag.String("program", "", "the browser's file")
	seed := flag.Int("seed", 1+rand.IntN(1<<30), "the number that the forms come from")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	flag.Parse()
	browsers := []string{"chrome", "firefox", "safari"}
	if *browser != "" {
		browsers = []string{*browser}
	}
	work, err := os.MkdirTemp("", "WEB-005")
	if err == nil {
		err = run(work, *goweb, browsers, *program, *seed)
	}
	os.RemoveAll(work)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(work, goweb string, browsers []string, program string, seed int) error {
	site := filepath.Join(work, "site.json")
	text, err := build(filepath.Join(work, "site"), goweb)
	if err == nil {
		err = write(site, text)
	}
	if err != nil {
		return err
	}
	var wrong []string
	for _, name := range browsers {
		cmd := exec.Command("node", "run.mjs", site, name, strconv.Itoa(seed), program)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		fmt.Printf("== %s\n\n%s\n", name, out)
		failed, ok := errors.AsType[*exec.ExitError](err)
		switch {
		case ok && failed.ExitCode() == 3:
			// GitHub's computers have all three, apart from Safari.
			if os.Getenv("CI") != "" && (name != "safari" || runtime.GOOS == "darwin") {
				return fmt.Errorf("%s has to be here", name)
			}
		case ok:
			wrong = append(wrong, name)
		case err != nil:
			return err
		}
	}
	if len(wrong) > 0 {
		return fmt.Errorf("this went wrong in %s. Repeat it with -seed %d", strings.Join(wrong, " and "), seed)
	}
	return nil
}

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
