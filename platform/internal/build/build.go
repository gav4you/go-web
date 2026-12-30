// Package build writes the page code of a project to a directory, from which
// package pages reads it.
package build

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"go/version"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/gav4you/go-web/platform/emit"
	"github.com/gav4you/go-web/platform/internal/asset"
)

// A Page is one page that was translated.
type Page struct {
	Name string // that of its Go package
	Code *emit.Output
	From *emit.Program
}

// Pages translates the pages of the packages that match the patterns. These are
// the patterns of the go command, relative to dir. Each package holds one page
// in its variable Page. A pattern with "..." can also match packages without one,
// such as a server or the parts of a page.
func Pages(dir string, opts emit.Options, patterns ...string) ([]Page, error) {
	asked := strings.Join(patterns, " ")
	all := !strings.Contains(asked, "...")
	if !all {
		var err error
		if patterns, err = emit.Find(dir, patterns...); err != nil {
			return nil, err
		}
	}
	var list []Page
	if len(patterns) > 0 {
		prog, err := emit.Load(dir, patterns...)
		var names []string
		if err != nil {
			// A server embeds the directory that this build is about to write. If its
			// package was asked for by mistake, the error only names that directory.
			names, _ = emit.Names(dir, patterns...)
		} else {
			for _, p := range prog.Packages() {
				names = append(names, p.Name)
			}
		}
		if slices.Contains(names, "main") {
			return nil, fmt.Errorf("%s has package main, which is a program. Page code needs its own package, in a folder such as ./landing", asked)
		}
		if err != nil {
			return nil, err
		}
		paths := map[string]string{}
		for _, p := range prog.Packages() {
			if !all && !prog.HasPage(p.Path, "Page") {
				continue
			}
			if other, twice := paths[p.Name]; twice {
				return nil, fmt.Errorf("the packages %s and %s have the same name, and pages go by that name", other, p.Path)
			}
			paths[p.Name] = p.Path
			out, err := prog.Page(p.Path, "Page", opts)
			if err != nil {
				return nil, err
			}
			list = append(list, Page{p.Name, out, prog})
		}
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("no package in %s has a page: a variable Page of the type web.Page", asked)
	}
	return list, nil
}

//go:embed hints.js
var hints string

// comments are lines of their own in hints.js.
var comments = regexp.MustCompile(`(?m)^\s*(//.*)?\n`)

// Files returns the files with the code of the pages and their source maps by
// name, and the list of those with code.
func Files(pages []Page) (map[string][]byte, *asset.List) {
	f := asset.New("hints.js", "text/javascript", []byte(comments.ReplaceAllString(hints, "")), "").Fix()
	files := map[string][]byte{f.Path: f.Data}
	list := &asset.List{Version: asset.Version, Pages: map[string]asset.Names{}, Hints: f.Path, Go: version.Lang(runtime.Version())}
	var from *emit.Program
	for _, p := range pages {
		add := func(name string, m *emit.Module) string {
			f, source := asset.Code(name+".js", m.Code, m.Map, "")
			files[f.Path], files[source.Path] = f.Data, source.Data
			return f.Path
		}
		c := asset.Names{Opening: add(p.Name, p.Code.Modules[0]), Forms: p.Code.Forms}
		for _, m := range p.Code.Modules[1:] {
			if c.Later == nil {
				c.Later = map[string]string{}
			}
			c.Later[m.Name] = add(p.Name+"-"+path.Base(m.Name), m)
		}
		list.Pages[p.Name] = c
		if p.From == from { // all pages of one call of Pages
			continue
		}
		from = p.From
		module, sources := from.Sources()
		list.Module, list.Sources = module, map[string]string{}
		for name, data := range sources {
			list.Sources[name] = asset.Source(data)
		}
		list.Others = from.Others()
	}
	return files, list
}

// Write puts the code of the pages into a directory, and returns the list that is
// there then.
//
// The files of the last release stay for some days after new ones took their
// place, because a page that is open can still ask for them. The last release is
// what the last commit in git has. Where git doesn't know the directory, it is
// what was there before. The files of builds in between go away. Everything else
// in the directory stays as it is.
func Write(dir string, pages []Page, days int) (*asset.List, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	here, err := last(dir)
	if err != nil {
		return nil, err
	}
	files, list := Files(pages)
	if here.Go != "" && reflect.DeepEqual(here.Pages, list.Pages) {
		list.Go = here.Go // another version of Go makes the same files
	}
	released := committed(dir)
	if len(released) == 0 {
		released = []*asset.List{here}
	}
	now := time.Now().UTC()
	today, limit := now.Format(time.DateOnly), now.AddDate(0, 0, -days).Format(time.DateOnly)
	list.Earlier = map[string]string{}
	for _, old := range released {
		if days > 0 && len(released) == 1 && reflect.DeepEqual(old.Pages, list.Pages) {
			// No code has changed, so nothing does. A build server that looks for changes
			// after go generate would otherwise find some when the days are over.
			limit = ""
		}
		for name, since := range replaced(old) {
			since = cmp.Or(since, here.Earlier[name], today)
			if files[name] == nil && since > limit {
				list.Earlier[name] = max(since, list.Earlier[name])
			}
		}
	}
	for name := range list.Earlier {
		if _, err := asset.Read(os.DirFS(dir), name); err == nil {
			continue
		}
		// Someone emptied the directory before this build.
		for _, commit := range commits {
			if data, err := show(dir, commit, name); err == nil && asset.Fits(name, data) {
				files[name] = data
				if lines, err := show(dir, commit, name+".map"); err == nil {
					files[name+".map"] = lines
				}
			}
		}
		if files[name] == nil {
			delete(list.Earlier, name)
		}
	}

	for name, data := range files {
		if err := put(dir, name, data); err != nil {
			return nil, err
		}
	}
	// The list comes last, so that it only ever names files that are there.
	text, err := json.MarshalIndent(list, "", "\t")
	if err != nil {
		return nil, err
	}
	if err := put(dir, asset.ListName, append(text, '\n')); err != nil {
		return nil, err
	}
	for _, old := range append(released, here) {
		all := replaced(old)
		if asset.IsCode(old.Hints) {
			all[old.Hints] = ""
		}
		for name := range all {
			if files[name] != nil || list.Earlier[name] != "" {
				continue
			}
			for _, name := range []string{name, name + ".map"} {
				if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return nil, err
				}
			}
		}
	}
	return list, nil
}

