package pages

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOffline(t *testing.T) {
	p := New(first, map[string]File{"a": second})
	plain, err := p.Body("k", nil)
	if err != nil || strings.Contains(string(plain), "offline") {
		t.Errorf("a page that doesn't ask for it: %s %v", plain, err)
	}
	for _, x := range []struct{ address, nonce, want string }{
		{"/offline.js", "", `<script async id="goweb-offline" src="/offline.js"></script>`},
		{`/a"b/offline.js`, "x<y", `<script async id="goweb-offline" src="/a&#34;b/offline.js" nonce="x&lt;y"></script>`},
	} {
		p.Offline, p.Nonce = x.address, x.nonce
		body, err := p.Body("k", nil)
		if want := string(plain) + "\n" + x.want; err != nil || string(body) != want {
			t.Errorf("got  %s %v\nwant %s", body, err, want)
		}
	}
}

// The service worker makes requests of its own, for all pages in its folder. A policy
// that middleware writes into each answer would forbid them, and nobody could open the
// website any more.
func TestOfflineBehindMiddleware(t *testing.T) {
	const policy = "Content-Security-Policy"
	mux := http.NewServeMux()
	mux.HandleFunc("GET /offline.js", Offline)
	strict := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(policy, "default-src 'none'")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Vary", "Cookie")
		mux.ServeHTTP(w, r)
	})
	ask := func(key, value string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/offline.js", nil)
		r.Header.Set(key, value)
		w := httptest.NewRecorder()
		strict.ServeHTTP(w, r)
		return w
	}
	w := ask("Accept", "*/*")
	h := w.Header()
	if h.Values(policy) != nil {
		t.Errorf("%s: %s", policy, h.Get(policy))
	}
	for key, want := range map[string]string{"Content-Type": "text/javascript; charset=utf-8", "Cache-Control": "no-cache", "Vary": "Accept-Encoding"} {
		if got := h.Get(key); got != want {
			t.Errorf("%s: %q, not %q", key, got, want)
		}
	}
	if code := w.Body.String(); w.Code != 200 || !strings.HasPrefix(code, "if (self.document) {") || strings.Contains(code, "\n") {
		t.Errorf("%d %.100q", w.Code, code)
	}
	if w := ask("If-None-Match", h.Get("ETag")); w.Code != 304 {
		t.Errorf("for a browser that has the file: %d", w.Code)
	}
}
