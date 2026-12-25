// Command WEB-010-old-libraries puts well-known libraries, old ones among them, on pages made with the Go Web
// Platform of this repository, and looks whether anything goes wrong because they have changed the browser's own
// functions. It needs Node.js 24, Chrome and the network.
//
//	go run .                fail if anything goes wrong that doesn't in result.txt
//	go run . -update        write result.txt, after asking for each function of the browser, too
//	go run . -only TEXT     only the libraries with this text in their name
//	go run . -program FILE  this program is Chrome
//	go run . -goweb DIR     ask the platform in DIR, such as another copy of the repository
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

func main() {
	update := flag.Bool("update", false, "write result.txt instead of comparing with it")
	only := flag.String("only", "", "only the libraries with this text in their name")
	program := flag.String("program", "", "Chrome's file")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	flag.Parse()
	work, err := os.MkdirTemp("", "WEB-010")
	if err == nil {
		err = run(work, *goweb, *program, *only, *update)
	}
	os.RemoveAll(work)
	if missing, ok := errors.AsType[*exec.ExitError](err); ok && missing.ExitCode() == 3 && os.Getenv("CI") == "" {
		return // Chrome isn't here, and node has said so
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(work, goweb, program, only string, update bool) error {
	platform, err := filepath.Abs(filepath.Join(goweb, "platform"))
	if err != nil {
		return err
	}
	scripts := filepath.Join(work, "scripts")
	names, err := get(scripts, only)
	if err != nil {
		return err
	}
	site, err := build(filepath.Join(work, "site"), platform)
	if err != nil {
		return err
	}
	small, functions, browser, err := programs(site, scripts, program, names, update)
	if err != nil {
		return err
	}
	pages, err := pages(work, goweb, scripts, program, names)
	if err != nil {
		return err
	}
	var text strings.Builder
	fmt.Fprintf(&text, "%s%s%s\n~ %s\n", small, pages, functions, browser)
	fmt.Print(&text)
	switch {
	case only != "":
		return nil
	case update:
		return os.WriteFile("result.txt", []byte(text.String()), 0o644)
	}
	recorded, err := os.ReadFile("result.txt")
	if err != nil {
		return err
	}
	worse, better := compare(string(recorded), text.String())
	for _, what := range better {
		fmt.Printf("Better than in result.txt: %s\n", what)
	}
	for _, what := range worse {
		fmt.Printf("WORSE than in result.txt: %s\n", what)
	}
	switch {
	case len(worse) > 0:
		return fmt.Errorf("%d things got worse", len(worse))
	case len(better) > 0:
		fmt.Println("\nNothing is worse than in result.txt. Write the new result with -update.")
	default:
		fmt.Println("This is the same as in result.txt.")
	}
	return nil
}

// build makes the program that serves the site in _site.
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

// programs asks what the small programs and the form give next to each library, and with each what happens when
// any one of the browser's functions is gone.
func programs(site, scripts, program string, names []string, each bool) (small, functions, browser string, err error) {
	args := []string{"run.mjs", site, scripts, program, fmt.Sprint(each)}
	for i := range names {
		args = append(args, file(i))
	}
	cmd := exec.Command("node", args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		fmt.Print(string(out))
		return "", "", "", fmt.Errorf("node: %w", err)
	}
	var said struct {
		Browser string
		Pages   []struct{ Script, Page, Result string }
		Needs   []struct{ Name, Result string }
	}
	if err := json.Unmarshal(out, &said); err != nil {
		return "", "", "", err
	}
	var text strings.Builder
	fmt.Fprintf(&text, "%d small programs and a page with a form, next to each library\n", len(said.Pages)/max(len(names), 1)-1)
	for i, name := range names {
		found := map[string][]string{}
		for _, p := range said.Pages {
			if p.Script == file(i) {
				found[p.Result] = append(found[p.Result], p.Page)
			}
		}
		text.WriteString(section(name, found))
	}
	if !each {
		return text.String(), "", said.Browser, nil
	}
	var gone strings.Builder
	found := map[string][]string{}
	for _, f := range said.Needs {
		found[f.Result] = append(found[f.Result], f.Name)
	}
	fmt.Fprintf(&gone, "\nThese pages call %d of the browser's functions. When another script has replaced one by a function that does nothing\n", len(said.Needs))
	for _, r := range []struct{ result, text string }{{"wrong", nobody}, {"told", told}, {"right", "nothing changes"}} {
		fmt.Fprintf(&gone, "  %s for %d: %s\n", r.text, len(found[r.result]), strings.Join(found[r.result], ", "))
	}
	return text.String(), gone.String(), said.Browser, nil
}

const (
	nobody = "nobody is told"
	told   = "the visitor is told"
)

// section says what goes wrong next to a library.
func section(library string, found map[string][]string) string {
	if len(found["wrong"])+len(found["told"]) == 0 {
		return fmt.Sprintf("  %-34snothing goes wrong\n", library)
	}
	text := "  " + library + "\n"
	for _, r := range []struct{ result, text string }{{"wrong", nobody}, {"told", told}} {
		if len(found[r.result]) > 0 {
			text += fmt.Sprintf("    %s: %s\n", r.text, strings.Join(found[r.result], "; "))
		}
	}
	return text
}

// pages uses the pages of WEB-002 next to each library.
func pages(work, goweb, scripts, program string, names []string) (string, error) {
	other := filepath.Join("..", "WEB-002-ordinary-pages")
	repository, err := filepath.Abs(goweb)
	if err != nil {
		return "", err
	}
	list := filepath.Join(work, "pages.json")
	if _, err := command(other, "go", "run", ".", "-goweb", repository, "-list", list); err != nil {
		return "", err
	}
	// The first is the empty script, which changes nothing.
	all := append([]string{nothing}, make([]string, len(names))...)
	for i := range names {
		all[i+1] = file(i)
	}
	results := make([]map[string]string, len(all))
	errs := make([]error, len(all))
	gate := make(chan bool, 3)
	var group sync.WaitGroup
	for i, script := range all {
		group.Go(func() {
			gate <- true
			defer func() { <-gate }()
			out, err := command(other, "node", "run.mjs", list, filepath.Join(work, "pages"+script), "chrome", program, "", filepath.Join(scripts, script))
			results[i], errs[i] = scenarios(out), err
		})
	}
	group.Wait()
	if err := errors.Join(errs...); err != nil {
		return "", err
	}
	var works []string
	for name, result := range results[0] {
		if result != "fails" && result != told && result != "by hand" {
			works = append(works, name)
		}
	}
	slices.Sort(works)
	var text strings.Builder
	fmt.Fprintf(&text, "\n%d ordinary pages and test apps that work alone, next to each library\n", len(works))
	for i, name := range names {
		found := map[string][]string{}
		for _, page := range works {
			switch now := results[i+1][page]; {
			case now == results[0][page]:
			case now == told:
				found["told"] = append(found["told"], page)
			case now == "by hand":
				found["by hand"] = append(found["by hand"], page)
			default:
				found["wrong"] = append(found["wrong"], page)
			}
		}
		text.WriteString(section(name, found))
		if list := found["by hand"]; len(list) > 0 {
			fmt.Fprintf(&text, "    the same page made by hand fails, too: %s\n", strings.Join(list, "; "))
		}
	}
	return text.String(), nil
}

// scenarios reads what the test of WEB-002 prints: "works" for each scenario, or whether the visitor is told that
// it doesn't, and for each test app how many of its checks pass.
func scenarios(text string) map[string]string {
	all := map[string]string{}
	last := ""
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		mark, name, ok := strings.Cut(strings.TrimPrefix(line, "  "), " ")
		switch name = strings.TrimSpace(name); {
		case !strings.HasPrefix(line, "  "):
		case strings.HasPrefix(line, "      "): // why the last one fails
			if strings.Contains(line, "(the page says that something is wrong)") {
				all[last] = told
			}
		case strings.HasSuffix(line, " right"):
			app, points, _ := strings.Cut(strings.TrimSpace(line), ": ")
			all[app] = points
		case ok && (mark == "works" || mark == "fails"):
			last = name
			all[name] = mark
		case ok && mark == "?":
			last = name
			all[name] = "by hand"
		}
	}
	return all
}

// compare says which things are told less clearly next to a library than in the recorded text, and which more
// clearly. Which functions page code calls changes all the time, so that part doesn't count.
func compare(recorded, now string) (worse, better []string) {
	// bad is 2 for each thing that goes wrong without a word, and 1 for what the visitor hears of.
	bad := func(text string) (map[string]int, []string) {
		all, names := map[string]int{}, []string{}
		part, library := "", ""
		for line := range strings.Lines(text) {
			line = strings.TrimRight(line, "\r\n")
			switch {
			case strings.HasPrefix(line, "    "):
				how, list, _ := strings.Cut(strings.TrimSpace(line), ": ")
				for _, what := range strings.Split(list, "; ") {
					name := library + ", " + part + ", " + what
					switch how {
					case nobody:
						all[name] = 2
					case told:
						all[name] = 1
					default:
						continue
					}
					names = append(names, name)
				}
			case strings.HasPrefix(line, "  "):
				library = strings.TrimSpace(strings.TrimSuffix(line, "nothing goes wrong"))
			case line != "":
				_, part, _ = strings.Cut(line, " ")
				part, _, _ = strings.Cut(part, ",")
			}
		}
		return all, names
	}
	old, names := bad(recorded)
	current, more := bad(now)
	for _, name := range more {
		if current[name] > old[name] {
			worse = append(worse, name)
		}
	}
	for _, name := range names {
		if current[name] < old[name] {
			better = append(better, name)
		}
	}
	return worse, better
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
