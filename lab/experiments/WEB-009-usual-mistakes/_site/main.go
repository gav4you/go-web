// Command site gives out the page with the shopping list.
package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"

	"PLATFORM/pages"
)

//go:generate go tool goweb build --out static ./list

//go:embed static page.html style.css
var files embed.FS

func main() {
	static, err := fs.Sub(files, "static")
	if err != nil {
		log.Fatal(err)
	}
	code, err := pages.Read(static, "/static/")
	if err != nil {
		log.Fatal(err)
	}
	page, err := code.Page("list")
	if err != nil {
		log.Fatal(err)
	}
	view := template.Must(template.ParseFS(files, "page.html"))
	http.Handle("GET /static/", code)
	http.HandleFunc("GET /style.css", func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, files, "style.css") })
	http.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	http.HandleFunc("GET /price", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"Price":"1.50"}`) })
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		body, err := page.Body("list", nil)
		if err != nil {
			log.Print(err)
		}
		view.Execute(w, map[string]any{"Head": page.Head(), "Body": body})
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("http://" + l.Addr().String() + "/")
	log.Fatal(http.Serve(l, nil))
}
