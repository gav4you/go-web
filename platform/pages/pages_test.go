package pages

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"io"
	"net/http/httptest"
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
	head := regexp.MustCompile(`^<script type="importmap">(.*)</script>\n<script>(.*)</script>\n<script type="module" id="goweb-code" src="(.*)" integrity="(.*)"></script>$`).FindStringSubmatch(string(p.Head()))
	if head == nil {
		t.Fatalf("head: %s", p.Head())
	}
	var list struct{ Integrity map[string]string }
	if err := json.Unmarshal([]byte(head[1]), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Integrity) != 2 || list.Integrity["/x/second.js"] != asset.Integrity(second.Code) || list.Integrity["/x/third.js"] != asset.Integrity(third.Code) {
		t.Errorf("import map: %s", head[1])
	}
	digest := func(text string) string {
		sum := sha256.Sum256([]byte(text))
		return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	}
	if p.Policy() != digest(head[1])+" "+digest(head[2]) {
		t.Errorf("the policy %s is not about the import map and the script", p.Policy())
	}
	if head[3] != "/x/first.js" || head[4] != asset.Integrity(first.Code) {
		t.Errorf("opening module: %s", p.Head())
	}

	// One file needs no list. The script is the same with every form.
	p = New(first, nil, "order", "search")
	if p.Policy() != digest(head[2]) || strings.Contains(string(p.Head()), "importmap") {
		t.Errorf("one file: %q and %s", p.Policy(), p.Head())
	}
	if !strings.HasSuffix(string(p.Head()), ` data-forms="order search"></script>`) {
		t.Errorf("forms: %s", p.Head())
	}
}

func TestBody(t *testing.T) {
	p := New(first, map[string]File{"a": second, "b": third})
	p.Trace = true
	body, err := p.Body("k", map[string]string{"text": "</script><script>alert(1)</script>"})
	if err != nil {
		t.Fatal(err)
	}
	if want := `<script type="application/json" id="goweb">{"key":"k","modules":{"a":"/x/second.js","b":"/x/third.js"},"trace":true}</script>`; !strings.HasPrefix(string(body), want+"\n") {
		t.Errorf("body: %s", body)
	}
	if n := strings.Count(string(body), "</script>"); n != 2 {
		t.Errorf("the page's data ends its element: %s", body)
	}
	if _, err := p.Body("k", func() {}); err == nil {
		t.Error("a function was written as JSON")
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

func built() fstest.MapFS {
	file := func(text string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(text)} }
	long := strings.Repeat("later;", 100)
	list, _ := json.Marshal(asset.List{
		Version: asset.Version,
		Pages: map[string]asset.Code{
			"shop": {Opening: name("shop", "open"), Later: map[string]string{"cart": name("shop-cart", long)}, Forms: []string{"order"}},
			"news": {Opening: name("news", "open")},
		},
		Earlier: map[string]string{name("shop", "old"): "2026-12-01"},
	})
	return fstest.MapFS{
		asset.ListName:          file(string(list)),
		name("shop", "open"):    file("open"),
		name("news", "open"):    file("open"),
		name("shop", "old"):     file("old"),
		name("shop-cart", long): file(long),
		"secret.txt":            file("nothing to see here"),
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
		{"GET", "/static/../" + cart, 404},
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(x.method, x.path, nil))
		if w.Code != x.status || x.status != 200 && x.status != 405 && !strings.Contains(w.Body.String(), "not found") {
			t.Errorf("%s %s: %d %s", x.method, x.path, w.Code, w.Body)
		}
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
