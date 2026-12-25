// Command WEB-011-pages-in-one-document sends visitors through a small shop that is made with the Go Web Platform
// of this repository. Each takes the same way once while the browser loads every page, and once for each script that
// puts the next page into the document: Turbo and HTMX. Whatever they look at has to be the same. It needs Node.js
// 24, Chrome or Firefox, and the network. Firefox needs geckodriver.
//
//	go run .                fail if anything is worse than in chrome.txt or firefox.txt
//	go run . -update        write these files, for the browsers that are here
//	go run . -browser NAME  only this one
//	go run . -program FILE  this program is the browser, together with -browser
//	go run . -random N      take N random ways, and not 25
//	go run . -seed N        the random ways from number N on, such as 1000
//	go run . -only TEXT     only the ways with this text in their name, and what is different on each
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
	"strconv"
	"strings"
)

func main() {
	update := flag.Bool("update", false, "write the results instead of comparing with them")
	browser := flag.String("browser", "", "chrome or firefox")
	program := flag.String("program", "", "the browser's file")
	random := flag.Int("random", 25, "how many random ways to take")
	seed := flag.Int("seed", 1, "the number of the first random way")
	only := flag.String("only", "", "only the ways with this text in their name")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	flag.Parse()
	browsers := []string{"chrome", "firefox"}
	if *browser != "" {
		browsers = []string{*browser}
	}
	work, err := os.MkdirTemp("", "WEB-011")
	if err == nil {
		err = run(work, *goweb, browsers, *update, *program, strconv.Itoa(*random), strconv.Itoa(*seed), *only)
	}
	os.RemoveAll(work)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run lets run.mjs take the ways in each browser. It gets the last arguments as they are.
func run(work, goweb string, browsers []string, update bool, ways ...string) error {
	platform, err := filepath.Abs(filepath.Join(goweb, "platform"))
	if err != nil {
		return err
	}
	scripts := filepath.Join(work, "scripts")
	if err := get(scripts); err != nil {
		return err
	}
	site, err := build(filepath.Join(work, "site"), platform)
	if err != nil {
		return err
	}
	worse := 0
	for _, name := range browsers {
		cmd := exec.Command("node", append([]string{"run.mjs", site, scripts, name}, ways...)...)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		fmt.Printf("== %s\n\n%s\n", name, out)
		if missing, ok := errors.AsType[*exec.ExitError](err); ok && missing.ExitCode() == 3 && os.Getenv("CI") == "" {
			continue // this browser isn't here, and node has said so
		}
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		file := name + ".txt"
		if update {
			if err := os.WriteFile(file, out, 0o644); err != nil {
				return err
			}
			continue
		}
		recorded, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		down, up := compare(string(recorded), string(out))
		for _, what := range up {
			fmt.Printf("Better than in %s: %s\n", file, what)
		}
		for _, what := range down {
			fmt.Printf("WORSE than in %s: %s\n", file, what)
		}
		switch worse += len(down); {
		case len(down) > 0:
		case len(up) > 0:
			fmt.Printf("\nNothing is worse than in %s. Write the new result with -update.\n\n", file)
		default:
			fmt.Printf("This is the same as in %s, for all ways that stand there.\n\n", file)
		}
	}
	if worse > 0 {
		return fmt.Errorf("%d results got worse", worse)
	}
	return nil
}

// columns are the scripts that the last words of each line stand for.
var columns = []string{"Turbo", "HTMX with its extension for the head", "HTMX with all in the body", "HTMX with only the main part"}

// compare says which results are worse than in the recorded table, and which are better.
func compare(recorded, now string) (worse, better []string) {
	// table gives the results of each way, and the names in their order.
	table := func(text string) (map[string][]string, []string) {
		all, names := map[string][]string{}, []string{}
	lines:
		for line := range strings.Lines(text) {
			words := strings.Fields(line)
			if strings.HasPrefix(line, "~") || len(words) <= len(columns) {
				continue
			}
			results := words[len(words)-len(columns):]
			for _, result := range results {
				if bad(result) < 0 {
					continue lines
				}
			}
			name := strings.Join(words[:len(words)-len(columns)], " ")
			all[name] = results
			names = append(names, name)
		}
		return all, names
	}
	old, names := table(recorded)
	current, _ := table(now)
	for _, name := range names {
		for i, result := range current[name] {
			what := fmt.Sprintf("%s, %s: %s instead of %s", name, columns[i], result, old[name][i])
			switch before := bad(old[name][i]); {
			case bad(result) > before:
				worse = append(worse, what)
			case bad(result) < before:
				better = append(better, what)
			}
		}
	}
	return worse, better
}

// bad says how bad a result is, or -1 if it isn't one.
func bad(result string) int {
	switch result {
	case "same":
		return 0
	case "told":
		return 1
	case "SILENT":
		return 2
	}
	return -1
}

// build makes the program that serves the shop.
func build(dir, platform string) (string, error) {
	module, err := command(platform, "go", "list", "-m")
	if err != nil {
		return "", err
	}
	module = strings.TrimSpace(module)
	if err := os.CopyFS(dir, os.DirFS("_site")); err != nil {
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
	site := filepath.Join(dir, "site")
	if runtime.GOOS == "windows" {
		site += ".exe"
	}
	_, err = command(dir, "go", "build", "-o", site, ".")
	return site, err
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
