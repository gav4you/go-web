// Command landing is a small website for a made-up printer of short books. It
// shows how a Go server uses page code that is written in Go:
//
//	go run .
//
// The page switches between examples and checks a form before it sends it. Both
// also work without JavaScript, because the server can do the same.
//
// After a change in the directories landing or order, run "go generate" first.
package main

import (
	"cmp"
	"crypto/rand"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"example.org/landing/landing/form"
	"example.org/landing/order"
	"github.com/gav4you/go-web/platform/pages"
	"github.com/gav4you/go-web/platform/web"
)

//go:generate go tool goweb build --out static ./landing

//go:embed static page.html style.css
var files embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	flag.Parse()
	h, err := handler()
	if err != nil {
		log.Fatal(err)
	}
	l, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("open http://%s/\n", l.Addr())
	server := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second}
	log.Fatal(server.Serve(l))
}

// site is the page and the orders that came in.
type site struct {
	html   *template.Template
	code   pages.Page
	orders orders
}

func handler() (http.Handler, error) {
	static, err := fs.Sub(files, "static")
	if err != nil {
		return nil, err
	}
	code, err := pages.Read(static, "/static/")
	if err != nil {
		return nil, err
	}
	s := new(site)
	if s.code, err = code.Page("landing"); err != nil {
		return nil, err
	}
	s.code.Report = "/mistakes"
	if s.html, err = template.ParseFS(files, "page.html"); err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", code)
	mux.HandleFunc("GET /style.css", func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, files, "style.css") })
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		s.page(w, http.StatusOK, view{Example: r.FormValue("example")})
	})
	mux.HandleFunc("POST /orders", s.order)
	mux.HandleFunc("POST /mistakes", func(w http.ResponseWriter, r *http.Request) {
		text, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
		if err != nil {
			http.Error(w, "this is too long", http.StatusBadRequest)
			return
		}
		// Anyone can send anything. In quotes, a text can't look like other lines of the log.
		log.Printf("page code went wrong at %q in %q: %q", r.Referer(), r.UserAgent(), code.Where(string(text)))
		w.WriteHeader(http.StatusNoContent)
	})
	// Other websites can't send the form in the name of a visitor.
	return http.NewCrossOriginProtection().Handler(mux), nil
}

// example is one of the books that the page shows.
type example struct{ Name, Title, Text, Facts string }

var examples = []example{
	{"recipes", "Grandmother's kitchen", "Forty recipes from one family, with room for notes. The cover can be wiped clean.", "88 pages, 30 copies"},
	{"guide", "Nine walks from the station", "A guide for a jacket pocket, with a map for every walk and a ribbon to find it again.", "64 pages, 150 copies"},
	{"story", "The boat that stayed home", "A story for bedtime, written by a father and drawn by his daughter.", "24 pages, 12 copies"},
}

// view is what the template gets.
type view struct {
	Example  string // the one to show
	Examples []example
	Answers  web.Form // what was filled in, if the form comes back
	Wrong    map[string]string
	Key      string // names this order
	Number   string // of an order that was accepted

	Head, Body template.HTML
}

// Is reports whether a box or button of the form was picked.
func (v view) Is(name, value string) bool {
	for _, x := range v.Answers[name] {
		if x == value {
			return true
		}
	}
	return false
}

func (s *site) page(w http.ResponseWriter, status int, v view) {
	v.Examples = examples
	known := false
	for _, x := range examples {
		known = known || x.Name == v.Example
	}
	if !known {
		v.Example = examples[0].Name
	}
	v.Key = cmp.Or(v.Answers.Get("key"), rand.Text())
	v.Head = s.code.Head()
	var err error
	if v.Body, err = s.code.Body("landing", nil); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	var b strings.Builder
	if err := s.html.Execute(&b, v); err != nil {
		log.Print(err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store") // every page has a key of its own
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self' "+s.code.Policy()+"; connect-src 'self'; style-src 'self'; img-src 'self' data:; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	w.WriteHeader(status)
	fmt.Fprint(w, b.String())
}

// order takes an order, from page code or from the browser itself.
func (s *site) order(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	// Browsers ask for a page when they send a form themselves.
	native := strings.Contains(r.Header.Get("Accept"), "text/html")
	status, v := http.StatusOK, view{}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "this is not a form that can be read", http.StatusBadRequest)
		return
	}
	v.Answers = web.Form(r.PostForm)
	if v.Wrong = order.Check(v.Answers); len(v.Wrong) > 0 {
		status = http.StatusUnprocessableEntity
	} else {
		v.Number = s.orders.add(v.Answers)
	}
	if native {
		s.page(w, status, v)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(form.Reply{Number: v.Number, Wrong: v.Wrong})
}

// orders keeps what came in, until the program ends. A real shop would use a
// database.
type orders struct {
	mu   sync.Mutex
	list []web.Form
	keys map[string]int // the place in the list by the key of the form
}

// add keeps an order and returns its number. The same key again is the same
// order again, for example because the first answer got lost.
func (o *orders) add(f web.Form) string {
	o.mu.Lock()
	defer o.mu.Unlock()
	key := f.Get("key")
	at, known := o.keys[key]
	if !known || key == "" {
		at = len(o.list)
		o.list = append(o.list, f)
		if o.keys == nil {
			o.keys = map[string]int{}
		}
		o.keys[key] = at
	}
	return fmt.Sprintf("B-%04d", at+1)
}
