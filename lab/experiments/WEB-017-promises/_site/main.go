// Command site builds a website the way the guide says, and writes its pages and its files as JSON.
package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"PLATFORM/pages"
)

//go:generate go run PLATFORM/cmd/goweb build --out static ./page ./film

func main() {
	if err := write(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func write() error {
	code, err := pages.Read(os.DirFS("static"), "/static/")
	if err != nil {
		return err
	}
	site := map[string]string{}
	for _, p := range []struct{ address, name, report string }{{"/", "page", ""}, {"/report", "page", "/mistakes"}, {"/film", "film", "/mistakes"}} {
		page, err := code.Page(p.name)
		if err != nil {
			return err
		}
		page.Report = p.report
		body, err := page.Body("promises", nil)
		if err != nil {
			return err
		}
		t, err := template.ParseFiles(p.name + ".html")
		if err != nil {
			return err
		}
		var b strings.Builder
		if err := t.Execute(&b, map[string]any{"Head": page.Head(), "Body": body}); err != nil {
			return err
		}
		site[p.address] = b.String()
	}
	files, err := filepath.Glob("static/*.js")
	if err != nil {
		return err
	}
	for _, file := range files {
		address := "/" + filepath.ToSlash(file)
		w := httptest.NewRecorder()
		code.ServeHTTP(w, httptest.NewRequest("GET", address, nil))
		site[address] = w.Body.String()
	}
	return json.NewEncoder(os.Stdout).Encode(site)
}
