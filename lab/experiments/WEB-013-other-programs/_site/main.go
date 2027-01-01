// Command site serves the page of a club, and prints its address.
package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"

	"PLATFORM/pages"
)

//go:generate go tool goweb build --out static ./club

//go:embed static
var files embed.FS

var view = template.Must(template.New("").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Join the running club</title>
<link rel="icon" href="data:,">
<style>body { font-family: sans-serif; background: #fff; color: #222 } .cookie-banner { background: #eee }</style>
{{.Head}}
</head>
<body>
<div id="cookies" class="cookie-banner cookie-consent" role="dialog" aria-label="Cookies">
<p>We use cookies.</p>
<button id="accept">Accept all cookies</button>
</div>
<h1>Join the running club</h1>
<p>We run every Tuesday, and everybody is welcome. A year costs <b id="price"></b>.</p>
<div id="offer" class="ad ad-banner banner-ads adsbox"></div>
<form id="join">
<p><label>Name <input id="name" name="name" autocomplete="name"></label></p>
<p><label>E-mail <input id="email" name="email" type="email" autocomplete="email"></label></p>
<p><label>Password <input id="password" name="password" type="password" autocomplete="new-password"></label></p>
<p><label>About you <textarea id="about" name="about" rows="4" cols="40"></textarea></label></p>
<p id="letters">0 letters</p>
<button id="send">Join</button>
</form>
<p id="joined"></p>
<h2>Members</h2>
<p><label>Search <input id="find" type="search" name="q"></label></p>
<ul id="members"></ul>
<p id="said"></p>
<div class="social-share share-buttons">
<button id="share" class="facebook-share twitter-share">Share</button>
<a href="https://www.facebook.com/sharer/sharer.php?u=club">Facebook</a>
</div>
<p id="shares"></p>
<p id="tip"></p>
<p id="goweb-waiting">A part of this page is missing.</p>
<p id="goweb-stopped" hidden>This page stopped.</p>
{{.Body}}
</body>
</html>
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
	page, err := code.Page("club")
	if err != nil {
		log.Fatal(err)
	}
	body, err := page.Body("club", map[string][]string{
		"Members": {"Anna", "Ben", "Chloe", "Hanna", "Jonathan"},
		"Offers":  {"Advertisement: running shoes", "Advertisement: 20% off", "Advertisement: the last pair"},
		"Tips":    {"Tip 1: start slowly", "Tip 2: drink enough", "Tip 3: sleep well"},
	})
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if err := view.Execute(w, map[string]any{"Head": page.Head(), "Body": body}); err != nil {
			log.Print(err)
		}
	})
	http.Handle("GET /static/", code)
	http.HandleFunc("GET /price", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "24 euros") })
	http.HandleFunc("POST /join", func(w http.ResponseWriter, r *http.Request) {
		var who struct{ Name, Email, About string }
		if err := json.NewDecoder(r.Body).Decode(&who); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "Welcome, %s. We write to %s. You said: %s", who.Name, who.Email, who.About)
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(l.Addr().(*net.TCPAddr).Port)
	log.Fatal(http.Serve(l, nil))
}
