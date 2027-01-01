// Command WEB-015-release-on-two-servers puts a new version of a small shop on one of two servers, and looks what
// visitors see while each request goes to one of the two. It uses Chrome or Firefox, and needs Node.js 24. Firefox
// needs geckodriver.
//
//	go run .                 fail if clearly more visitors are told that a part is missing than in result.txt
//	go run . -update         write result.txt
//	go run . -visitors 1000  ask more of them, without comparing
//	go run . -browser NAME   chrome or firefox
//	go run . -program FILE   this program is the browser
//	go run . -goweb DIR      test the platform in DIR, such as another copy of the repository
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const visitors = 300 // for each share of the new server

func main() {
	update := flag.Bool("update", false, "write result.txt instead of comparing with it")
	browser := flag.String("browser", "chrome", "chrome or firefox")
	program := flag.String("program", "", "the browser's file")
	goweb := flag.String("goweb", filepath.Join("..", "..", ".."), "the Go Web Platform's repository")
	n := flag.Int("visitors", visitors, "how many visitors for each share of the new server")
	flag.Parse()
	work, err := os.MkdirTemp("", "WEB-015")
	if err == nil {
		err = run(work, *goweb, *browser, *program, *n, *update)
	}
	os.RemoveAll(work)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(work, goweb, browser, program string, n int, update bool) error {
	sites, err := build(filepath.Join(work, "site"), goweb)
	if err != nil {
		return err
	}
	sites["visitors"] = json.RawMessage(fmt.Sprint(n))
	text, err := json.Marshal(sites)
	if err != nil {
		return err
	}
	file := filepath.Join(work, "sites.json")
	if err := os.WriteFile(file, text, 0o644); err != nil {
		return err
	}
	cmd := exec.Command("node", "run.mjs", file, browser, program)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if failed, ok := errors.AsType[*exec.ExitError](err); ok && failed.ExitCode() == 3 && os.Getenv("CI") == "" {
		fmt.Printf("%s\n", out)
		return nil // the browser isn't here
	}
	if err != nil {
		return fmt.Errorf("%s%w", out, err)
	}
	var seen struct {
		Name    string
		Answers []visit
	}
	if err := json.Unmarshal(out, &seen); err != nil {
		return err
	}
	table, wrong := count(seen.Answers)
	fmt.Printf("%s\n~ %s\n\n", table, seen.Name)
	if wrong != "" {
		return errors.New(wrong)
	}
	if update {
		return os.WriteFile("result.txt", []byte(table), 0o644)
	}
	if n != visitors {
		return nil
	}
	recorded, err := os.ReadFile("result.txt")
	if err != nil {
		return err
	}
	return compare(string(recorded), table)
}

// build makes the shop of WEB-003 twice, each time as goweb build makes it when somebody publishes a new version,
// and returns the pages and files of both.
func build(dir, goweb string) (map[string]json.RawMessage, error) {
	platform, err := filepath.Abs(filepath.Join(goweb, "platform"))
	if err != nil {
		return nil, err
	}
	name, err := command(platform, "go", "list", "-m")
	if err != nil {
		return nil, err
	}
	path := strings.TrimSpace(string(name))
	source := os.DirFS(filepath.Join("..", "WEB-003-missing-code", "_site"))
	sites := map[string]json.RawMessage{}
	for _, version := range []struct {
		name    string
		changes *strings.Replacer
	}{
		{"old", strings.NewReplacer("PLATFORM", path)},
		{"fresh", strings.NewReplacer("PLATFORM", path, "One moment", "Please wait a moment", "Please write your name.", "Please tell us your name.")},
	} {
		err := fs.WalkDir(source, ".", func(file string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			text, err := fs.ReadFile(source, file)
			if err != nil {
				return err
			}
			target := filepath.Join(dir, filepath.FromSlash(file))
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			return os.WriteFile(target, []byte(version.changes.Replace(string(text))), 0o644)
		})
		if err != nil {
			return nil, err
		}
		mod := fmt.Sprintf("module example.test/site\n\ngo 1.26\n\nrequire %s v0.0.0\n\nreplace %s => %q\n", path, path, filepath.ToSlash(platform))
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o644); err != nil {
			return nil, err
		}
		if _, err := command(dir, "go", "generate", "."); err != nil {
			return nil, err
		}
		if sites[version.name], err = command(dir, "go", "run", "."); err != nil {
			return nil, err
		}
	}
	return sites, nil
}

func command(dir, name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if failed, ok := errors.AsType[*exec.ExitError](err); ok {
		err = fmt.Errorf("%s: %w\n%s", name, err, failed.Stderr)
	}
	return out, err
}
