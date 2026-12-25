// Package export writes a site as plain files, for any host that serves files.
//
// A new release is written and checked next to the old one before it takes its
// place, so a mistake never damages the site that works. Files whose names hold
// their digest stay for a few releases, because pages that are still open may
// ask for them.
package export

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/gav4you/go-web/platform/internal/asset"
	"github.com/gav4you/go-web/platform/internal/client"
	"github.com/gav4you/go-web/platform/internal/course"
)

// Kept is the number of earlier releases whose files stay available.
const Kept = 2

// marker is a small file in every output. It says that goweb made the
// directory, so that goweb may replace it.
const marker = "release.json"

// Release is what the marker says.
type Release struct {
	Generator string `json:"generator"`
	Release   string `json:"release"`
	Base      string `json:"base"`
	Courses   int    `json:"courses"`
	Files     int    `json:"files"`
}

// Manifest lists every file of a release. It is written next to the output, not
// into it.
type Manifest struct {
	Release  string    `json:"release"`
	Base     string    `json:"base"`
	Courses  int       `json:"courses"`
	Files    []Entry   `json:"files"`
	Earlier  []Earlier `json:"earlier,omitempty"`
	Adapters []string  `json:"adapters"` // hand-written JavaScript in the modules
}

// Entry describes one file.
type Entry struct {
	URL        string `json:"url"`
	Trigger    string `json:"trigger"` // what makes a browser fetch it
	SHA256     string `json:"sha256"`
	Bytes      int    `json:"bytes"`
	Compressed int    `json:"compressed"` // after gzip, or as it is if that is smaller
	Fixed      bool   `json:"fixed"`      // the name holds the digest
}

// Earlier lists the files of an earlier release that are still available.
type Earlier struct {
	Release string   `json:"release"`
	Files   []string `json:"files"`
}

// Site writes the site to the directory out and returns its manifest.
func Site(site *client.Site, out string) (*Manifest, error) {
	out, err := target(out)
	if err != nil {
		return nil, err
	}
	w, err := newStage(out)
	if err != nil {
		return nil, err
	}
	defer w.end()
	m := &Manifest{Base: site.Options.Base, Courses: len(site.Courses), Adapters: adapters(site)}
	add := func(f *asset.File, err error) error {
		if err != nil {
			return err
		}
		if err := w.write(f.Path, f.Data); err != nil {
			return err
		}
		m.Files = append(m.Files, Entry{
			URL: m.Base + strings.TrimSuffix(f.Path, "index.html"), Trigger: f.Trigger, SHA256: f.Digest,
			Bytes: len(f.Data), Compressed: f.Compressed(), Fixed: f.Fixed,
		})
		return nil
	}
	if err := errors.Join(add(site.HomePage()), add(site.MissingPage())); err != nil {
		return nil, err
	}
	for i := range site.Courses {
		c := site.Courses[i]
		if err := add(site.CoursePage(c, course.Progress{})); err != nil {
			return nil, err
		}
		if err := add(site.StaticLesson(c), nil); err != nil {
			return nil, err
		}
	}
	for _, name := range site.Names() { // last, because pages add captions
		if err := add(site.Files[name], nil); err != nil {
			return nil, err
		}
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].URL < m.Files[j].URL })
	m.Release = identify(m.Files)
	mark, err := json.MarshalIndent(Release{"goweb", m.Release, m.Base, m.Courses, len(m.Files)}, "", "\t")
	if err != nil {
		return nil, err
	}
	if err := w.write(marker, append(mark, '\n')); err != nil {
		return nil, err
	}
	if err := retain(w, m, out); err != nil {
		return nil, err
	}
	if err := Verify(w.dir, m); err != nil {
		return nil, fmt.Errorf("the new release is not complete, so the old one stays: %w", err)
	}
	if err := publish(w, out); err != nil {
		return nil, err
	}
	return m, writeManifest(out, m)
}

func adapters(site *client.Site) []string {
	seen := map[string]bool{}
	var list []string
	for _, p := range append(append([]string(nil), site.Lesson.Adapters...), site.Home.Adapters...) {
		if !seen[p] {
			seen[p] = true
			list = append(list, p)
		}
	}
	sort.Strings(list)
	return list
}

