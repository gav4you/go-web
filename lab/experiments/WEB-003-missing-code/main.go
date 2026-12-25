// Command WEB-003-missing-code builds a small website with the Go Web Platform of this repository, lets its
// files get lost in every way that we could think of, and looks whether the page tells its visitor. It uses
// Chrome, Firefox and Safari, and needs Node.js 24. Firefox needs geckodriver.
//
//	go run .                compare every browser that is here with result.txt
//	go run . -update        write result.txt, with one of them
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
	"runtime"
	"strings"
)

//go:embed _site
var files embed.FS

func main() {
	update := flag.Bool("update", false, "write result.txt instead of comparing with it")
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
	different := []string{}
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
		if update {
			return write("result.txt", string(out))
		}
		recorded, err := os.ReadFile("result.txt")
		if err != nil {
			return err
		}
		if exact(string(recorded)) != exact(string(out)) {
			different = append(different, name)
		}
	}
	if len(different) > 0 {
		return fmt.Errorf("this is NOT the recorded result, in %s", strings.Join(different, " and "))
	}
	if only == "" {
		fmt.Println("This is the recorded result.")
	}
	return nil
}

// exact is the text without the lines that start with ~, because they change with the browser.
func exact(text string) string {
	var out strings.Builder
	for line := range strings.Lines(strings.ReplaceAll(text, "\r\n", "\n")) {
		if !strings.HasPrefix(line, "~ ") {
			out.WriteString(line)
		}
	}
	return out.String()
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
