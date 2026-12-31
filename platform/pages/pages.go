// Package pages connects the HTML pages of a Go server to their page code.
//
// The command goweb build translates page code and writes it to a directory. A
// server takes the directory in and gives the files out:
//
//	//go:generate go tool goweb build --out static ./landing
//
//	//go:embed static
//	var static embed.FS
//
//	files, _ := fs.Sub(static, "static")
//	code, err := pages.Read(files, "/static/")
//	// ...
//	mux.Handle("GET /static/", code)
//
// Each HTML page then gets two pieces from its Page, which are safe to put into
// a template: Head for the head, before the style sheets, and Body for the end of
// the body.
//
// The package doesn't contain the translator, so a server stays small.
package pages

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/gav4you/go-web/platform/internal/asset"
	"github.com/gav4you/go-web/platform/internal/sourcemap"
)

//go:embed first.js
var source string

// early is the small script of a page, and reports the one of a page that also
// tells the server what goes wrong.
var early, reports = script(source, false), script(source, true)

// script returns source without its comments and tabs.
func script(source string, report bool) string {
	var b strings.Builder
	left := false
	for line := range strings.Lines(source) {
		switch line = strings.TrimSpace(line); {
		case line == "//goweb:if report":
			left = !report
		case line == "//goweb:end":
			left = false
		case !left && !strings.HasPrefix(line, "//"):
			b.WriteString(line)
		}
	}
	return b.String()
}

// policy lets both scripts run, although they stand in the page itself.
var policy = digest(early) + " " + digest(reports)

