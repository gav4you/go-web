package pages

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"io"
	"log"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gav4you/go-web/platform/internal/asset"
)

var (
	first  = File{"/x/first.js", []byte("first")}
	second = File{"/x/second.js", []byte("second")}
	third  = File{"/x/third.js", []byte("third")}
)

func TestHead(t *testing.T) {
	p := New(first, map[string]File{"a": second, "b": third})
	head := regexp.MustCompile(`^<meta name="turbo-cache-control" content="no-cache">\n<script>(.*)</script>\n<script type="module" id="goweb-code" src="(.*)" integrity="(.*)"></script>$`).FindStringSubmatch(string(p.Head()))
	if head == nil {
		t.Fatalf("head: %s", p.Head())
	}
	if head[2] != "/x/first.js" || head[3] != asset.Integrity(first.Code) {
		t.Errorf("opening module: %s", p.Head())
	}

	// The script is the same with every form.
	forms := New(first, nil, "order", "search")
	if want := strings.TrimSuffix(head[0], "></script>") + ` data-forms="order search"></script>`; string(forms.Head()) != want {
		t.Errorf("forms: %s", forms.Head())
	}

	// A page that tells the server what goes wrong has another script.
	forms.Report = `/mistakes?a=1&b="2"`
	before, told, _ := strings.Cut(string(forms.Head()), "<script>")
	reports, element, _ := strings.Cut(told, "</script>\n")
	if !strings.Contains(reports, "sendBeacon") || strings.Contains(head[1], "sendBeacon") {
		t.Errorf("only a page with an address reports what goes wrong: %s", told)
	}
	if want := ` data-forms="order search" data-report="/mistakes?a=1&amp;b=&#34;2&#34;"></script>`; !strings.HasSuffix(element, want) {
		t.Errorf("report: %s", element)
	}

	// Browsers run neither element without the nonce, if the server demands one.
	forms.Nonce = `a"b`
	if got, want := string(forms.Head()), before+`<script nonce="a&#34;b">`+told; got != strings.TrimSuffix(want, "></script>")+` nonce="a&#34;b"></script>` {
		t.Errorf("nonce: %s", got)
	}
	for _, script := range []string{head[1], reports} {
		sum := sha256.Sum256([]byte(script))
		if digest := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"; !strings.Contains(p.Policy(), digest) || !strings.Contains(forms.Policy(), digest) {
			t.Errorf("the policy %s doesn't allow the script %s", p.Policy(), script)
		}
		// All lines of the script become one.
		if strings.Contains(script, "//") {
			t.Errorf("a comment behind code hides everything after it: %s", script)
		}
	}
}

func TestBody(t *testing.T) {
	p := New(first, map[string]File{"a": second, "b": third})
	p.Trace = true
	body, err := p.Body("k", map[string]string{"text": "</script><script>alert(1)</script>"})
	if err != nil {
		t.Fatal(err)
	}
	list := `{"a":["/x/second.js","` + asset.Integrity(second.Code) + `"],"b":["/x/third.js","` + asset.Integrity(third.Code) + `"]}`
	if want := `<script type="application/json" data-code="/x/first.js" data-hx-history="false" id="goweb">{"key":"k","modules":` + list + `,"trace":true}</script>`; !strings.HasPrefix(string(body), want+"\n") {
		t.Errorf("body: %s", body)
	}
	if n := strings.Count(string(body), "</script>"); n != 2 {
		t.Errorf("the page's data ends its element: %s", body)
	}
	if _, err := p.Body("k", func() {}); err == nil {
		t.Error("a function was written as JSON")
	}
	// The forms stand here, too, where nothing on the way changes them.
	forms, err := New(first, nil, "order", "search").Body("k", nil)
	if want := `<script type="application/json" data-code="/x/first.js" data-hx-history="false" data-forms="order search" id="goweb">`; err != nil || !strings.HasPrefix(string(forms), want) {
		t.Errorf("with forms: %s %v", forms, err)
	}

	// A template puts both into a page without changing them.
	var b strings.Builder
	if err := template.Must(template.New("").Parse("{{.Head}}|{{.Body}}")).Execute(&b, struct{ Head, Body template.HTML }{p.Head(), body}); err != nil {
		t.Fatal(err)
	}
	if b.String() != string(p.Head()+"|"+body) {
		t.Errorf("in a template: %s", b.String())
	}
}

