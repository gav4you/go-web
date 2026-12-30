// Command site builds a website the way the guide says, and writes its page and its files as JSON.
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

//go:generate go run PLATFORM/cmd/goweb build --out static ./page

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
	page, err := code.Page("page")
	if err != nil {
		return err
	}
	body, err := page.Body("promises", nil)
	if err != nil {
		return err
	}
	t, err := template.ParseFiles("page.html")
	if err != nil {
		return err
	}
	site := map[string]string{}
	for address, report := range map[string]string{"/": "", "/report": "/mistakes"} {
		page.Report = report
		var b strings.Builder
		if err := t.Execute(&b, map[string]any{"Head": page.Head(), "Body": body}); err != nil {
			return err
		}
		site[address] = b.String()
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