// identify names a release after everything in it.
func identify(files []Entry) string {
	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%s %s\n", f.SHA256, f.URL)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// target checks the output directory before anything is written.
func target(out string) (string, error) {
	if strings.TrimSpace(out) == "" {
		return "", errors.New("name a directory to write to")
	}
	out, err := filepath.Abs(out)
	if err != nil {
		return "", err
	}
	if filepath.Dir(out) == out {
		return "", fmt.Errorf("%s is the root of the file system", out)
	}
	if here, err := os.Getwd(); err == nil && within(here, out) {
		return "", fmt.Errorf("%s holds the current directory", out)
	}
	if home, err := os.UserHomeDir(); err == nil && within(home, out) {
		return "", fmt.Errorf("%s holds your home directory", out)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	info, err := os.Lstat(out)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return out, nil
	case err != nil:
		return "", err
	case !info.IsDir():
		return "", fmt.Errorf("%s exists and is not a directory", out)
	}
	list, err := os.ReadDir(out)
	if err != nil {
		return "", err
	}
	if len(list) > 0 {
		if _, err := readRelease(out); err != nil {
			return "", fmt.Errorf("%s holds files that goweb did not write: choose another directory", out)
		}
	}
	return out, nil
}

// within reports whether p is dir or inside it.
func within(p, dir string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

func readRelease(dir string) (*Release, error) {
	data, err := os.ReadFile(filepath.Join(dir, marker))
	if err != nil {
		return nil, err
	}
	var r Release
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	if r.Generator != "goweb" {
		return nil, fmt.Errorf("%s was not made by goweb", dir)
	}
	return &r, nil
}

// writer writes files that can't end up outside its directory.
type writer struct {
	dir  string
	root *os.Root
	made map[string]bool
}

func newWriter(dir string) (*writer, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &writer{dir, root, map[string]bool{".": true}}, nil
}

// newStage makes an empty directory next to out.
func newStage(out string) (*writer, error) {
	dir, err := os.MkdirTemp(filepath.Dir(out), ".goweb-stage-")
	if err != nil {
		return nil, err
	}
	w, err := newWriter(dir)
	if err := errors.Join(err, os.Chmod(dir, 0o755)); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	return w, nil
}

// end removes the directory, unless it was published.
func (w *writer) end() {
	w.root.Close()
	os.RemoveAll(w.dir)
}

var safe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*(/[A-Za-z0-9][A-Za-z0-9._-]*)*$`)

func (w *writer) write(name string, data []byte) error {
	if !safe.MatchString(name) {
		return fmt.Errorf("%q is not a safe name for a file", name)
	}
	var dirs []string
	for d := path.Dir(name); !w.made[d]; d = path.Dir(d) {
		dirs = append(dirs, d)
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := w.root.Mkdir(filepath.FromSlash(dirs[i]), 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
		w.made[dirs[i]] = true
	}
	f, err := w.root.OpenFile(filepath.FromSlash(name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}

// copy takes a file over from another export.
func (w *writer) copy(dir, name string) error {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		return err
	}
	return w.write(name, data)
}

// retain copies the files that open pages of other releases may still ask for.
// It looks in the exports named in from, and keeps the first ones it finds.
func retain(w *writer, m *Manifest, from ...string) error {
	have := map[string]bool{}
	for _, f := range m.Files {
		have[f.URL] = true
	}
	seen := map[string]bool{m.Release: true}
	for _, dir := range from {
		old, err := ReadManifest(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		if old.Base != m.Base {
			continue
		}
		mine := Earlier{Release: old.Release}
		for _, f := range old.Files {
			if f.Fixed || strings.HasSuffix(f.URL, ".js.map") { // a source map goes with its file
				mine.Files = append(mine.Files, f.URL)
			}
		}
		for _, r := range append([]Earlier{mine}, old.Earlier...) {
			if seen[r.Release] || len(m.Earlier) == Kept {
				continue
			}
			seen[r.Release] = true
			var more []string // only what is not there already
			for _, url := range r.Files {
				if have[url] {
					continue
				}
				if err := w.copy(dir, fileOf(url, m.Base)); err != nil {
					return fmt.Errorf("a file of release %s is missing: %w", r.Release, err)
				}
				have[url] = true
				more = append(more, url)
			}
			m.Earlier = append(m.Earlier, Earlier{r.Release, more})
		}
	}
	return nil
}

// publish puts a finished directory in place. The one that was there before
// stays next to it.
func publish(w *writer, out string) error {
	// Windows doesn't move a directory that is open.
	if err := w.root.Close(); err != nil {
		return err
	}
	previous := Previous(out)
	if err := os.RemoveAll(previous + ".old"); err != nil {
		return err
	}
	if _, err := os.Stat(out); err == nil {
		if err := move(previous, previous+".old"); err != nil {
			return err
		}
		if err := move(out, previous); err != nil {
			return err
		}
	}
	if err := rename(w.dir, out); err != nil {
		return errors.Join(err, move(previous, out), move(previous+".old", previous))
	}
	return os.RemoveAll(previous + ".old")
}

// Previous is where the release before the one in out is kept.
func Previous(out string) string { return out + ".previous" }

// ManifestFile is where the manifest of the release in out is kept.
func ManifestFile(out string) string { return out + ".manifest.json" }

func writeManifest(out string, m *Manifest) error {
	data, err := json.MarshalIndent(m, "", "\t")
	if err != nil {
		return err
	}
	file := ManifestFile(out)
	if err := move(file, ManifestFile(Previous(out))); err != nil {
		return err
	}
	return os.WriteFile(file, append(data, '\n'), 0o644)
}

// move renames something that may not exist.
func move(from, to string) error {
	err := rename(from, to)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// rename is os.Rename with some patience on Windows, where a virus scanner can
// hold a new file for a moment.
func rename(from, to string) error {
	for wait := time.Millisecond; ; wait *= 2 {
		err := os.Rename(from, to)
		if err == nil || errors.Is(err, fs.ErrNotExist) || runtime.GOOS != "windows" || wait > time.Second {
			return err
		}
		time.Sleep(wait)
	}
}

// ReadManifest reads the manifest of the release in out.
func ReadManifest(out string) (*Manifest, error) {
	data, err := os.ReadFile(ManifestFile(out))
	if err != nil {
		return nil, err
	}
	m := new(Manifest)
	if err := json.Unmarshal(data, m); err != nil {
		return nil, fmt.Errorf("%s: %w", ManifestFile(out), err)
	}
	r, err := readRelease(out)
	if err != nil {
		return nil, err
	}
	if r.Release != m.Release {
		return nil, fmt.Errorf("%s is about release %s, but the directory holds release %s", ManifestFile(out), m.Release, r.Release)
	}
	return m, nil
}

// Rollback puts the previous release back. The files of the newer release stay
// available, because pages of it may be open.
func Rollback(out string) (*Manifest, error) {
	out, err := target(out)
	if err != nil {
		return nil, err
	}
	old, err := ReadManifest(Previous(out))
	if err != nil {
		return nil, fmt.Errorf("there is no previous release: %w", err)
	}
	w, err := newStage(out)
	if err != nil {
		return nil, err
	}
	defer w.end()
	back := *old
	back.Earlier = nil
	names := []string{marker}
	for _, f := range back.Files {
		names = append(names, fileOf(f.URL, back.Base))
	}
	for _, name := range names {
		if err := w.copy(Previous(out), name); err != nil {
			return nil, err
		}
	}
	if err := retain(w, &back, out, Previous(out)); err != nil {
		return nil, err
	}
	if err := Verify(w.dir, &back); err != nil {
		return nil, fmt.Errorf("the previous release is damaged, so the current one stays: %w", err)
	}
	if err := publish(w, out); err != nil {
		return nil, err
	}
	return &back, writeManifest(out, &back)
}

var (
	reference = regexp.MustCompile(`(?:href|src)="([^"]*)"`)
	inData    = regexp.MustCompile(`"((?:/[A-Za-z0-9._-]+)+/?)"`)
)