// name gives a file the name that goweb build would.
func name(stem, code string) string {
	sum := sha256.Sum256([]byte(code))
	return stem + "-" + hex.EncodeToString(sum[:])[:16] + ".js"
}

func file(data []byte) *fstest.MapFile { return &fstest.MapFile{Data: data} }

func built() fstest.MapFS {
	long := strings.Repeat("later;", 100)
	list, _ := json.Marshal(asset.List{
		Version: asset.Version,
		Pages: map[string]asset.Names{
			"shop": {Opening: name("shop", "open"), Later: map[string]string{"cart": name("shop-cart", long)}, Forms: []string{"order"}},
			"news": {Opening: name("news", "open")},
		},
		Earlier: map[string]string{name("shop", "old"): "2026-12-01"},
		Hints:   name("hints", "hints"),
	})
	return fstest.MapFS{
		asset.ListName:          file(list),
		name("shop", "open"):    file([]byte("open")),
		name("news", "open"):    file([]byte("open")),
		name("shop", "old"):     file([]byte("old")),
		name("shop-cart", long): file([]byte(long)),
		name("hints", "hints"):  file([]byte("hints")),
		"secret.txt":            file([]byte("nothing to see here")),
	}
}

func TestSet(t *testing.T) {
	files := built()
	s, err := Read(files, "/static/")
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Page("shop")
	if err != nil {
		t.Fatal(err)
	}
	if head := string(p.Head()); !strings.Contains(head, `src="/static/`+name("shop", "open")+`"`) || !strings.Contains(head, `data-forms="order"`) {
		t.Errorf("head: %s", head)
	}
	if _, err := s.Page("shp"); err == nil || !strings.Contains(err.Error(), `"news" "shop"`) {
		t.Errorf("a page that isn't there: %v", err)
	}

	cart := name("shop-cart", strings.Repeat("later;", 100))
	r := httptest.NewRequest("GET", "/static/"+cart, nil)
	r.Header.Set("Accept-Encoding", "gzip, br")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	z, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := io.ReadAll(z); string(data) != string(files[cart].Data) {
		t.Errorf("%s: %s", cart, data)
	}
	if h := w.Header(); h.Get("Content-Type") != "text/javascript; charset=utf-8" || h.Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Errorf("headers: %v", h)
	}
	for _, x := range []struct {
		method, path string
		status       int
	}{
		{"HEAD", "/static/" + cart, 200},
		{"GET", "/static/" + name("shop", "old"), 200},
		{"POST", "/static/" + cart, 405},
		{"GET", "/static/goweb.json", 404},
		{"GET", "/static/secret.txt", 404},
		{"GET", "/static/", 404},
		{"GET", "/static/../secret.txt", 404},
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(x.method, x.path, nil))
		if w.Code != x.status || x.status != 200 && x.status != 405 && !strings.Contains(w.Body.String(), "not found") {
			t.Errorf("%s %s: %d %s", x.method, x.path, w.Code, w.Body)
		}
		if keep := w.Header().Get("Cache-Control"); x.status == 404 && keep != "no-store" {
			t.Errorf("%s %s: services in front may keep this answer: %q", x.method, x.path, keep)
		}
	}
}

