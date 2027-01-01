// Command WEB-008-deliberate-mistakes finds out what the tests of this repository would miss. It puts one small
// mistake after the other into the JavaScript that connects page code with the page, and runs the tests in
// Chrome until one of them fails. It needs Node.js 24. If Playwright isn't here, npm gets it.
//
//	go run .                    a hundredth of the mistakes, which takes some minutes
//	go run . -part 7/100        this part
//	go run . -part 1/1          all of them, which takes hours
//	go run . -part 1/1 -new     only those that no test noticed, or that are new
//	go run . -part 1/1 -all     also those that no test noticed. The others leave them out
//	go run . -tests WEB-017     only these tests look for the mistakes, such as new ones
//	go run . -update            write what comes out into result.txt
//	go run . -browser chromium  the browser that Playwright brings, and not the released one
//	go run . -program FILE      this program is the browser of the lab's own tests
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	part := flag.String("part", fmt.Sprintf("%d/100", 1+rand.IntN(100)), "which part of the mistakes, and of how many")
	fresh := flag.Bool("new", false, "only the mistakes that no test noticed, or that aren't in result.txt")
	all := flag.Bool("all", false, "also the mistakes that no test noticed")
	tests := flag.String("tests", "", "only these tests, such as WEB-017")
	update := flag.Bool("update", false, "write what comes out into result.txt")
	browser := flag.String("browser", "chrome", "chrome or chromium")
	program := flag.String("program", "", "the browser's file, for the lab's own tests")
	flag.Parse()
	work, err := os.MkdirTemp("", "WEB-008")
	if err == nil {
		which := ""
		if *fresh {
			which = "new"
		} else if *all {
			which = "all"
		}
		err = run(work, *part, *browser, *program, which, *tests, *update)
	}
	os.RemoveAll(work)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(work, part, browser, program, which, tests string, update bool) error {
	if err := copyTo(work, filepath.Join("..", "..", "..")); err != nil {
		return err
	}
	qa := filepath.Join(work, "qa")
	find := exec.Command("node", "-e", "require.resolve('playwright')")
	find.Dir = qa
	if find.Run() != nil {
		install := exec.Command("npm", "ci")
		install.Dir = qa
		if out, err := install.CombinedOutput(); err != nil {
			return fmt.Errorf("npm ci: %w\n%s", err, out)
		}
	}
	fmt.Printf("part %s of the mistakes\n\n", part)
	cmd := exec.Command("node", "--expose-internals", "run.mjs", work, part, "result.txt", browser, program, which, tests)
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	var now []string
	worse := 0
	for lines := bufio.NewScanner(out); lines.Scan(); {
		line := lines.Text()
		fmt.Println(line)
		if strings.HasPrefix(line, "WORSE") {
			worse++
		} else {
			now = append(now, line)
		}
	}
	if err := cmd.Wait(); err != nil {
		return err
	}
	noticed := 0
	for _, line := range now {
		if !strings.HasPrefix(line, nothing) {
			noticed++
		}
	}
	fmt.Printf("\nA test noticed %d of these %d mistakes.\n", noticed, len(now))
	if worse > 0 {
		return fmt.Errorf("%d mistakes were noticed before, and aren't any more", worse)
	}
	if !update {
		return nil
	}
	recorded, err := os.ReadFile("result.txt")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.WriteFile("result.txt", []byte(merge(string(recorded), now)), 0o644)
}

const nothing = "NOTHING"

// line is a line of result.txt: the test that noticed the mistake, the file, the line there, and the mistake.
var line = regexp.MustCompile(`^(.{22})  (\S+) (\d+): (.*)$`)

// merge puts new lines into the recorded text, in the place of those about the same mistakes.
func merge(recorded string, now []string) string {
	type entry struct {
		file, text string
		row        int
	}
	all := map[[2]string]entry{}
	for _, l := range slices.Concat(strings.Split(strings.ReplaceAll(recorded, "\r\n", "\n"), "\n"), now) {
		if m := line.FindStringSubmatch(l); m != nil {
			row, _ := strconv.Atoi(m[3])
			all[[2]string{m[2], m[4]}] = entry{m[2], l, row}
		}
	}
	list := make([]entry, 0, len(all))
	for _, e := range all {
		list = append(list, e)
	}
	slices.SortFunc(list, func(a, b entry) int {
		if a.file != b.file {
			return -strings.Compare(a.file, b.file) // web.js first
		}
		if a.row != b.row {
			return a.row - b.row
		}
		return strings.Compare(a.text[24:], b.text[24:])
	})
	var b strings.Builder
	for _, e := range list {
		b.WriteString(e.text + "\n")
	}
	return b.String()
}

// copyTo copies the repository's files, apart from those that Git leaves out. The copy uses the same Playwright.
func copyTo(dir, root string) error {
	list, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		return fmt.Errorf("git: %w", err)
	}
	for name := range strings.SplitSeq(strings.TrimSuffix(string(list), "\x00"), "\x00") {
		if err := copyFile(filepath.Join(dir, name), filepath.Join(root, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	modules, err := filepath.Abs(filepath.Join(root, "qa", "node_modules"))
	if err != nil {
		return err
	}
	if _, err := os.Stat(modules); err != nil {
		return nil // Node.js may find it somewhere else
	}
	return os.Symlink(modules, filepath.Join(dir, "qa", "node_modules"))
}

func copyFile(to, from string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}
