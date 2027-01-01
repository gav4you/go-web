// Command site serves a small shop to many visitors, and prints its address. An address begins with the visitor
// and the way in which one page follows the other:
//
//	browser     the browser loads each page
//	turbo       Turbo puts the next page into the document
//	htmx-head   HTMX does, with its extension for what stands in the head
//	htmx-body   HTMX does, and all that Go Web needs stands in the body
//	htmx-part   HTMX puts only the main part of the next page there
//	htmx-none   HTMX does, and nobody told it about the head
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
	"slices"
	"strings"
	"sync"
	"time"

	"PLATFORM/pages"
)

//go:generate go tool goweb build --out static ./shop ./basket ./notes ./search ./clock ./help

//go:embed static
var files embed.FS

// parts has what each page consists of. Page plain has no Go code. With hx-boost, HTMX sends all forms, also one
// that a script on the page has kept from being sent, unless the form says no.
var parts = map[string]string{
	"shop":   `<button id="apple" value="apple">Apple</button> <button id="pear" value="pear">Pear</button><p id="count"></p>`,
	"basket": `<ul id="things"></ul><p id="count"></p><button id="remove">Remove the last one</button>`,
	"notes":  `<textarea id="note"></textarea><p id="letters"></p>`,
	"search": `<form id="search" hx-boost="false"><input id="q" name="q"><button id="send">Search</button></form><p id="typed"></p><p id="found"></p>`,
	"clock":  `<p id="clock"></p>`,
	"help":   `<button id="ask">Ask</button> <button id="wrong">Make a mistake</button><p id="answer"></p>`,
	"plain":  `<form method="post" action="order"><input id="name" name="name"><button id="order">Order</button></form>`,
}

