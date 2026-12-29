// Command between stands between a visitor and a website, as programs of hosts, companies and providers do, and
// changes what comes by. For each kind of change it prints a name, and the address where the changed website is:
//
//	html      the HTML is smaller
//	code      the JavaScript is smaller, too
//	address   the scripts come from another address
//	bar       a bar and scripts of somebody else are there
//	rocket    Cloudflare's Rocket Loader starts the scripts
//	none      no script runs
//
//	go run . ADDRESS LOADER
//
// ADDRESS is the website's, and LOADER is the file of Cloudflare's Rocket Loader.
package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
)

func main() {
	website, err := url.Parse(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	loader, err := os.ReadFile(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	// Go people use this one, and so does Hugo.
	m := minify.New()
	m.AddFunc("text/html", html.Minify)
	m.AddFunc("text/css", css.Minify)
	m.AddFuncRegexp(regexp.MustCompile("^(application|text)/javascript$"), js.Minify)
	smaller := func(kind string, text []byte) []byte {
		less, err := m.Bytes(kind, text)
		if err != nil {
			return text
		}
		return less
	}
	other := listen(website, nil, func(kind string, text []byte) []byte { return text })
	for _, c := range []struct {
		name string
		page func(text []byte) []byte
		file func(kind string, text []byte) []byte
	}{
		{"html", func(text []byte) []byte { return smaller("text/html", text) }, nil},
		{"code", func(text []byte) []byte { return smaller("text/html", text) }, smaller},
		{"address", func(text []byte) []byte { return bytes.ReplaceAll(text, []byte(` src="/`), []byte(` src="`+other)) }, nil},
		{"bar", bar, nil},
		{"rocket", rocket, nil},
		{"none", func(text []byte) []byte { return script.ReplaceAll(text, []byte(`<script type="text/plain">`)) }, nil},
	} {
		fmt.Printf("%s\t%s\n", c.name, listen(website, loader, func(kind string, text []byte) []byte {
			switch {
			case kind == "text/html":
				return c.page(text)
			case c.file != nil:
				return c.file(kind, text)
			}
			return text
		}))
	}
	select {}
}

// listen starts a server that gives out the website with this change, and returns its address.
func listen(website *url.URL, loader []byte, change func(kind string, text []byte) []byte) string {
	proxy := &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(website)
		r.Out.Header.Del("Accept-Encoding") // so that the text comes as it is
	}}
	proxy.ErrorLog = log.New(io.Discard, "", 0) // visitors who go on meanwhile
	proxy.ModifyResponse = func(r *http.Response) error {
		text, err := io.ReadAll(r.Body)
		if err != nil {
			return err
		}
		kind, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";")
		text = change(kind, text)
		r.Body = io.NopCloser(bytes.NewReader(text))
		r.ContentLength = int64(len(text))
		r.Header.Set("Content-Length", fmt.Sprint(len(text)))
		r.Header.Set("Access-Control-Allow-Origin", "*")
		return nil
	}
	mux := http.NewServeMux()
	mux.Handle("/", proxy)
	mux.HandleFunc("GET "+rocketLoader, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		w.Write(loader)
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go http.Serve(l, mux)
	return "http://" + l.Addr().String() + "/"
}

// bar puts something of its own at the start and at the end, as free hosts and the networks of hotels and
// companies do.
func bar(text []byte) []byte {
	page := string(text)
	page = strings.Replace(page, "<head>", `<head><script>window.visits = (window.visits || 0) + 1; addEventListener("click", () => { window.visits++; }, true);</script>`, 1)
	i := strings.Index(page, "<body")
	i += strings.Index(page[i:], ">") + 1
	page = page[:i] + `<div style="background: #eee; padding: 4px"><p>You use the network of the hotel</p><button>Close</button></div>` + page[i:]
	return []byte(strings.Replace(page, "</body>", `<script>document.body.append(document.createElement("div"));</script></body>`, 1))
}

const rocketLoader = "/cdn-cgi/scripts/7d0fa10a/cloudflare-static/rocket-loader.min.js"

var script = regexp.MustCompile(`<script([^>]*)>`)

// rocket does what Cloudflare does to a page before it sends its Rocket Loader with it: no script runs by itself,
// because its type is unknown. The loader starts them when the page is there.
func rocket(text []byte) []byte {
	const secret = "6b1f0c3a9d2e4f5a7b8c9d0e-"
	page := script.ReplaceAllStringFunc(string(text), func(tag string) string {
		switch {
		case strings.Contains(tag, `type="module"`):
			return strings.Replace(tag, `type="module"`, `type="`+secret+`module"`, 1)
		case strings.Contains(tag, "type="):
			return tag // data
		}
		return strings.Replace(tag, "<script", `<script type="`+secret+`text/javascript"`, 1)
	})
	return []byte(strings.Replace(page, "</body>", `<script src="`+rocketLoader+`" data-cf-settings="`+secret+`|49" defer></script></body>`, 1))
}
