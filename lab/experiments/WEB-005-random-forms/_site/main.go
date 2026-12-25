// Command site writes two pages and their files as JSON. Both have the same HTML, and page code of their own.
package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"

	"PLATFORM/pages"
)

//go:generate go run PLATFORM/cmd/goweb build --out static ./careful ./careless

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
	for _, name := range []string{"careful", "careless"} {
		page, err := code.Page(name)
		if err != nil {
			return err
		}
		body, err := page.Body(name, nil)
		if err != nil {
			return err
		}
		site["/"+name] = `<!doctype html><html lang="en"><meta charset="utf-8"><title>Forms</title>` + string(page.Head()) + `
<p>Two forms with the same fields. The browser sends the first one by itself, and page code the second one.</p>
<form id="plain" method="post" target="sink"></form><form id="form"></form><form id="other"></form><iframe name="sink"></iframe>
<p id="sent"></p><p id="goweb-stopped" hidden>This page stopped.</p>
` + string(body) + "\n"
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