var view = template.Must(template.New("").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Name}} for {{.For}}</title>
<link rel="icon" href="data:,">
{{if ne .Way "browser"}}<script src="/scripts/{{if eq .Way "turbo"}}turbo{{else}}htmx{{end}}.js"></script>{{end}}
{{if eq .Way "htmx-head"}}<script src="/scripts/head-support.js"></script>{{end}}
{{if not (or (eq .Way "htmx-body") (eq .Way "htmx-part"))}}{{.Head}}{{end}}
</head>
<body {{if eq .Way "htmx-head"}}hx-boost="true" hx-ext="head-support"{{else if or (eq .Way "htmx-body") (eq .Way "htmx-none")}}hx-boost="true"{{end}}>
{{if eq .Way "htmx-body"}}{{.Head}}{{end}}
<nav {{if eq .Way "htmx-part"}}hx-boost="true" hx-target="main" hx-select="main" hx-swap="outerHTML"{{end}}>
{{range .Links}}<a id="to-{{.}}" href="../{{.}}/?for=Ada">{{.}}</a>
{{end}}<a id="to-shop2" href="../shop/?for=Bob">the shop for Bob</a>
</nav>
<main>
{{if eq .Way "htmx-part"}}{{.Head}}{{end}}
<h1 id="here">{{.Name}} for {{.For}}</h1>
{{.Part}}
{{if .Body}}<p id="goweb-waiting">A part of this page is missing.</p>
<p id="goweb-stopped" hidden>This page stopped.</p>{{end}}
{{if eq .Way "htmx-part"}}{{.Body}}{{end}}
</main>
{{if ne .Way "htmx-part"}}{{.Body}}{{end}}
</body>
</html>
`))

// A copy is the site for one visitor and one way.
type copy struct {
	code *pages.Set
	mu   sync.Mutex
	log  []string
	held chan bool // closed when nobody holds the code back
	slow bool      // each page is half a second on its way
}

func main() {
	static, err := fs.Sub(files, "static")
	if err != nil {
		log.Fatal(err)
	}
	var mu sync.Mutex
	copies := map[string]*copy{}
	get := func(r *http.Request) (string, *copy) {
		prefix := "/" + r.PathValue("visitor") + "/" + r.PathValue("way") + "/"
		mu.Lock()
		defer mu.Unlock()
		c := copies[prefix]
		if c == nil {
			code, err := pages.Read(static, prefix+"static/")
			if err != nil {
				log.Fatal(err)
			}
			c = &copy{code: code, held: make(chan bool)}
			close(c.held)
			copies[prefix] = c
		}
		return prefix, c
	}
	handle := func(pattern string, f func(w http.ResponseWriter, r *http.Request, prefix string, c *copy)) {
		method, path, _ := strings.Cut(pattern, " ")
		http.HandleFunc(method+" /{visitor}/{way}/"+path, func(w http.ResponseWriter, r *http.Request) {
			prefix, c := get(r)
			f(w, r, prefix, c)
		})
	}
	names := slices.Sorted(func(yes func(string) bool) {
		for name := range parts {
			if !yes(name) {
				return
			}
		}
	})
	handle("GET pages/{page}/{$}", func(w http.ResponseWriter, r *http.Request, prefix string, c *copy) {
		name := r.PathValue("page")
		part, ok := parts[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		visitor := r.FormValue("for")
		data := map[string]any{"Name": name, "For": visitor, "Way": r.PathValue("way"), "Links": names, "Part": template.HTML(part)}
		if name != "plain" {
			page, err := c.code.Page(name)
			if err != nil {
				log.Fatal(err)
			}
			key := prefix + name
			if name == "shop" {
				key = prefix + "basket" // one page puts something there, and the other takes it out
			}
			body, err := page.Body(key, map[string]string{"For": visitor})
			if err != nil {
				log.Fatal(err)
			}
			data["Head"], data["Body"] = page.Head(), body
		}
		c.mu.Lock()
		slow := c.slow
		c.mu.Unlock()
		if slow {
			time.Sleep(500 * time.Millisecond)
		}
		w.Header().Set("Cache-Control", "no-cache")
		if err := view.Execute(w, data); err != nil {
			log.Fatal(err)
		}
	})
	handle("GET static/", func(w http.ResponseWriter, r *http.Request, prefix string, c *copy) {
		c.mu.Lock()
		held := c.held
		c.mu.Unlock()
		<-held
		c.code.ServeHTTP(w, r)
	})
	handle("GET pages/search/words/{words}", func(w http.ResponseWriter, r *http.Request, prefix string, c *copy) {
		time.Sleep(200 * time.Millisecond)
		fmt.Fprintf(w, "3 pages with %s", r.PathValue("words"))
	})
	handle("POST pages/plain/order", func(w http.ResponseWriter, r *http.Request, prefix string, c *copy) {
		c.note("order " + r.FormValue("name"))
		http.Redirect(w, r, prefix+"pages/plain/?for=Bob", http.StatusSeeOther)
	})
	handle("POST pages/{page}/log", func(w http.ResponseWriter, r *http.Request, prefix string, c *copy) {
		var what string
		if err := json.NewDecoder(r.Body).Decode(&what); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		c.note(r.PathValue("page") + " " + what)
	})
	// The program that tests this asks what has arrived, holds the code back, and slows the pages down.
	handle("GET log", func(w http.ResponseWriter, r *http.Request, prefix string, c *copy) {
		c.mu.Lock()
		defer c.mu.Unlock()
		io.WriteString(w, strings.Join(c.log, "\n"))
	})
	handle("POST hold", func(w http.ResponseWriter, r *http.Request, prefix string, c *copy) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.held = make(chan bool)
	})
	handle("POST slow", func(w http.ResponseWriter, r *http.Request, prefix string, c *copy) {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.slow = true
	})
	handle("POST release", func(w http.ResponseWriter, r *http.Request, prefix string, c *copy) {
		c.mu.Lock()
		defer c.mu.Unlock()
		close(c.held)
	})
	http.HandleFunc("GET /scripts/{name}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, os.DirFS(os.Args[1]), r.PathValue("name"))
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("http://" + l.Addr().String() + "/")
	// Go's own protection refuses what the pages of other websites send. All that these pages send has to get through.
	log.Fatal(http.Serve(l, http.NewCrossOriginProtection().Handler(http.DefaultServeMux)))
}

func (c *copy) note(what string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.log = append(c.log, what)
}
