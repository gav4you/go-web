// Command WEB-009-usual-mistakes makes the usual mistakes of somebody who starts with the Go Web Platform of this
// repository, one at a time, and looks who tells them. It needs Node.js 24 and Chrome.
//
//	go run .                 fail if a mistake is told less clearly than in result.txt
//	go run . -update         write result.txt
//	go run . -v              also print what is said
//	go run . -only TEXT      only the mistakes with this text in their name
//	go run . -program FILE   this program is Chrome
//	go run . -goweb DIR      ask the platform in DIR, such as another copy of the repository
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

func main() {
	update := flag.Bool("update", false, "write result.txt instead of comparing with it")
	verbose := flag.Bool("v", false, "print what is said, too")
	only := flag.String("only", "", "only the mistakes with this text in their name")
	program := flag.String("program", "", "Chrome's file")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	flag.Parse()
	work, err := os.MkdirTemp("", "WEB-009")
	if err == nil {
		err = run(work, *goweb, *program, *only, *update, *verbose)
	}
	os.RemoveAll(work)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(work, goweb, program, only string, update, verbose bool) error {
	platform, err := filepath.Abs(filepath.Join(goweb, "platform"))
	if err != nil {
		return err
	}
	tool := filepath.Join(work, "goweb")
	if runtime.GOOS == "windows" {
		tool += ".exe"
	}
	build := exec.Command("go", "build", "-o", tool, "./cmd/goweb")
	build.Dir = platform
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("goweb: %w\n%s", err, out)
	}
	cmd := exec.Command("node", "run.mjs", platform, tool, program, only)
	cmd.Stderr = os.Stderr
	cmd.Env = os.Environ()
	if verbose {
		cmd.Env = append(cmd.Env, "VERBOSE=1")
	}
	out, err := cmd.Output()
	fmt.Println(string(out))
	if failed, ok := errors.AsType[*exec.ExitError](err); ok && failed.ExitCode() == 3 && os.Getenv("CI") == "" {
		return nil // Chrome isn't here
	}
	if err != nil {
		return fmt.Errorf("node: %w", err)
	}
	switch {
	case only != "" || verbose:
		return nil
	case update:
		return os.WriteFile("result.txt", out, 0o644)
	}
	recorded, err := os.ReadFile("result.txt")
	if err != nil {
		return err
	}
	worse, better := compare(string(recorded), string(out))
	for _, what := range better {
		fmt.Printf("Better than in result.txt: %s\n", what)
	}
	for _, what := range worse {
		fmt.Printf("WORSE than in result.txt: %s\n", what)
	}
	switch {
	case len(worse) > 0:
		return fmt.Errorf("%d mistakes are told less clearly than before", len(worse))
	case len(better) > 0:
		fmt.Println("\nNothing is worse than in result.txt. Write the new result with -update.")
	default:
		fmt.Println("This is the same as in result.txt.")
	}
	return nil
}

var line = regexp.MustCompile(`^  (.{58})(.*?)\r?\n$`)

// compare says which mistakes are told less clearly than in the recorded text, and which more clearly. The
// platform gets better all the time, so only the first is a mistake.
func compare(recorded, now string) (worse, better []string) {
	// clear is 2 for a mistake that somebody tells or that makes no difference, and 0 for silence.
	clear := func(text string) (map[string]int, []string) {
		n, names, area := map[string]int{}, []string{}, ""
		for l := range strings.Lines(text) {
			m := line.FindStringSubmatch(l)
			if m == nil {
				area = strings.TrimSpace(l)
				continue
			}
			name := area + ", " + strings.TrimSpace(m[1])
			names = append(names, name)
			switch {
			case strings.HasPrefix(m[2], "NOBODY"):
				n[name] = 0
			case strings.HasSuffix(m[2], "but not what it is"):
				n[name] = 1
			default:
				n[name] = 2
			}
		}
		return n, names
	}
	old, names := clear(recorded)
	current, more := clear(now)
	for _, name := range names {
		if n, ok := current[name]; !ok || n < old[name] {
			worse = append(worse, name)
		}
	}
	for _, name := range more {
		if n, ok := old[name]; !ok || n < current[name] {
			better = append(better, name)
		}
	}
	return worse, better
}
