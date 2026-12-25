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
// a template: Head for the end of the head, and Body for the end of the body.
//
// The package doesn't contain the translator, so a server stays small.
package pages

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/gav4you/go-web/platform/internal/asset"
)

// A Page is the page code of one HTML page.
type Page struct {
	// Trace makes the page report each step, so that a test can repeat it in Go.
	// See webtest.Recorder.
	Trace bool

	head, policy string
	later        map[string]string
}

// A File is a file with page code.
type File struct {
	// Address is where the browser finds it: a path that starts with /, ./ or
	// ../, or an address with its scheme.
	Address string
	Code    []byte
}

// New returns a page from the file that opens with it and the files that come
// later, by the name of their Go package. Servers get their pages from Read.
func New(opening File, later map[string]File) Page {
	p := Page{later: map[string]string{}}
	digests := map[string]string{}
	for name, f := range later {
		p.later[name] = f.Address
		digests[f.Address] = asset.Integrity(f.Code)
	}
	if len(digests) > 0 {
		data, _ := json.Marshal(map[string]any{"integrity": digests}) // strings can always be written
		sum := sha256.Sum256(data)
		p.policy = "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
		p.head = `<script type="importmap">` + string(data) + "</script>\n"
	}
	p.head += `<script type="module" src="` + html.EscapeString(opening.Address) + `" integrity="` + asset.Integrity(opening.Code) + `"></script>`
	return p
}

// Head returns the elements for the head of the page. They have to stand before
// any other script.
//
// The browser gets the digests of all files with page code, so it doesn't run
// one that was changed.
func (p Page) Head() template.HTML { return template.HTML(p.head) }

// Policy returns what script-src of a Content-Security-Policy needs besides
// 'self', or "". It allows a list in Head and nothing else.
func (p Page) Policy() string { return p.policy }

// Body returns the elements for the end of the body. key is the name under which
// the browser stores what the page saves. data is written as JSON and reaches
// the page's Open function in Start.Data.
func (p Page) Body(key string, data any) (template.HTML, error) {
	config := struct {
		Key     string            `json:"key"`
		Modules map[string]string `json:"modules"`
		Trace   bool              `json:"trace,omitempty"`
	}{key, p.later, p.Trace}
	var b strings.Builder
	for _, e := range []struct {
		id    string
		value any
	}{{"goweb", config}, {"goweb-data", data}} {
		// Marshal writes < as \u003c, so that no text can end the element.
		text, err := json.Marshal(e.value)
		if err != nil {
			return "", err
		}
		b.WriteString(`<script type="application/json" id="` + e.id + `">` + string(text) + "</script>\n")
	}
	return template.HTML(strings.TrimSuffix(b.String(), "\n")), nil
}

// A Set holds the pages of a site and serves their files.
type Set struct {
	prefix string
	files  map[string]*asset.File
	pages  map[string]Page
}

// Read reads a directory that goweb build wrote. prefix is the path under which
// the server gives the files out, such as "/static/".
func Read(files fs.FS, prefix string) (*Set, error) {
	if !strings.HasPrefix(prefix, "/") || !strings.HasSuffix(prefix, "/") {
		return nil, fmt.Errorf("the prefix %q has to start and end with a slash", prefix)
	}
	text, err := fs.ReadFile(files, asset.ListName)
	if err != nil {
		return nil, fmt.Errorf("%w (goweb build writes this file)", err)
	}
	var list asset.List
	if err := json.Unmarshal(text, &list); err != nil {
		return nil, fmt.Errorf("%s: %w", asset.ListName, err)
	}
	s := &Set{prefix: prefix, files: map[string]*asset.File{}, pages: map[string]Page{}}
	file := func(name string) (File, error) {
		code, err := fs.ReadFile(files, name)
		if err != nil {
			return File{}, err
		}
		f := asset.New("", "text/javascript; charset=utf-8", code, "")
		if !strings.HasSuffix(name, "-"+f.Digest[:16]+".js") {
			return File{}, fmt.Errorf("%s was changed since goweb build wrote it", name)
		}
		f.Path, f.Fixed = name, true
		s.files[name] = f
		return File{Address: prefix + name, Code: code}, nil
	}
	for name, p := range list {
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
		s.pages[name] = New(opening, later)
	}
	return s, nil
}

// Page returns the page with this name, which is that of its Go package.
func (s *Set) Page(name string) (Page, error) {
	p, ok := s.pages[name]
	if !ok {
		return p, fmt.Errorf("there is no page %q, only %q", name, slices.Sorted(maps.Keys(s.pages)))
	}
	return p, nil
}

// ServeHTTP gives out the files of all pages. Their names change with what is in
// them, so browsers keep them.
func (s *Set) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name, _ := strings.CutPrefix(r.URL.Path, s.prefix)
	f := s.files[name]
	switch {
	case f == nil:
		http.NotFound(w, r)
	case r.Method != http.MethodGet && r.Method != http.MethodHead:
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "this address only has a file", http.StatusMethodNotAllowed)
	default:
		f.ServeHTTP(w, r)
	}
}
