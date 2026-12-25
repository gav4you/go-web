// Command build asks the Go Web Platform to turn the pages of _pages into JavaScript, and writes them
// as JSON. A page that it refuses comes with the reason. The page of _release is made twice with goweb
// build, as for two releases of a website.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"PLATFORM/emit"
	code "PLATFORM/pages"
)

type page struct {
	Refused   string            `json:"refused,omitempty"`
	Head, End string            // what goes into the head, and to the end of the body
	Files     map[string]string `json:",omitempty"` // the JavaScript, unless it is below /static/
}

func main() {
	pages, err := build()
	if err != nil {
		fail(err)
	}
	first, releases, err := release()
	if err != nil {
		fail(err)
	}
	pages["release"] = first
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"pages": pages, "releases": releases}); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// release returns the page as the first release has it, and what a server gives out below /static/ with
// the first release, and with the second.
func release() (page, []map[string]string, error) {
	var first page
	var known []string // the addresses of both releases
	var servers []http.Handler
	for i, name := range []string{"one", "two"} {
		// The new release changes a text in both files.
		for _, file := range []string{"release/release.go", "release/send/send.go"} {
			text, err := os.ReadFile(file)
			if err != nil {
				return page{}, nil, err
			}
			old := []string{"RELEASE", "release one"}[i]
			if err := os.WriteFile(file, []byte(strings.ReplaceAll(string(text), old, "release "+name)), 0o644); err != nil {
				return page{}, nil, err
			}
		}
		if out, err := exec.Command("go", "run", "PLATFORM/cmd/goweb", "build", "--out", "static", "./release").CombinedOutput(); err != nil {
			return page{}, nil, fmt.Errorf("goweb build: %w\n%s", err, out)
		}
		set, err := code.Read(os.DirFS("static"), "/static/")
		if err != nil {
			return page{}, nil, err
		}
		files, err := filepath.Glob("static/*.js")
		if err != nil {
			return page{}, nil, err
		}
		for _, file := range files {
			known = append(known, "/"+filepath.ToSlash(file))
		}
		servers = append(servers, set)
		if i == 0 {
			tags, err := set.Page("release")
			if err != nil {
				return page{}, nil, err
			}
			end, err := tags.Body("page release", "DATA")
			if err != nil {
				return page{}, nil, err
			}
			first = page{Head: string(tags.Head()), End: string(end)}
		}
	}
	var releases []map[string]string
	for _, server := range servers {
		given := map[string]string{}
		for _, address := range known {
			w := httptest.NewRecorder()
			server.ServeHTTP(w, httptest.NewRequest("GET", address, nil))
			if w.Code == http.StatusOK {
				given[address] = w.Body.String()
			}
		}
		releases = append(releases, given)
	}
	return first, releases, nil
}

func build() (map[string]page, error) {
	prog, err := emit.Load(".", "./pages/...")
	if err != nil {
		return nil, err
	}
	scenarios, err := filepath.Glob("pages/*.go")
	if err != nil {
		return nil, err
	}
	apps, err := filepath.Glob("pages/*/*.go")
	if err != nil {
		return nil, err
	}
	pages := map[string]page{}
	for _, file := range append(scenarios, apps...) {
		text, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		folder := filepath.ToSlash(filepath.Dir(file))
		for _, m := range regexp.MustCompile(`(?m)^var (\w+) = web\.Page\[`).FindAllSubmatch(text, -1) {
			name := string(m[1])
			o, err := prog.Page("example.test/build/"+folder, name, emit.Options{})
			if folder != "pages" { // an app of its own
				name = path.Base(folder)
			}
			if err != nil {
				pages[name] = page{Refused: err.Error()}
				continue
			}
			// Two parts of one page have files of their own.
			address := func(m *emit.Module) string {
				if m.Name == "" {
					return "./" + name + ".js"
				}
				return "./" + name + "-" + strings.ReplaceAll(m.Name, "/", "-") + ".js"
			}
			p := page{Files: map[string]string{}}
			var opening code.File
			later := map[string]code.File{}
			for _, m := range o.Modules {
				p.Files[address(m)] = m.Code
				if f := (code.File{Address: address(m), Code: []byte(m.Code)}); m.Name == "" {
					opening = f
				} else {
					later[m.Name] = f
				}
			}
			tags := code.New(opening, later, o.Forms...)
			p.Head = string(tags.Head())
			end, err := tags.Body("page "+name, "DATA")
			if err != nil {
				return nil, err
			}
			p.End = string(end)
			pages[name] = p
		}
	}
	return pages, nil
}
