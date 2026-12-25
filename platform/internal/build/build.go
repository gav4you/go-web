// Package build writes the page code of a project to a directory, from which
// package pages reads it.
package build

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/asset"
)

// A Page is one page that was translated.
type Page struct {
	Name string // that of its Go package
	Code *emit.Output
}

// Pages translates the pages of the packages that match the patterns. These are
// the patterns of the go command, relative to dir. Each package holds one page
// in its variable Page.
func Pages(dir string, opts emit.Options, patterns ...string) ([]Page, error) {
	prog, err := emit.Load(dir, patterns...)
	if err != nil {
		return nil, err
	}
	var list []Page
	paths := map[string]string{}
	for _, p := range prog.Packages() {
		if other, twice := paths[p.Name]; twice {
			return nil, fmt.Errorf("the packages %s and %s have the same name, and pages go by that name", other, p.Path)
		}
		paths[p.Name] = p.Path
		out, err := prog.Page(p.Path, "Page", opts)
		if err != nil {
			return nil, err
		}
		list = append(list, Page{p.Name, out})
	}
	return list, nil
}

// Files returns what has to be in the directory, by file name.
func Files(pages []Page) map[string][]byte {
	files := map[string][]byte{}
	list := asset.List{}
	for _, p := range pages {
		add := func(name, code string) string {
			f := asset.New(name+".js", "", []byte(code), "").Fix()
			files[f.Path] = f.Data
			return f.Path
		}
		c := asset.Code{Opening: add(p.Name, p.Code.Modules[0].Code)}
		for _, m := range p.Code.Modules[1:] {
			if c.Later == nil {
				c.Later = map[string]string{}
			}
			c.Later[m.Name] = add(p.Name+"-"+m.Name, m.Code)
		}
		list[p.Name] = c
	}
	text, _ := json.MarshalIndent(list, "", "\t") // strings can always be written
	files[asset.ListName] = append(text, '\n')
	return files
}

// Write puts the files into a directory. It removes those of the last build that
// are not needed any more, and leaves everything else in the directory alone.
func Write(dir string, files map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	old, err := last(dir)
	if err != nil {
		return err
	}
	// The list comes last, so that it only ever names files that are there.
	for name, data := range files {
		if name != asset.ListName {
			if err := put(dir, name, data); err != nil {
				return err
			}
		}
	}
	if err := put(dir, asset.ListName, files[asset.ListName]); err != nil {
		return err
	}
	for _, name := range old {
		if files[name] == nil {
			if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
	}
	return nil
}

// Check returns an error if Write would change something in the directory.
func Check(dir string, files map[string][]byte) error {
	old, err := last(dir)
	if err != nil {
		return err
	}
	var wrong []string
	for name, data := range files {
		if now, err := os.ReadFile(filepath.Join(dir, name)); err != nil || !bytes.Equal(now, data) {
			wrong = append(wrong, name)
		}
	}
	for _, name := range old {
		if _, err := os.Stat(filepath.Join(dir, name)); files[name] == nil && err == nil {
			wrong = append(wrong, name)
		}
	}
	if len(wrong) > 0 {
		slices.Sort(wrong)
		return fmt.Errorf("%s doesn't fit the page code any more (%s). Run goweb build", dir, strings.Join(slices.Compact(wrong), ", "))
	}
	return nil
}

// ours is what the names of files look like that Files makes.
var ours = regexp.MustCompile(`^[^/\\]+-[0-9a-f]{16}\.js$`)

// last returns the files with page code that the last build put into a directory.
func last(dir string) ([]string, error) {
	path := filepath.Join(dir, asset.ListName)
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var list asset.List
	if err := json.Unmarshal(text, &list); err != nil {
		return nil, fmt.Errorf("%s is not from goweb build: %w", path, err)
	}
	var names []string
	add := func(name string) {
		if ours.MatchString(name) {
			names = append(names, name)
		}
	}
	for _, c := range list {
		add(c.Opening)
		for _, name := range c.Later {
			add(name)
		}
	}
	return names, nil
}

// put writes a file at once, unless it is there already.
func put(dir, name string, data []byte) error {
	path := filepath.Join(dir, name)
	if now, err := os.ReadFile(path); err == nil && bytes.Equal(now, data) {
		return nil
	}
	f, err := os.CreateTemp(dir, ".goweb-*")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	err = errors.Join(err, f.Chmod(0o644), f.Close())
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}