// Verify checks that a directory holds exactly what the manifest says, and that
// everything a page or module mentions is there.
func Verify(dir string, m *Manifest) error {
	known := map[string]bool{m.Base + marker: true}
	for _, f := range m.Files {
		known[f.URL] = true
	}
	for _, r := range m.Earlier {
		for _, url := range r.Files {
			known[url] = true
		}
	}
	for _, f := range m.Files {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(fileOf(f.URL, m.Base))))
		if err != nil {
			return err
		}
		if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != f.SHA256 {
			return fmt.Errorf("%s does not have the digest %s", f.URL, f.SHA256)
		}
		var found [][]byte
		switch path.Ext(fileOf(f.URL, m.Base)) {
		case ".html":
			for _, r := range reference.FindAllSubmatch(data, -1) {
				if !strings.HasPrefix(string(r[1]), "#") {
					found = append(found, r[1])
				}
			}
			fallthrough
		case ".json":
			for _, r := range inData.FindAllSubmatch(data, -1) {
				found = append(found, r[1])
			}
		}
		for _, url := range found {
			u := string(url)
			if !known[u] && u != m.Base+"course/" {
				return fmt.Errorf("%s mentions %s, which does not exist", f.URL, u)
			}
		}
	}
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		url := m.Base + strings.TrimSuffix(filepath.ToSlash(rel), "index.html")
		if !known[url] {
			return fmt.Errorf("%s is not in the manifest", url)
		}
		return nil
	})
}

func fileOf(url, base string) string {
	name := strings.TrimPrefix(url, base)
	if name == "" || strings.HasSuffix(name, "/") {
		name += "index.html"
	}
	return name
}
