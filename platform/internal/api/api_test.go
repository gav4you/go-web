package api

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/emit"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/client"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/course"
)

var site = sync.OnceValues(func() (*client.Site, error) {
	prog, err := emit.Load("../..", client.Sources...)
	if err != nil {
		return nil, err
	}
	s, err := client.New(prog, client.Options{Base: "/app/", Courses: 3, Native: true})
	if err != nil {
		return nil, err
	}
	for _, c := range s.Courses {
		s.LessonData(c)
	}
	return s, nil
})

func handler(t *testing.T) http.Handler {
	t.Helper()
	s, err := site()
	if err != nil {
		t.Fatal(err)
	}
	return Handler(s, new(Store))
}

type call struct {
	method, path, body string
	header             []string // name, value, name, value
	host               string
}

func (c call) do(h http.Handler) *httptest.ResponseRecorder {
	r := httptest.NewRequest(c.method, "http://127.0.0.1:8080"+c.path, strings.NewReader(c.body))
	if c.host != "" {
		r.Host = c.host
	}
	if c.method == "PUT" {
		r.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i < len(c.header); i += 2 {
		r.Header.Set(c.header[i], c.header[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestStatus(t *testing.T) {
	const good = `{"course":1,"position":5000,"done":false,"version":1,"key":"k-1"}`
	for _, c := range []struct {
		name string
		call
		want int
	}{
		{"home", call{method: "GET", path: "/app/"}, 200},
		{"course", call{method: "GET", path: "/app/course/2/"}, 200},
		{"course, headers only", call{method: "HEAD", path: "/app/course/2/"}, 200},
		{"course without a slash", call{method: "GET", path: "/app/course/2"}, 307},
		{"unknown course", call{method: "GET", path: "/app/course/4/"}, 404},
		{"other spelling", call{method: "GET", path: "/app/course/01/"}, 404},
		{"not a number", call{method: "GET", path: "/app/course/x/"}, 404},
		{"outside the base", call{method: "GET", path: "/course/1/"}, 404},
		{"source code", call{method: "GET", path: "/app/internal/api/api.go"}, 404},
		{"going up", call{method: "GET", path: "/app/..%2f..%2fgo.mod"}, 404},
		{"posting to a page", call{method: "POST", path: "/app/course/1/"}, 405},
		{"lesson", call{method: "GET", path: "/app/api/courses/1"}, 200},
		{"unknown lesson", call{method: "GET", path: "/app/api/courses/9"}, 404},
		{"unknown address", call{method: "GET", path: "/app/api/"}, 404},
		{"wrong method", call{method: "DELETE", path: "/app/api/progress/1"}, 404},

		{"change", call{method: "PUT", path: "/app/api/progress/1", body: good}, 200},
		{"change to an unknown course", call{method: "PUT", path: "/app/api/progress/9", body: good}, 404},
		{"change of another course", call{method: "PUT", path: "/app/api/progress/2", body: good}, 422},
		{"no body", call{method: "PUT", path: "/app/api/progress/1"}, 400},
		{"half a body", call{method: "PUT", path: "/app/api/progress/1", body: good[:20]}, 400},
		{"two bodies", call{method: "PUT", path: "/app/api/progress/1", body: good + good}, 400},
		{"something after it", call{method: "PUT", path: "/app/api/progress/1", body: good + "x"}, 400},
		{"unknown field", call{method: "PUT", path: "/app/api/progress/1", body: `{"admin":true}`}, 400},
		{"wrong type", call{method: "PUT", path: "/app/api/progress/1", body: `{"course":"1"}`}, 400},
		{"a fraction", call{method: "PUT", path: "/app/api/progress/1", body: strings.Replace(good, "5000", "0.5", 1)}, 400},
		{"a list", call{method: "PUT", path: "/app/api/progress/1", body: `[]`}, 400},
		{"null", call{method: "PUT", path: "/app/api/progress/1", body: `null`}, 422},
		{"below zero", call{method: "PUT", path: "/app/api/progress/1", body: strings.Replace(good, "5000", "-1", 1)}, 422},
		{"after the end", call{method: "PUT", path: "/app/api/progress/1", body: strings.Replace(good, "5000", "24001", 1)}, 422},
		{"no key", call{method: "PUT", path: "/app/api/progress/1", body: strings.Replace(good, "k-1", "", 1)}, 422},
		{"too long", call{method: "PUT", path: "/app/api/progress/1", body: strings.Replace(good, "k-1", strings.Repeat("k", 5000), 1)}, 413},
		{"not JSON", call{method: "PUT", path: "/app/api/progress/1", body: good, header: []string{"Content-Type", "text/plain"}}, 415},
		{"no type", call{method: "PUT", path: "/app/api/progress/1", body: good, header: []string{"Content-Type", ""}}, 415},
		{"from another site", call{method: "PUT", path: "/app/api/progress/1", body: good, header: []string{"Sec-Fetch-Site", "cross-site"}}, 403},
		{"from another origin", call{method: "PUT", path: "/app/api/progress/1", body: good, header: []string{"Origin", "https://example.com"}}, 403},
		{"another host name", call{method: "GET", path: "/app/", host: "example.com"}, 421},
		{"localhost", call{method: "GET", path: "/app/", host: "localhost:8080"}, 200},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := c.do(handler(t))
			if w.Code != c.want {
				t.Errorf("got %d, want %d: %s", w.Code, c.want, w.Body)
			}
			if strings.HasPrefix(c.path, "/app/api/") && w.Code != 200 && w.Code != 403 {
				var e struct{ Error string }
				if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil || e.Error == "" {
					t.Errorf("the answer doesn't say what is wrong: %q", w.Body)
				}
			}
		})
	}
}

func change(version, position int, key string) string {
	data, _ := json.Marshal(course.Progress{Course: 1, Position: position, Version: version, Key: key})
	return string(data)
}

func TestProgress(t *testing.T) {
	h := handler(t)
	put := func(body string) (int, course.Progress) {
		w := call{method: "PUT", path: "/app/api/progress/1", body: body}.do(h)
		var p course.Progress
		if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		return w.Code, p
	}
	first := change(1, 100, "a-1")
	if code, p := put(first); code != 200 || p.Position != 100 {
		t.Errorf("first change: %d %+v", code, p)
	}
	if code, p := put(first); code != 200 || p.Version != 1 {
		t.Errorf("the same change again: %d %+v", code, p)
	}
	if code, p := put(change(1, 200, "b-1")); code != 409 || p.Key != "a-1" {
		t.Errorf("another first change: %d %+v", code, p)
	}
	if code, p := put(change(2, 200, "b-1")); code != 200 || p.Position != 200 {
		t.Errorf("second change: %d %+v", code, p)
	}
	if code, p := put(first); code != 409 || p.Key != "b-1" {
		t.Errorf("an old change again: %d %+v", code, p)
	}
	// The page opens at the stored place.
	w := call{method: "GET", path: "/app/course/1/"}.do(h)
	if !strings.Contains(w.Body.String(), `"position":200`) {
		t.Error("the page does not know the stored place")
	}
}

// Of many pages that send a change at the same time, one wins.
func TestSameTime(t *testing.T) {
	h := handler(t)
	var wait sync.WaitGroup
	codes := make([]int, 100)
	for i := range codes {
		wait.Go(func() {
			codes[i] = call{method: "PUT", path: "/app/api/progress/1", body: change(1, i, fmt.Sprint("p-", i))}.do(h).Code
		})
	}
	wait.Wait()
	won := 0
	for _, c := range codes {
		if c == 200 {
			won++
		} else if c != 409 {
			t.Errorf("got status %d", c)
		}
	}
	if won != 1 {
		t.Errorf("%d changes were stored, want 1", won)
	}
}

// A client that stops in the middle of a request doesn't hold the server up.
func TestStalledBody(t *testing.T) {
	defer func(old time.Duration) { timeout = old }(timeout)
	timeout = 50 * time.Millisecond
	s := httptest.NewServer(handler(t))
	defer s.Close()
	body, end := io.Pipe()
	defer end.Close()
	go io.WriteString(end, `{"course":1,`)
	r, err := http.NewRequest("PUT", s.URL+"/app/api/progress/1", body)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Content-Type", "application/json")
	start := time.Now()
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if took := time.Since(start); res.StatusCode != 408 && res.StatusCode != 503 || took > 5*time.Second {
		t.Errorf("got %d after %v", res.StatusCode, took)
	}
}

func TestCaching(t *testing.T) {
	h := handler(t)
	s, _ := site()
	var name string
	for _, n := range s.Names() {
		if strings.HasPrefix(n, "assets/lesson-") && strings.Count(n, "-") == 1 {
			name = n
		}
	}
	w := call{method: "GET", path: "/app/" + name}.do(h)
	if w.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" || w.Header().Get("Content-Encoding") != "" {
		t.Errorf("headers of a fixed file: %v", w.Header())
	}
	plain := w.Body.String()
	w = call{method: "GET", path: "/app/" + name, header: []string{"Accept-Encoding", "br, gzip;q=0.8"}}.do(h)
	z, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := io.ReadAll(z); string(data) != plain || w.Header().Get("Vary") != "Accept-Encoding" {
		t.Errorf("the compressed file differs, or its headers are wrong: %v", w.Header())
	}
	if w := (call{method: "GET", path: "/app/" + name, header: []string{"Accept-Encoding", "gzip;q=0"}}).do(h); w.Header().Get("Content-Encoding") != "" {
		t.Error("compressed for a client that doesn't want it")
	}
	w = call{method: "GET", path: "/app/course/1/"}.do(h)
	if w.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("headers of a page: %v", w.Header())
	}
	if w := (call{method: "GET", path: "/app/course/1/", header: []string{"If-None-Match", w.Header().Get("ETag")}}).do(h); w.Code != 304 || w.Body.Len() > 0 {
		t.Errorf("a page that didn't change: %d", w.Code)
	}
	w = call{method: "GET", path: "/app/api/courses/1", header: []string{"Range", "bytes=0-3"}}.do(h)
	if w.Code != 206 || w.Body.Len() != 4 {
		t.Errorf("a part of a file: %d, %d bytes", w.Code, w.Body.Len())
	}
}
