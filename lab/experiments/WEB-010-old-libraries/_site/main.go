// Command site serves a page for each program, and one with a form. Every page loads a script before everything
// else, which its address names. The command prints its own address and what Go gives for each
// program.
//
//	go run . FOLDER   the folder has the scripts
package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"

	"PLATFORM/pages"

	"example.test/site/programs"
)

//go:generate go tool goweb build --out static ./page ./form

//go:embed static
var files embed.FS

var view = template.Must(template.New("").Parse(`<!doctype html>
<html lang="en">
<meta charset="utf-8">
<title>{{.Script}}</title>
<script src="/scripts/{{.Script}}"></script>
{{.Head}}
<p id="out"></p>
<form id="order">
<input name="name" id="name">
<select name="size"><option>small<option selected>large</select>
<input type="checkbox" name="gift" value="yes" checked>
<button name="button" value="first" id="send">Send</button>
</form>
<p id="typed"></p>
<ul id="list"></ul>
<p id="done" hidden>Done.</p>
<p id="saved"></p>
<p id="status"></p>
<p id="goweb-waiting">A part of this page is missing.</p>
<p id="goweb-stopped" hidden>This page stopped.</p>
{{.Body}}
`))

func main() {
	static, err := fs.Sub(files, "static")
	if err != nil {
		log.Fatal(err)
	}
	code, err := pages.Read(static, "/static/")
	if err != nil {
		log.Fatal(err)
	}
	show := func(w http.ResponseWriter, r *http.Request, name string, data any) {
		page, err := code.Page(name)
		if err != nil {
			log.Fatal(err)
		}
		body, err := page.Body(name, data)
		if err != nil {
			log.Fatal(err)
		}
		view.Execute(w, map[string]any{"Script": r.PathValue("script"), "Head": page.Head(), "Body": body})
	}
	http.Handle("GET /static/", code)
	http.Handle("GET /scripts/", http.StripPrefix("/scripts/", http.FileServer(http.Dir(os.Args[1]))))
	http.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	http.HandleFunc("POST /echo", func(w http.ResponseWriter, r *http.Request) { io.Copy(w, r.Body) })
	http.HandleFunc("GET /form/{script}", func(w http.ResponseWriter, r *http.Request) { show(w, r, "form", nil) })
	http.HandleFunc("GET /page/{script}/{program}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("program"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		show(w, r, "page", map[string]int{"Program": n})
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	type program struct{ Name, Result string }
	var all []program
	for _, p := range programs.All {
		all = append(all, program{p.Name, p.Run()})
	}
	text, err := json.Marshal(map[string]any{"Address": "http://" + l.Addr().String() + "/", "Programs": all})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(text))
	log.Fatal(http.Serve(l, nil))
}
