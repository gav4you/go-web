package main

import (
	"archive/tar"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// An older version of the Go Web Platform, with known mistakes.
const older = "bc87d2379a48b788e54b359d81d48c60b7cd5415"

const (
	crash   = "the translator crashes"
	tooLong = "takes too long"
)

// The guide of the platform's translator names these limits. A page stops at them, where Go goes on.
var limits = []string{"doesn't fit the integer type", "not valid UTF-8", "slicing past the length", "can't know the bits of NaN", "Maximum call stack"}

//go:embed _translate/main.go
var translator string

// A platform is a version of the Go Web Platform with a program that asks it.
type platform struct {
	dir     string // its module
	path    string // the module's name, which can be another one in a later version
	program string
}

// newPlatform takes the platform from a copy of the repository.
func newPlatform(work, repo string) (*platform, error) {
	dir, err := filepath.Abs(filepath.Join(repo, "platform"))
	if err != nil {
		return nil, err
	}
	p := &platform{dir: dir, program: filepath.Join(work, "translate", "translate.exe")}
	path, err := command(p.dir, nil, "go", "list", "-m")
	if err != nil {
		return nil, err
	}
	p.path = strings.TrimSpace(path)
	tool := filepath.Dir(p.program)
	if err := write(filepath.Join(tool, "main.go"), strings.ReplaceAll(translator, "PLATFORM", p.path)); err != nil {
		return nil, err
	}
	if err := write(filepath.Join(tool, "go.mod"), p.mod("example.test/translate")); err != nil {
		return nil, err
	}
	_, err = command(tool, nil, "go", "build", "-o", p.program, ".")
	return p, err
}

// mod is a go.mod file for code that uses the platform.
func (p *platform) mod(name string) string {
	return fmt.Sprintf("module %s\n\ngo 1.26\n\nrequire %s v0.0.0\n\nreplace %s => %q\n", name, p.path, p.path, filepath.ToSlash(p.dir))
}

// get writes the platform's code at a commit into dir, without touching the files here, and returns dir.
func get(dir, commit string) (string, error) {
	if exec.Command("git", "cat-file", "-e", commit).Run() != nil {
		args := []string{"fetch", "--no-tags", "origin", commit}
		if shallow, err := exec.Command("git", "rev-parse", "--is-shallow-repository").Output(); err != nil {
			return "", fmt.Errorf("this needs the repository, not only its files: %w", err)
		} else if strings.TrimSpace(string(shallow)) == "true" {
			args = append(args, "--depth=1")
		}
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			return "", fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, out)
		}
	}
	// The paths of git archive start in the current directory, so it runs at the top.
	top, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", err
	}
	cmd := exec.Command("git", "archive", commit, "platform")
	cmd.Dir = strings.TrimSpace(string(top))
	files, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git archive: %w", err)
	}
	for r := tar.NewReader(bytes.NewReader(files)); ; {
		h, err := r.Next()
		if err == io.EOF {
			return dir, nil
		}
		if err != nil {
			return "", err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		name, err := filepath.Localize(h.Name)
		if err != nil {
			return "", err
		}
		text, err := io.ReadAll(r)
		if err != nil {
			return "", err
		}
		if err := write(filepath.Join(dir, name), string(text)); err != nil {
			return "", err
		}
	}
}

// A request is what the program in _translate reads.
type request struct {
	Dir    string
	Driver string
	Pages  []page
}

type page struct{ Path, Var, File string }

// translate asks for all pages of one module, in groups that work at the same time. It returns the
// reasons why each page was refused, or nothing for a page that was not. A crash or a page that takes
// too long only counts for the page where it happened, and then the rest goes on. When the time is
// over, what is left of a group takes too long.
func (p *platform) translate(dir, driver string, groups [][]page, limit time.Duration) (map[page][]string, error) {
	answers := map[page][]string{}
	var mu sync.Mutex
	err := parallel(len(groups), func(i int) error {
		rest := groups[i]
		ctx, stop := context.WithTimeout(context.Background(), limit)
		defer stop()
		for len(rest) > 0 {
			replies, message := p.ask(ctx, request{dir, driver, rest})
			mu.Lock()
			for i, r := range replies {
				answers[rest[i]] = r
			}
			rest = rest[len(replies):]
			switch {
			case len(rest) == 0:
			case ctx.Err() != nil:
				for _, q := range rest {
					answers[q] = []string{tooLong}
				}
				rest = nil
			case len(replies) > 0 || len(rest) == 1:
				answers[rest[0]] = []string{crash + ": " + message}
				rest = rest[1:]
			default: // it can't even read these packages together, so one after the other
				mu.Unlock()
				var single [][]page
				for _, q := range rest {
					single = append(single, []page{q})
				}
				more, err := p.translate(dir, driver, single, limit)
				if err != nil {
					return err
				}
				mu.Lock()
				for q, r := range more {
					answers[q] = r
				}
				rest = nil
			}
			mu.Unlock()
		}
		return nil
	})
	return answers, err
}

// ask runs the program once. It returns the replies that came, and the first line of what went wrong.
func (p *platform) ask(ctx context.Context, ask request) ([][]string, string) {
	input, err := json.Marshal(ask)
	if err != nil {
		return nil, err.Error()
	}
	cmd := exec.CommandContext(ctx, p.program)
	var problems bytes.Buffer
	cmd.Stdin, cmd.Stderr = bytes.NewReader(input), &problems
	out, _ := cmd.Output()
	var replies [][]string
	for d := json.NewDecoder(bytes.NewReader(out)); ; {
		var r struct{ Refused []string }
		if d.Decode(&r) != nil {
			break
		}
		replies = append(replies, r.Refused)
	}
	message, _, _ := strings.Cut(problems.String(), "\n")
	return replies, message
}

// parallel calls f for the numbers below n, as many at a time as there are processors.
func parallel(n int, f func(i int) error) error {
	errs := make([]error, n)
	gate := make(chan bool, runtime.NumCPU())
	var group sync.WaitGroup
	for i := range n {
		group.Go(func() {
			gate <- true
			defer func() { <-gate }()
			errs[i] = f(i)
		})
	}
	group.Wait()
	return errors.Join(errs...)
}

// command runs a program in dir and returns its output. env adds to the environment.
func command(dir string, env []string, name string, args ...string) (string, error) {
	out, _, err := timed(5*time.Minute, dir, env, name, args...)
	return out, err
}

// timed does the same within a limit, and also returns the error output.
func timed(limit time.Duration, dir string, env []string, name string, args ...string) (string, string, error) {
	ctx, stop := context.WithTimeout(context.Background(), limit)
	defer stop()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, problems bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &problems
	err := cmd.Run()
	if ctx.Err() != nil {
		err = errors.New("no answer in time")
	}
	if err != nil {
		err = fmt.Errorf("%s: %w\n%s", strings.Join(append([]string{name}, args[:min(1, len(args))]...), " "), err, problems.String())
	}
	return out.String(), problems.String(), err
}

func write(file, text string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(text), 0o644)
}
