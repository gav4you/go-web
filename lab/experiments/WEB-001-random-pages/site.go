package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

//go:embed site
var siteFiles embed.FS

// A website is a directory with all pages that do what they should, for browsers. Its own page runs them, and
// says which of them do something else there.
type website struct {
	dir     string
	lock    sync.Mutex
	pages   []string
	control result // what one of them does, see done
	from    string // which one
}

func (w *website) write(name string, v any) error {
	text, err := json.Marshal(v)
	return errors.Join(err, writeFile(filepath.Join(w.dir, name+".json"), string(text)))
}

var fileName = regexp.MustCompile(`^[\w-]+$`)

// add takes a page, if Go Web translates it.
func (w *website) add(s sample, a answer) error {
	if a.script == "" {
		return nil
	}
	name := strings.TrimPrefix(strings.TrimSuffix(s.name, ".go"), "page ")
	w.lock.Lock()
	defer w.lock.Unlock()
	page := struct {
		result
		Name string // for a person, if the files have another name
	}{result: a.web}
	if !fileName.MatchString(name) {
		name, page.Name = fmt.Sprintf("table-%05d", len(w.pages)+1), name
	}
	w.pages = append(w.pages, name)
	if len(a.web.Notes) > len(w.control.Notes) {
		w.control, w.from = a.web, name
	}
	return errors.Join(w.write("pages/"+name, page), writeFile(filepath.Join(w.dir, "pages", name+".js"), a.script))
}

// done writes the rest, with a page that has to differ: one with its last note changed.
func (w *website) done() error {
	if w.from == "" {
		return errors.New("there is no page with notes")
	}
	const control = "control"
	code, err := os.ReadFile(filepath.Join(w.dir, "pages", w.from+".js"))
	if err != nil {
		return err
	}
	changed := result{Notes: slices.Clone(w.control.Notes), Stopped: w.control.Stopped}
	changed.Notes[len(changed.Notes)-1] += "0"
	files, err := fs.Sub(siteFiles, "site")
	if err != nil {
		return err
	}
	slices.Sort(w.pages)
	return errors.Join(
		w.write("pages/"+control, changed),
		writeFile(filepath.Join(w.dir, "pages", control+".js"), string(code)),
		w.write("pages", map[string]any{"pages": w.pages, "control": control}),
		copyFiles(w.dir, files),
	)
}

func copyFiles(dir string, files fs.FS) error {
	return fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text, err := fs.ReadFile(files, name)
		return errors.Join(err, writeFile(filepath.Join(dir, name), string(text)))
	})
}
