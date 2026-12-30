package pages

import (
	_ "embed"
	"net/http"

	"github.com/gav4you/go-web/platform/internal/asset"
)

//go:embed offline.js
var offline string

var keeper = asset.New("offline.js", "text/javascript; charset=utf-8", []byte(script(offline, false)), "")

// Offline gives out the file with which browsers keep the pages that have its address in
// Page.Offline. It only works for pages in the folder of that address, and below it. So a
// website usually has it at the top:
//
//	mux.HandleFunc("GET /offline.js", pages.Offline)
//
// To stop keeping pages, take this line away. As soon as the server has nothing at the
// address any more, browsers remove all that they have kept, when their owner opens a page
// of the website the next time.
func Offline(w http.ResponseWriter, r *http.Request) {
	// A policy that is meant for pages would forbid the file to ask for them.
	w.Header().Del("Content-Security-Policy")
	keeper.ServeHTTP(w, r)
}
