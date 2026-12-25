package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"unicode/utf16"

	"example.org/landing/landing"
	"example.org/landing/landing/form"
	"example.org/landing/order"
	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/webtest"
)

// good is an order with nothing wrong.
func good() url.Values {
	return url.Values{"key": {"k1"}, "name": {"A reader"}, "mail": {"reader@example.org"}, "kind": {"guide"}, "pages": {"48"}, "copies": {"20"}, "extras": {"ribbon", "box"}, "wish": {""}}
}

const (
	browser  = "text/html,application/xhtml+xml,*/*;q=0.8" // what a browser accepts when it sends the form itself
	pageCode = "*/*"
)

func post(t *testing.T, h http.Handler, accept string, f url.Values) (int, string) {
	t.Helper()
	r := httptest.NewRequest("POST", "/orders", strings.NewReader(f.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Accept", accept)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func get(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s: %d", path, w.Code)
	}
	return w.Body.String()
}

func open(t *testing.T) http.Handler {
	t.Helper()
	h, err := handler()
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// The directory static has to fit the page code. This fails if someone forgot
// to run "go generate".
func TestStaticIsNew(t *testing.T) {
	if out, err := exec.Command("go", "tool", "goweb", "build", "--check", "--out", "static", "./landing").CombinedOutput(); err != nil {
		t.Errorf("%s", out)
	}
}

// Every element that the page code names is on the page.
func TestElements(t *testing.T) {
	page := get(t, open(t), "/")
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		if ids[m[1]] {
			t.Errorf("two elements are called %s", m[1])
		}
		ids[m[1]] = true
	}
	for _, a := range landing.Page.Actions {
		if id := a.ID + a.Form; id != "" && !ids[id] {
			t.Errorf("no element for %s: %s", a.Name, id)
		}
	}
	for _, name := range order.Fields {
		if !ids[name] || !ids[name+"-wrong"] {
			t.Errorf("no elements for the question %s", name)
		}
	}
}

func TestExamples(t *testing.T) {
	h := open(t)
	shown := regexp.MustCompile(`<article id="example-(\w+)" class="[\w ]+">`)
	for query, want := range map[string]string{"": "recipes", "?example=story": "story", "?example=%3Cb%3E": "recipes"} {
		list := shown.FindAllStringSubmatch(get(t, h, "/"+query), -1)
		if len(list) != 1 || list[0][1] != want {
			t.Errorf("%q shows %v, want %s", query, list, want)
		}
	}
}