func digest(script string) string {
	sum := sha256.Sum256([]byte(script))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

// A Page is the page code of one HTML page.
type Page struct {
	// Report is an address of the server, such as "/mistakes". The browser sends a
	// POST request there when the page's code stops, when it can't read the code, or
	// when the code doesn't come within 20 seconds. The body is a text for Set.Where.
	// What page code says to panic is part of it. Anyone can send such a request, so
	// the text may be anything.
	Report string

	// Nonce is for servers whose Content-Security-Policy only trusts scripts with a
	// nonce. Each answer needs a new one, so set it in a copy of the page.
	Nonce string

	// Trace makes the page report each step, so that a test can repeat it in Go.
	// See webtest.Recorder.
	Trace bool

	// Offline is the address of the function Offline, such as "/offline.js". Whoever has
	// opened the page once can then open it again without a connection, with its style,
	// pictures, fonts and all of its code. They see what somebody gets who isn't signed in,
	// because the browser asks for the page once more after each visit, without cookies.
	// It doesn't keep a page that sends others somewhere else, or has no-store or private in
	// its Cache-Control. Its console says why.
	Offline string

	// NoHints is for a page that others use at the address localhost, or that you
	// measure there. The browser's console names usual mistakes in such a page
	// otherwise, such as a text for something that is a field. Visitors of a website
	// never download what that needs. A page with a Nonce goes without it, too.
	NoHints bool

	address string               // of the code
	hints   string               // the address of the file for that
	code    string               // the element for it, up to its last attribute
	forms   string               // the attribute with the ids of the forms that only page code can send
	later   map[string][2]string // the address and the digest of each file
}

// A File is a file with page code.
type File struct {
	// Address is where the browser finds it: a path that starts with /, ./ or
	// ../, or an address with its scheme.
	Address string
	Code    []byte
}

// New returns a page from the file that opens with it and the files that come
// later, by the name of their Go package. forms has the ids of the forms that only
// page code can send. Servers get their pages from Read.
func New(opening File, later map[string]File, forms ...string) Page {
	p := Page{address: opening.Address, later: map[string][2]string{}}
	for name, f := range later {
		p.later[name] = [2]string{f.Address, asset.Integrity(f.Code)}
	}
	p.code = `<script type="module" id="goweb-code" src="` + html.EscapeString(opening.Address) + `" integrity="` + asset.Integrity(opening.Code) + `"`
	if len(forms) > 0 {
		p.forms = ` data-forms="` + html.EscapeString(strings.Join(forms, " ")) + `"`
	}
	p.code += p.forms
	return p
}

// Head returns the elements for the head of the page. They belong before the style
// sheets. If the page has its Content-Security-Policy in a meta element, Chrome asks
// for nothing that stands behind both a style sheet and a script in the page, until
// the style sheet is there.
//
// The browser gets the digests of all files with page code, so it doesn't run
// one that was changed. A small script keeps what people click, type, choose and
// send before the code is there, and asks for the code twice more when it doesn't
// arrive. If the page has an element with the id "goweb-waiting", it goes away as
// soon as the code runs. A style sheet can show it after some seconds, to say that
// something is missing, or that the browser is too old for the code.
func (p Page) Head() template.HTML {
	script, code, nonce := early, p.code, ""
	if p.Report != "" {
		script, code = reports, p.code+` data-report="`+html.EscapeString(p.Report)+`"`
	}
	if p.Nonce != "" {
		nonce = ` nonce="` + html.EscapeString(p.Nonce) + `"`
	}
	return template.HTML(`<meta name="turbo-cache-control" content="no-cache">` + "\n<script" + nonce + ">" + script + "</script>\n" + code + nonce + "></script>")
}

// Policy returns what script-src of a Content-Security-Policy needs besides
// 'self'. It allows the small script in Head, with and without a Report, and
// nothing else. So it is the same for all pages. A page with a Nonce doesn't
// need it.
func (p Page) Policy() string { return policy }

// Body returns the elements for the end of the body. key is the name under which
// the browser stores what the page saves. data is written as JSON and reaches
// the page's Open function in Start.Data. JSON leaves out fields that begin with a
// small letter, so data with a struct that has no others is an error.
func (p Page) Body(key string, data any) (template.HTML, error) {
	config := struct {
		Key     string               `json:"key"`
		Modules map[string][2]string `json:"modules"`
		Hints   string               `json:"hints,omitempty"`
		Trace   bool                 `json:"trace,omitempty"`
	}{key, p.later, p.hints, p.Trace}
	if p.NoHints || p.Nonce != "" {
		config.Hints = ""
	}
	var b strings.Builder
	for _, e := range []struct {
		attributes string
		value      any
	}{
		// HTMX keeps no copy of a page with this attribute. It would show that copy to
		// whoever comes back, and then load the page again.
		{`data-code="` + html.EscapeString(p.address) + `" data-hx-history="false"` + p.forms + ` id="goweb"`, config},
		{`id="goweb-data"`, data},
	} {
		// Marshal writes < as \u003c, so that no text can end the element.
		text, err := json.Marshal(e.value)
		if err != nil {
			return "", err
		}
		b.WriteString(`<script type="application/json" ` + e.attributes + `>` + string(text) + "</script>\n")
	}
	if err := unseen(reflect.ValueOf(data)); err != nil {
		return "", err
	}
	if p.Offline != "" {
		b.WriteString(`<script async id="goweb-offline" src="` + html.EscapeString(p.Offline) + `"`)
		if p.Nonce != "" {
			b.WriteString(` nonce="` + html.EscapeString(p.Nonce) + `"`)
		}
		b.WriteString("></script>\n")
	}
	return template.HTML(strings.TrimSuffix(b.String(), "\n")), nil
}

// A Set holds the pages of a site and serves their files.
type Set struct {
	prefix string
	files  map[string]*asset.File
	pages  map[string]Page
	dir    fs.FS    // may have files of others, too
	told   sync.Map // of which the log has a line
}

// Read reads a directory that goweb build wrote. prefix is the path under which
// browsers find the files, such as "/static/". If a server in front of this one puts
// the website into a folder, it begins with that, as in "/shop/static/", also when
// this server never sees the folder. Where the server runs beside its source, Read
// logs which files have changed since goweb build read them.
func Read(files fs.FS, prefix string) (*Set, error) {
	if !strings.HasPrefix(prefix, "/") || !strings.HasSuffix(prefix, "/") {
		return nil, fmt.Errorf("the prefix %q has to start and end with a slash", prefix)
	}
	text, err := fs.ReadFile(files, asset.ListName)
	if err != nil {
		// With go:embed, the names of the directories stay in front.
		for _, above := range []string{"*/", "*/*/", "*/*/*/"} {
			if found, _ := fs.Glob(files, above+asset.ListName); len(found) > 0 {
				return nil, fmt.Errorf("%w: it is in the directory %[2]q there, and fs.Sub(files, %[2]q) gives what pages.Read needs", err, path.Dir(found[0]))
			}
		}
		return nil, fmt.Errorf("%w (goweb build writes this file)", err)
	}
	var list asset.List
	if err := json.Unmarshal(text, &list); err != nil {
		return nil, fmt.Errorf("%s: %w", asset.ListName, err)
	}
	if list.Version != asset.Version {
		return nil, fmt.Errorf("the page code is from another version of goweb than this server: please run goweb build again")
	}
	if dir, err := os.Getwd(); err == nil {
		var with []*debug.Module
		if info, ok := debug.ReadBuildInfo(); ok {
			with = info.Deps
		}
		if changed := behind(list, dir, with); len(changed) > 0 {
			log.Printf("the pages don't have the last changes of %s yet. Run go generate, or goweb build", strings.Join(changed, ", "))
		}
	}
	s := &Set{prefix: prefix, files: map[string]*asset.File{}, pages: map[string]Page{}, dir: files}
	file := func(name string) (File, error) {
		code, err := asset.Read(files, name)
		if err != nil {
			return File{}, err
		}
		f := asset.New(name, "text/javascript; charset=utf-8", code, "")
		f.Fixed = true
		s.files[name] = f
		if source, err := fs.ReadFile(files, name+".map"); err == nil { // the page works without it
			source = bytes.ReplaceAll(source, []byte("\r\n"), []byte("\n")) // see asset.Read
			s.files[name+".map"] = asset.New(name+".map", "application/json", source, "")
		}
		return File{Address: prefix + name, Code: code}, nil
	}
	// Pages that were open when a new version came can still ask for these.
	for name := range list.Earlier {
		if _, err := file(name); err != nil {
			return nil, fmt.Errorf("an earlier version: %w", err)
		}
	}
	hints := ""
	if f, err := file(list.Hints); err == nil { // the pages work without it
		hints = f.Address
	}
	for name, p := range list.Pages {
		opening, err := file(p.Opening)
		later := map[string]File{}
		for feature, name := range p.Later {
			f, wrong := file(name)
			later[feature] = f
			err = errors.Join(err, wrong)
		}
		if err != nil {
			return nil, fmt.Errorf("page %s: %w", name, err)
		}
		page := New(opening, later, p.Forms...)
		page.hints = hints
		s.pages[name] = page
	}
	return s, nil
}

var module = regexp.MustCompile(`(?m)^module\s+"?([^\s"]+)`)

// places returns the directories of the modules around a directory, and of those
// that go.mod and go.work there take from a directory, by the paths of the modules.
func places(dir string) map[string]string {
	found := map[string]string{}
	note := func(dir string) {
		text, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
		if m := module.FindSubmatch(text); m != nil && found[string(m[1])] == "" {
			found[string(m[1])] = dir
		}
	}
	named := func(dir, file string) (dirs []string) {
		text, _ := os.ReadFile(filepath.Join(dir, file))
		for line := range strings.Lines(string(text)) {
			line, _, _ = strings.Cut(line, "//")
			for word := range strings.FieldsSeq(line) {
				if word = filepath.FromSlash(strings.Trim(word, "\"`")); filepath.IsAbs(word) {
					dirs = append(dirs, word)
				} else if strings.HasPrefix(word, ".") {
					dirs = append(dirs, filepath.Join(dir, word))
				}
			}
		}
		return dirs
	}
	for {
		around := append([]string{dir}, named(dir, "go.work")...)
		for _, dir := range around {
			note(dir)
		}
		for _, dir := range around {
			for _, dir := range named(dir, "go.mod") {
				note(dir)
			}
		}
		next := filepath.Dir(dir)
		if next == dir {
			return found
		}
		dir = next
	}
}

// behind returns the source files that are not as they were when goweb build read
// them, and the modules of which this server has another version. with has the
// modules that this server was built from. behind says nothing if the source of the
// pages isn't there, in a directory around dir or beside it.
func behind(list asset.List, dir string, with []*debug.Module) (changed []string) {
	versions := map[string]string{}
	for path, m := range list.Others {
		versions[path] = m.Version // for one that only page code uses
	}
	for _, m := range with {
		versions[m.Path] = asset.VersionOf(*m)
	}
	at := places(dir)
	if at[list.Module] == "" || versions[list.Module] != "" {
		return nil
	}
	look := func(module, prefix string, sources map[string]string) {
		if at[module] == "" {
			return
		}
		for _, name := range slices.Sorted(maps.Keys(sources)) {
			data, err := os.ReadFile(filepath.Join(at[module], filepath.FromSlash(name)))
			if err != nil || asset.Source(data) != sources[name] {
				changed = append(changed, prefix+name)
			}
		}
	}
	look(list.Module, "", list.Sources)
	for _, path := range slices.Sorted(maps.Keys(list.Others)) {
		was := list.Others[path]
		if now := versions[path]; now == "" {
			look(path, path+"/", was.Sources)
		} else if now != was.Version {
			changed = append(changed, path+" "+now)
		}
	}
	return changed
}

// Page returns the page with this name, which is that of its Go package.
func (s *Set) Page(name string) (Page, error) {
	p, ok := s.pages[name]
	if !ok {
		return p, fmt.Errorf("there is no page %q, only %q. All pages have to be in one command goweb build, because it writes the list anew", name, slices.Sorted(maps.Keys(s.pages)))
	}
	return p, nil
}

// stackLine finds a place in a file with page code, and the function around it,
// as Chrome (at f (address:1:2)) and other browsers (f@address:1:2) write it. The
// name of the function is only taken from Chrome.
var stackLine = regexp.MustCompile(`^(?:\s*at (\S+) \()?.*?([^/\s(@]+-[0-9a-f]{16}\.js)(?:\?[^\s:]*)?:(\d+):(\d+)\)?\s*$`)

// between is a line that some browsers write between two functions that can wait, because they
// call each other through a function of the browser.
var between = regexp.MustCompile(`^\s*(at (\S+\.)?next \(<anonymous>\)|next@\[native code\])\s*$`)

// starts returns the place of a function in JavaScript, both numbers from 1, or 0
// for both if it isn't there.
func starts(code, name string) (row, column int) {
	before, _, ok := strings.Cut(code, "function "+name+"(")
	if !ok {
		if before, _, ok = strings.Cut(code, "function*"+name+"("); !ok {
			return 0, 0
		}
	}
	line := before[strings.LastIndexByte(before, '\n')+1:]
	return strings.Count(before, "\n") + 1, len(utf16.Encode([]rune(line))) + 1
}

// Where translates what a browser says about a mistake: the stack of a JavaScript
// error, or a text with one in it. Each place in the code of a page becomes the
// line of Go that it comes from. Places in code that no line of Go stands for are
// left out, and everything else stays as it is.
func (s *Set) Where(stack string) string {
	var out strings.Builder
	maps := map[string]*sourcemap.Map{}
	for line := range strings.Lines(stack) {
		m := stackLine.FindStringSubmatch(line)
		if m == nil || s.files[m[2]+".map"] == nil {
			if !between.MatchString(line) {
				out.WriteString(line)
			}
			continue
		}
		function, file := m[1], m[2]
		if maps[file] == nil {
			lines, err := sourcemap.Decode(s.files[file+".map"].Data)
			if err != nil {
				out.WriteString(line)
				continue
			}
			maps[file] = lines
		}
		row, _ := strconv.Atoi(m[3])
		column, _ := strconv.Atoi(m[4])
		if code := s.files[file]; row == 1 && column == 1 && function != "" && code != nil {
			// Calls without an end can leave Chrome no room to look where they were.
			// It names the beginning of the file then, but still the right function.
			row, column = starts(string(code.Data), function)
		}
		at := maps[file].Find(row-1, column-1)
		if at.File == "" {
			continue
		}
		place := fmt.Sprintf("%s:%d", at.File, at.Line)
		if at.Name != "" {
			place = at.Name + " (" + place + ")"
		}
		out.WriteString("    at " + place + "\n")
	}
	return out.String()
}

// ServeHTTP gives out the files of all pages, and no others that are in the same
// directory. Their names change with what is in them, so browsers keep them. Nothing
// keeps the answer that a file isn't there: while a new version reaches one server
// after the other, the next one can have it.
func (s *Set) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name, _ := strings.CutPrefix(r.URL.Path, s.prefix)
	// Its last part alone says which file it is. A server in front of this one, such as
	// nginx, can have taken away a folder that stands before it.
	f := s.files[path.Base(name)]
	switch {
	case f == nil:
		if s.other(name) {
			log.Printf("somebody asked for %[1]s%[2]s. That file is in the directory, but goweb build didn't write it, so it isn't given out. If it should be, the server needs a line for it, such as mux.Handle(\"GET %[1]s%[2]s\", ...)", s.prefix, name)
		}
		// Without this, services in front of a website remember it for minutes.
		w.Header().Set("Cache-Control", "no-store")
		http.NotFound(w, r)
	case r.Method != http.MethodGet && r.Method != http.MethodHead:
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "this address only has a file", http.StatusMethodNotAllowed)
	default:
		f.ServeHTTP(w, r)
	}
}

// other reports whether the directory has a file that isn't from goweb build, such as
// a style sheet. It does so only the first time.
func (s *Set) other(name string) bool {
	if info, err := fs.Stat(s.dir, name); err != nil || !info.Mode().IsRegular() || name == asset.ListName {
		return false
	}
	_, told := s.told.LoadOrStore(name, true)
	return !told
}
