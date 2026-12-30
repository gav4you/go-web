package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
)

// oldVersion has some of the mistakes in testdata, and none of the others.
const oldVersion = "3d8921d33a9092921db25d825173ee9cae125cb5"

var oldMistakes = []string{
	"atoi-too-big-then-more.go", "compare-after-call.go", "constant-bytes.go", "constant-letters.go", "converted-next-to-call.go", "copy-behind-pointer.go",
	"deleted-next-to-call.go", "embedded-next-to-call.go", "embedded-replaced.go", "json-cycle-grows.go",
	"json-into-own-element.go", "left-replaced.go", "list-with-keys.go", "method-behind-pointer.go",
	"method-of-embedded.go", "method-of-pointer.go", "method-value.go", "nameless-structs.go", "package-counter.go", "planted.go",
	"text-next-to-call.go", "value-next-to-call.go",
}

// getOld writes the platform of the old version into dir, without touching the files here.
func getOld(dir string) error {
	// The paths of git archive start in the current directory, so it runs at the top.
	top, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return fmt.Errorf("this needs the repository, not only its files: %w", err)
	}
	git := func(args ...string) ([]byte, error) {
		cmd := exec.Command("git", args...)
		cmd.Dir = strings.TrimSpace(string(top))
		var errs strings.Builder
		cmd.Stderr = &errs
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, errs.String())
		}
		return out, nil
	}
	if _, err := git("cat-file", "-e", oldVersion); err != nil {
		if _, err := git("fetch", "--no-tags", "--depth=1", "origin", oldVersion); err != nil {
			return err
		}
	}
	files, err := git("archive", oldVersion, "platform")
	if err != nil {
		return err
	}
	for r := tar.NewReader(bytes.NewReader(files)); ; {
		h, err := r.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		name, err := filepath.Localize(h.Name)
		if err != nil {
			return err
		}
		text, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(dir, name), string(text)); err != nil {
			return err
		}
	}
}
