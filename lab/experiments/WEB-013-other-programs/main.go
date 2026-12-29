// Command WEB-013-other-programs lets programs that nobody asked for change pages that are made with the Go Web
// Platform of this repository. Some stand between a website and its visitors. Others are extensions of Firefox. What
// page code does has to be the same with each of them. It needs Node.js 24, Chrome or Firefox, and the network.
// Firefox needs geckodriver.
//
//	go run .                fail if anything is worse than in chrome.txt, firefox.txt or extended.txt
//	go run . -update        write these files, for the browsers that are here
//	go run . -browser NAME  only this one, chrome or firefox
//	go run . -extensions    only the extensions, and not the programs on the way
//	go run . -program FILE  this program is the browser, together with -browser or -extensions
//	go run . -only TEXT     only the ways or the extensions with this text in their name
//	go run . -goweb DIR     ask the platform in DIR, such as another copy of the repository
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	var t test
	extensions := flag.Bool("extensions", false, "only the extensions of Firefox, and not the programs on the way")
	flag.BoolVar(&t.update, "update", false, "write the results instead of comparing with them")
	browser := flag.String("browser", "", "chrome or firefox")
	flag.StringVar(&t.program, "program", "", "the browser's file")
	flag.StringVar(&t.only, "only", "", "only the ways or extensions with this text in their name")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	flag.Parse()
	browsers := []string{"chrome", "firefox"}
	if *browser != "" {
		browsers = []string{*browser}
	}
	work, err := os.MkdirTemp("", "WEB-013")
	if err == nil {
		t.platform, err = filepath.Abs(filepath.Join(*goweb, "platform"))
	}
	if err == nil && !*extensions {
		err = t.between(work, browsers)
	}
	if err == nil && (*extensions || *browser != "chrome") {
		err = t.extensions(work)
	}
	os.RemoveAll(work)
	if err == nil && t.worse > 0 {
		err = fmt.Errorf("%d results got worse", t.worse)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type test struct {
	platform, program, only string
	update                  bool
	worse                   int
}

// between sends visitors through the shop of WEB-011, with programs between them and the shop.
func (t *test) between(work string, browsers []string) error {
	folder := filepath.Join(work, "scripts") // the shop has scripts that nobody uses here
	if err := os.Mkdir(folder, 0o755); err != nil {
		return err
	}
	site, err := build(filepath.Join(work, "shop"), filepath.Join("..", "WEB-011-pages-in-one-document", "_site"), t.platform)
	if err != nil {
		return err
	}
	between := program(filepath.Join(work, "between"))
	if _, err := command("_between", "go", "build", "-o", between, "."); err != nil {
		return err
	}
	loader := filepath.Join(work, "rocket-loader.js")
	if err := get(rocketLoader, loader); err != nil {
		return err
	}
	for _, name := range browsers {
		if err := t.ask(name+".txt", changes, "between.mjs", site, folder, between, loader, name, t.program, t.only); err != nil {
			return err
		}
	}
	return nil
}

// extensions fills in a page in Firefox, with one extension at a time.
func (t *test) extensions(work string) error {
	site, err := build(filepath.Join(work, "club"), "_site", t.platform)
	if err != nil {
		return err
	}
	list, err := os.ReadFile("extensions.txt")
	if err != nil {
		return err
	}
	for line := range strings.Lines(string(list)) {
		words := strings.Fields(line)
		if len(words) < 3 || len(words[0]) != 64 || !strings.Contains(line, t.only) {
			continue
		}
		// The test says so when a file isn't there any more, and goes on with the others.
		if err := get(file{words[1], words[0]}, filepath.Join(work, words[0]+".xpi")); err != nil && !errors.Is(err, errGone) {
			return err
		}
	}
	return t.ask("extended.txt", []string{"with it"}, "extensions.mjs", site, work, t.program, t.only)
}

// ask runs a program with Node.js, and compares what it says with the file of an earlier run. That is a table with
// these columns.
func (t *test) ask(file string, columns []string, script string, args ...string) error {
	cmd := exec.Command("node", append([]string{script}, args...)...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	fmt.Printf("== %s\n\n%s\n", strings.TrimSuffix(file, ".txt"), out)
	if missing, ok := errors.AsType[*exec.ExitError](err); ok && missing.ExitCode() == 3 && os.Getenv("CI") == "" {
		return nil // this browser isn't here, and node has said so
	}
	if err != nil {
		return fmt.Errorf("%s: %w", script, err)
	}
	if t.update {
		return os.WriteFile(file, out, 0o644)
	}
	recorded, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	worse, better := compare(string(recorded), string(out), columns)
	for _, what := range better {
		fmt.Printf("Better than in %s: %s\n", file, what)
	}
	for _, what := range worse {
		fmt.Printf("WORSE than in %s: %s\n", file, what)
	}
	switch t.worse += len(worse); {
	case len(worse) > 0:
	case len(better) > 0:
		fmt.Printf("\nNothing is worse than in %s. Write the new result with -update.\n\n", file)
	default:
		fmt.Printf("This is the same as in %s.\n\n", file)
	}
	return nil
}

// build makes the program that serves the website in the folder from.
func build(dir, from, platform string) (string, error) {
	module, err := command(platform, "go", "list", "-m")
	if err != nil {
		return "", err
	}
	module = strings.TrimSpace(module)
	if err := os.CopyFS(dir, os.DirFS(from)); err != nil {
		return "", err
	}
	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".go" {
			return err
		}
		code, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(path, []byte(strings.ReplaceAll(string(code), "PLATFORM", module)), 0o644)
	})
	if err != nil {
		return "", err
	}
	mod := fmt.Sprintf("module example.test/site\n\ngo 1.26\n\ntool %s/cmd/goweb\n\nrequire %[1]s v0.0.0\n\nreplace %[1]s => %q\n", module, filepath.ToSlash(platform))
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
		return "", err
	}
	if _, err := command(dir, "go", "generate"); err != nil {
		return "", err
	}
	site := program(filepath.Join(dir, "site"))
	_, err = command(dir, "go", "build", "-o", site, ".")
	return site, err
}

func program(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func command(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var problems strings.Builder
	cmd.Stderr = &problems
	out, err := cmd.Output()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %w\n%s%s", name, strings.Join(args, " "), err, out, problems.String())
	}
	return string(out), nil
}