// A server in front of this one can put the website into a folder, and take the folder
// away again before it asks this one. http.StripPrefix can take away everything.
func TestInAFolder(t *testing.T) {
	files := built()
	s, err := Read(files, "/shop/static/")
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Page("shop")
	if err != nil {
		t.Fatal(err)
	}
	if head := string(p.Head()); !strings.Contains(head, `src="/shop/static/`+name("shop", "open")+`"`) {
		t.Errorf("head: %s", head)
	}
	cart := name("shop-cart", strings.Repeat("later;", 100))
	for _, front := range []string{"/shop/static/", "/static/", "/", ""} {
		for file, want := range map[string]string{cart: string(files[cart].Data), "goweb.json": "", "secret.txt": "", "": ""} {
			r := httptest.NewRequest("GET", "/", nil)
			r.URL.Path = front + file
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)
			if want != "" && w.Body.String() != want || w.Code == 200 != (want != "") {
				t.Errorf("%q: %d %.40s", r.URL.Path, w.Code, w.Body)
			}
		}
	}
}

// A directory can have files that goweb build didn't write, such as the style sheet
// of a server. Whoever asks for them gets nothing, and the maker reads why, once.
func TestOthersInTheDirectory(t *testing.T) {
	files := built()
	files["app.css"] = file([]byte("h1 { color: green }"))
	s, err := Read(files, "/static/")
	if err != nil {
		t.Fatal(err)
	}
	var said bytes.Buffer
	log.SetOutput(&said)
	defer log.SetOutput(os.Stderr)
	for _, path := range []string{"app.css", "app.css", "goweb.json", "other.css", "../app.css", ""} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/static/"+path, nil))
		if w.Code != 404 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
	if text := said.String(); strings.Count(text, "\n") != 1 || !strings.Contains(text, `mux.Handle("GET /static/app.css", ...)`) {
		t.Errorf("the log says %q", text)
	}
}

// Middleware that compresses every answer works in one of these ways. The browser gets
// each file as it was built.
func TestBehindMiddleware(t *testing.T) {
	files := built()
	s, err := Read(files, "/static/")
	if err != nil {
		t.Fatal(err)
	}
	cart := name("shop-cart", strings.Repeat("later;", 100))
	for how, x := range map[string]struct {
		before map[string]string                             // what it writes into the header first
		wraps  func(h http.Header, data []byte) (again bool) // whether it compresses what is written then
	}{
		"none":            {nil, func(http.Header, []byte) bool { return false }},
		"looks":           {nil, func(h http.Header, _ []byte) bool { return h.Get("Content-Encoding") == "" }},
		"Echo's":          {map[string]string{"Vary": "Accept-Encoding"}, func(http.Header, []byte) bool { return true }},
		"many websites'":  {map[string]string{"Content-Encoding": "gzip"}, func(http.Header, []byte) bool { return true }},
		"with small ones": {map[string]string{"Vary": "Origin, accept-encoding"}, func(http.Header, []byte) bool { return true }},
		"Gin's": {map[string]string{"Content-Encoding": "gzip", "Vary": "Accept-Encoding"}, func(h http.Header, data []byte) bool {
			if bytes.HasPrefix(data, []byte{0x1f, 0x8b}) {
				h.Del("Content-Encoding")
				return false
			}
			return true
		}},
	} {
		for _, accept := range []string{"gzip, deflate, br, zstd", "br", ""} {
			r := httptest.NewRequest("GET", "/static/"+cart, nil)
			r.Header.Set("Accept-Encoding", accept)
			w := httptest.NewRecorder()
			if strings.Contains(accept, "gzip") {
				for key, value := range x.before {
					w.Header().Set(key, value)
				}
			}
			s.ServeHTTP(w, r)
			body, h := w.Body.Bytes(), w.Header()
			if strings.Contains(accept, "gzip") && x.wraps(h, body) {
				var b bytes.Buffer
				z := gzip.NewWriter(&b)
				z.Write(body)
				z.Close()
				body = b.Bytes()
				h.Set("Content-Encoding", "gzip")
			}
			if h.Get("Content-Encoding") == "gzip" {
				z, err := gzip.NewReader(bytes.NewReader(body))
				if err != nil {
					t.Errorf("behind %s, for %q: %v", how, accept, err)
					continue
				}
				body, _ = io.ReadAll(z)
			}
			if string(body) != string(files[cart].Data) {
				t.Errorf("behind %s, for %q, the browser gets %.20q", how, accept, body)
			}
			if !strings.Contains(strings.ToLower(h.Get("Vary")), "accept-encoding") {
				t.Errorf("behind %s, for %q: Vary: %s", how, accept, h.Get("Vary"))
			}
		}
	}
}

