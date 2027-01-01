// Command site builds a website the way the guide says, and writes its page and its files as JSON.
package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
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
	style, err := os.ReadFile("style.css")
	if err != nil {
		return err
	}
	site := map[string]string{"/style.css": string(style), "/price.json": `{"Price":"7.50"}`}
	// The page once as it is, and once with each of its options. Platforms before 36ab7f7 don't have them.
	for address, option := range map[string][2]string{"/": {}, "/nonce": {"Nonce", "n"}, "/report": {"Report", "/mistakes"}} {
		page := page
		if f := reflect.ValueOf(&page).Elem().FieldByName(option[0]); f.IsValid() {
			f.SetString(option[1])
		}
		var b strings.Builder
		if err := t.Execute(&b, map[string]any{"Head": page.Head(), "Body": body}); err != nil {
			return err
		}
		site[address] = b.String()
	}
	files, err := filepath.Glob("static/*.js*") // with the source maps
	if err != nil {
		return err
	}
	get := func(address string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		code.ServeHTTP(w, httptest.NewRequest("GET", address, nil))
		return w
	}
	const keep = "Cache-Control"
	for _, file := range files {
		address := "/" + filepath.ToSlash(file)
		w := get(address)
		site[address] = w.Body.String()
		if filepath.Ext(file) == ".js" {
			site["found"] = w.Header().Get(keep)
		}
	}
	// These aren't addresses, because those start with /.
	site["missing"] = get("/static/order-0123456789abcdef.js").Header().Get(keep)
	site["policy"] = page.Policy()
	return json.NewEncoder(os.Stdout).Encode(site)
}
