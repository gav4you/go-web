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

//go:generate go run PLATFORM/cmd/goweb build --out static ./order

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
	page, err := code.Page("order")
	if err != nil {
		return err
	}
	body, err := page.Body("order", nil)
	if err != nil {
		return err
	}
	t, err := template.ParseFiles("page.html")
	if err != nil {
		return err
	}
	var b strings.Builder
	if err := t.Execute(&b, map[string]any{"Head": page.Head(), "Body": body}); err != nil {
		return err
	}
	style, err := os.ReadFile("style.css")
	if err != nil {
		return err
	}
	site := map[string]string{"/": b.String(), "/style.css": string(style), "/price.json": `{"Price":"7.50"}`}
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
	site["policy"] = page.Policy() // not an address, because those start with /
	return json.NewEncoder(os.Stdout).Encode(site)
}