// The files are the same for everybody, whatever others have written into Vary by then.
// With Cookie in it, a browser loads them again whenever a cookie has changed.
func TestSameForEverybody(t *testing.T) {
	s, err := Read(built(), "/static/")
	if err != nil {
		t.Fatal(err)
	}
	cart, small := name("shop-cart", strings.Repeat("later;", 100)), name("shop", "old")
	for before, want := range map[string][2]string{
		"":                                {"Accept-Encoding", ""},
		"Cookie":                          {"Accept-Encoding", ""},
		"*":                               {"Accept-Encoding", ""},
		"Origin":                          {"Origin, Accept-Encoding", "Origin"},
		"Accept-Language, origin, Cookie": {"Origin, Accept-Encoding", "Origin"},
		"accept-encoding, Cookie":         {"Accept-Encoding", "Accept-Encoding"},
	} {
		for i, file := range []string{cart, small} {
			w := httptest.NewRecorder()
			for _, one := range strings.Split(before, ", ") {
				if one != "" {
					w.Header().Add("Vary", one)
				}
			}
			s.ServeHTTP(w, httptest.NewRequest("GET", "/static/"+file, nil))
			if vary := strings.Join(w.Header().Values("Vary"), ", "); w.Code != 200 || vary != want[i] {
				t.Errorf("%s, with Vary: %s from others: %d, Vary: %s, want %s", file, before, w.Code, vary, want[i])
			}
		}
	}
}

// within puts the files into a directory, as go:embed does.
func within(dir string, files fstest.MapFS) {
	for name, file := range maps.Clone(files) {
		delete(files, name)
		files[dir+"/"+name] = file
	}
}

func TestReadRefuses(t *testing.T) {
	cart := name("shop-cart", strings.Repeat("later;", 100))
	for _, x := range []struct {
		what   string
		prefix string
		change func(fstest.MapFS)
		want   string
	}{
		{"no list", "/s/", func(f fstest.MapFS) { delete(f, asset.ListName) }, "goweb build writes this file"},
		{"another directory", "/s/", func(f fstest.MapFS) { within("static", f) }, `it is in the directory "static" there, and fs.Sub(files, "static") gives`},
		{"a directory in another one", "/s/", func(f fstest.MapFS) { within("web/static", f) }, `fs.Sub(files, "web/static") gives`},
		{"a broken list", "/s/", func(f fstest.MapFS) { f[asset.ListName].Data = []byte("{") }, "goweb.json: "},
		{"another version", "/s/", func(f fstest.MapFS) { f[asset.ListName].Data = []byte(`{"pages":{}}`) }, "run goweb build again"},
		{"a changed file", "/s/", func(f fstest.MapFS) { f[cart].Data = []byte("other") }, "page shop: " + cart + " was changed"},
		{"a missing file", "/s/", func(f fstest.MapFS) { delete(f, cart) }, "page shop: "},
		{"a missing file of an earlier version", "/s/", func(f fstest.MapFS) { delete(f, name("shop", "old")) }, "an earlier version: "},
		{"a prefix without its slash", "/s", func(fstest.MapFS) {}, "start and end with a slash"},
		{"a relative prefix", "s/", func(fstest.MapFS) {}, "start and end with a slash"},
	} {
		files := built()
		x.change(files)
		if _, err := Read(files, x.prefix); err == nil || !strings.Contains(err.Error(), x.want) {
			t.Errorf("%s: %v, want %q", x.what, err, x.want)
		}
	}
}