// The form without page code: the browser sends it, and the server writes a page.
func TestPlainForm(t *testing.T) {
	h := open(t)
	f := good()
	f.Set("name", `<b>"me"</b>`)
	f.Set("copies", "501")
	status, page := post(t, h, browser, f)
	if status != http.StatusUnprocessableEntity {
		t.Errorf("status %d", status)
	}
	for _, want := range []string{
		`<p id="copies-wrong" class="wrong">We print 1 to 500 copies.</p>`,
		`value="&lt;b&gt;&#34;me&#34;&lt;/b&gt;"`, `value="ribbon" checked`, `value="guide" checked`,
		`name="key" value="k1"`, `<div id="thanks" class="thanks" tabindex="-1" hidden>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page doesn't contain %s", want)
		}
	}
	status, page = post(t, h, browser, good())
	if status != http.StatusOK || !strings.Contains(page, `<strong id="number">B-0001</strong>`) || !strings.Contains(page, `action="/orders#order-title" hidden>`) {
		t.Errorf("status %d", status)
	}
}

func TestServer(t *testing.T) {
	h := open(t)
	// The same key is the same order, and another key is another one.
	for _, x := range []struct{ key, want string }{{"k1", "B-0001"}, {"k1", "B-0001"}, {"k2", "B-0002"}, {"k1", "B-0001"}, {"", "B-0003"}, {"", "B-0004"}} {
		f := good()
		f.Set("key", x.key)
		if status, body := post(t, h, pageCode, f); status != http.StatusOK || body != `{"number":"`+x.want+`","wrong":{}}`+"\n" {
			t.Errorf("key %q: %d %s", x.key, status, body)
		}
	}
	if status, body := post(t, h, pageCode, url.Values{"kind": {"other"}}); status != http.StatusUnprocessableEntity || !strings.Contains(body, `"wish":"Please tell us what kind of book it is."`) {
		t.Errorf("a wrong order: %d %s", status, body)
	}
	if status, _ := post(t, h, pageCode, url.Values{"wish": {strings.Repeat("x", 1<<16)}}); status != http.StatusBadRequest {
		t.Errorf("a very long order: %d", status)
	}
	r := httptest.NewRequest("POST", "/orders", strings.NewReader(good().Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("from another website: %d", w.Code)
	}
}

// When page code goes wrong, the server's log names the line of Go.
func TestMistakes(t *testing.T) {
	var out strings.Builder
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	h := open(t)
	send := func(text string) int {
		r := httptest.NewRequest("POST", "/mistakes", strings.NewReader(text))
		r.Header.Set("Referer", "http://example.org/?example=story")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}

	// The place of a text in the JavaScript, and in the Go code that it comes from.
	place := func(file string) (line, column int) {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		before, _, found := strings.Cut(string(data), "Please tell us what kind of book it is.")
		if !found {
			t.Fatalf("%s doesn't have the text", file)
		}
		start := strings.LastIndex(before, "\n") + 1
		return strings.Count(before, "\n") + 1, len(utf16.Encode([]rune(before[start:]))) + 1
	}
	var list struct {
		Pages map[string]struct{ Later map[string]string }
	}
	data, err := os.ReadFile("static/goweb.json")
	if err != nil || json.Unmarshal(data, &list) != nil {
		t.Fatal("static/goweb.json can't be read")
	}
	script := list.Pages["landing"].Later["form"]
	line, column := place("static/" + script)
	if status := send(fmt.Sprintf("Error: index out of range [5] with length 3\n    at a (http://example.org/static/%s:%d:%d)\n", script, line, column)); status != http.StatusNoContent {
		t.Errorf("status %d", status)
	}
	line, _ = place("order/order.go")
	if want := fmt.Sprintf(`at "http://example.org/?example=story" in "": "Error: index out of range [5] with length 3\n    at order.Check (example.org/landing/order/order.go:%d)\n"`+"\n", line); !strings.HasSuffix(out.String(), want) {
		t.Errorf("got %s want %s", out.String(), want)
	}
	if status := send(strings.Repeat("x", 1<<16+1)); status != http.StatusBadRequest {
		t.Errorf("a very long text: %d", status)
	}
}

// page runs the page code as ordinary Go and keeps what it changes.
type page struct {
	*webtest.Session[form.State]
	text   map[string]string
	hidden map[string]bool
	focus  string
	sent   []web.Effect
}

func (p *page) do(name string, e web.Event) {
	p.Fire(name, e)
	for _, e := range p.Steps[len(p.Steps)-1].Effects {
		switch e.Op {
		case "text":
			p.text[e.ID] = e.Text
		case "show":
			p.hidden[e.ID] = !e.On
		case "focus":
			p.focus = e.ID
		case "postform":
			p.sent = append(p.sent, e)
		}
	}
}

// fields is the event of a form with these answers.
func fields(f url.Values) web.Event {
	data, _ := json.Marshal(map[string]any{"Fields": f})
	return web.Event{Value: string(data), OK: true}
}

// The whole way of an order: the page code asks the real server, all in Go.
func TestOrder(t *testing.T) {
	h := open(t)
	p := &page{Session: webtest.Open(landing.Page, web.Start{}), text: map[string]string{}, hidden: map[string]bool{}}

	p.do("example", fields(url.Values{"example": {"story"}}))
	if p.hidden["example-story"] || !p.hidden["example-guide"] || !p.hidden["example-recipes"] {
		t.Errorf("hidden: %v", p.hidden)
	}

	// Nothing is wrong before someone presses Send.
	f := good()
	f.Set("mail", "reader")
	f.Del("kind")
	p.do("typed", fields(f))
	if p.text["mail-wrong"] != "" || p.text["price"] != "About €211.76" {
		t.Errorf("texts: %v", p.text)
	}
	p.do("send", fields(f))
	if p.text["mail-wrong"] == "" || p.text["kind-wrong"] == "" || p.focus != "mail" || len(p.sent) > 0 {
		t.Errorf("texts: %v, focus %s, sent %v", p.text, p.focus, p.sent)
	}
	p.do("typed", fields(good()))
	if p.text["mail-wrong"] != "" || p.text["status"] != "" {
		t.Errorf("texts: %v", p.text)
	}

	// Pressing Send twice sends once.
	p.do("send", fields(good()))
	p.do("send", fields(good()))
	if len(p.sent) != 1 || p.sent[0].Name != "/orders" {
		t.Fatalf("sent: %v", p.sent)
	}
	p.do("slow", web.Event{OK: true})
	if p.text["status"] != "Sending takes longer than usual. Please wait." {
		t.Errorf("status: %s", p.text["status"])
	}
	// The answer gets lost, so the person tries again.
	answer := func() web.Event {
		var f url.Values
		if err := json.Unmarshal([]byte(p.sent[len(p.sent)-1].Text), &f); err != nil {
			t.Fatal(err)
		}
		status, body := post(t, h, pageCode, f)
		return web.Event{OK: status < 300, Status: status, Body: body}
	}
	answer()
	p.do("answer", web.Event{Body: "Failed to fetch"})
	if !strings.HasPrefix(p.text["status"], "Your order did not arrive: Failed to fetch.") {
		t.Errorf("status: %s", p.text["status"])
	}
	p.do("send", fields(good()))
	p.do("answer", answer())
	if p.text["number"] != "B-0001" || p.hidden["thanks"] || !p.hidden["order"] || p.focus != "thanks" {
		t.Errorf("texts: %v, hidden: %v, focus: %s", p.text, p.hidden, p.focus)
	}

	// The server can know something that the page doesn't.
	p.do("answer", web.Event{Status: 422, Body: `{"wrong":{"copies":"We are out of paper."}}`})
	if p.text["copies-wrong"] != "We are out of paper." || p.focus != "copies" {
		t.Errorf("texts: %v, focus: %s", p.text, p.focus)
	}
	p.do("answer", web.Event{Status: 500, Body: "oops"})
	if !strings.Contains(p.text["status"], "the server had a problem (500)") {
		t.Errorf("status: %s", p.text["status"])
	}
}

func TestFiles(t *testing.T) {
	h := open(t)
	page := get(t, h, "/")
	for _, m := range regexp.MustCompile(`(?:src|href)="(/[^"#]*)"`).FindAllStringSubmatch(page, -1) {
		get(t, h, m[1])
	}
	s := httptest.NewServer(h)
	defer s.Close()
	r, err := http.Get(s.URL + "/static/goweb.json")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	if _, err := io.Copy(io.Discard, r.Body); err != nil || r.StatusCode != http.StatusNotFound {
		t.Errorf("the list of files: %d %v", r.StatusCode, err)
	}
}