// Check returns an error if the directory doesn't have the code of the pages, or
// not all the files of earlier versions that it lists. If another version of Go made
// it, Check only looks whether the sources are still the same.
func Check(dir string, pages []Page) error {
	here, err := last(dir)
	if err != nil {
		return err
	}
	files, list := Files(pages)
	var wrong []string
	if here.Version != list.Version || here.Hints != list.Hints || !reflect.DeepEqual(here.Pages, list.Pages) {
		wrong = append(wrong, asset.ListName)
	}
	for name, data := range files {
		now, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(now, data) && !bytes.Equal(bytes.ReplaceAll(now, []byte("\r\n"), []byte("\n")), data) { // see asset.Read
			wrong = append(wrong, name)
		}
	}
	for name := range here.Earlier {
		if _, err := asset.Read(os.DirFS(dir), name); err != nil && files[name] == nil {
			wrong = append(wrong, name)
		}
	}
	if here.Go != "" && here.Go != list.Go && here.Version == list.Version && here.Module == list.Module && maps.Equal(here.Sources, list.Sources) && maps.EqualFunc(here.Others, list.Others, asset.Module.Equal) {
		// Another version of Go can make other files from the same sources. These are
		// as good, if they are there.
		wrong = nil
		for _, p := range here.Pages {
			for _, name := range append(p.Files(), slices.Collect(maps.Keys(here.Earlier))...) {
				if _, err := asset.Read(os.DirFS(dir), name); err != nil {
					wrong = append(wrong, name)
				}
			}
		}
	}
	if len(wrong) > 0 {
		slices.Sort(wrong)
		text := fmt.Sprintf("%s doesn't fit the page code any more (%s). Run goweb build", dir, strings.Join(slices.Compact(wrong), ", "))
		// Page code has an embedded text as it is, also with the line ends that git
		// writes on Windows. Then two computers never agree. Code has no such trouble.
		texts := slices.DeleteFunc(slices.Sorted(maps.Keys(list.Sources)), func(name string) bool { return slices.Contains([]string{".go", ".js"}, path.Ext(name)) })
		if len(texts) > 0 && maps.Equal(here.Sources, list.Sources) {
			text += fmt.Sprintf(". The sources are the same, though. If git writes other line ends into %s on Windows, the line \"* text=auto eol=lf\" in .gitattributes stops that", strings.Join(texts, " or "))
		}
		return errors.New(text)
	}
	return nil
}

// replaced returns all files of a list, and since when each is an earlier one if
// it is.
func replaced(list *asset.List) map[string]string {
	all := map[string]string{}
	add := func(name, since string) {
		if asset.IsCode(name) { // whatever else the list says is not ours
			all[name] = since
		}
	}
	for name, since := range list.Earlier {
		add(name, since)
	}
	for _, c := range list.Pages {
		for _, name := range c.Files() {
			add(name, "")
		}
	}
	return all
}

// conflict is what git writes into a file that two people have changed. entry is
// a file in such a list, with its day if it is an earlier one.
var (
	conflict = regexp.MustCompile(`(?m)^<<<<<<< `)
	entry    = regexp.MustCompile(`"([^"]+)"(?:: "(\d{4}-\d\d-\d\d)")?`)
)

// last returns the list in a directory. It is empty if there is none.
func last(dir string) (*asset.List, error) {
	path := filepath.Join(dir, asset.ListName)
	list := new(asset.List)
	text, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	case conflict.Match(text):
		list.Earlier = map[string]string{}
		for _, m := range entry.FindAllStringSubmatch(string(text), -1) {
			if asset.IsCode(m[1]) {
				list.Earlier[m[1]] = m[2]
			}
		}
	default:
		if err := json.Unmarshal(text, list); err != nil || list.Pages == nil {
			return nil, fmt.Errorf("%s is not from goweb build, or from an older one. Remove it to go on", path)
		}
	}
	return list, nil
}

// commits names what counts as released: the last commit, and during a merge that
// of the other side.
var commits = []string{"HEAD", "MERGE_HEAD"}

// committed returns the lists that git has.
func committed(dir string) []*asset.List {
	var all []*asset.List
	for _, commit := range commits {
		list := new(asset.List)
		if text, err := show(dir, commit, asset.ListName); err == nil && json.Unmarshal(text, list) == nil && list.Pages != nil {
			all = append(all, list)
		}
	}
	return all
}

// show returns a file of the directory as it is in a commit.
func show(dir, commit, name string) ([]byte, error) {
	cmd := exec.Command("git", "show", commit+":./"+name)
	cmd.Dir = dir
	// Git sets these for its hooks, and then it doesn't look where dir belongs to.
	cmd.Env = slices.DeleteFunc(cmd.Environ(), func(v string) bool {
		name, _, _ := strings.Cut(v, "=")
		return slices.Contains([]string{"GIT_DIR", "GIT_WORK_TREE", "GIT_PREFIX", "GIT_INDEX_FILE"}, name)
	})
	return cmd.Output()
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
