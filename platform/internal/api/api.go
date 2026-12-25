// Package api is the native server of the demonstration: the pages, and a small
// JSON API for lessons and progress.
//
//	GET /api/courses/{id}   what the player needs for a course
//	PUT /api/progress/{id}  stores a change of someone's progress
//
// It is made for one person on their own computer. It keeps progress in memory
// and knows no accounts.
package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/client"
	"github.com/gav4you/Golang-Development-Project/go-web-platform/platform/internal/course"
)

const maxBody = 4 << 10 // bytes in a request

var timeout = 5 * time.Second // for the body of a request, and for its answer

// Store keeps the progress of one person.
type Store struct {
	mu   sync.Mutex
	list map[int]course.Progress
}

// Get returns the progress in a course.
func (s *Store) Get(id int) course.Progress {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.list[id]
	p.Course = id
	return p
}

// Put applies a change and returns what the store holds after it.
func (s *Store) Put(id int, change course.Progress, length int) (course.Progress, course.Outcome) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.list[id]
	now.Course = id
	next, outcome := course.Apply(now, change, length)
	if outcome == course.Accepted {
		if s.list == nil {
			s.list = map[int]course.Progress{}
		}
		s.list[id] = next
	}
	return next, outcome
}

// Handler serves a site and its API.
func Handler(site *client.Site, store *Store) http.Handler {
	base := site.Options.Base
	api := http.NewServeMux()
	api.HandleFunc("GET "+base+"api/courses/{id}", func(w http.ResponseWriter, r *http.Request) {
		c := find(site, r)
		if c == nil {
			fail(w, http.StatusNotFound, "there is no such course")
			return
		}
		f := site.LessonData(*c)
		w.Header().Set("Content-Type", f.Type)
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("ETag", `"`+f.Digest[:32]+`"`)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(f.Data))
	})
	api.HandleFunc("PUT "+base+"api/progress/{id}", func(w http.ResponseWriter, r *http.Request) {
		c := find(site, r)
		if c == nil {
			fail(w, http.StatusNotFound, "there is no such course")
			return
		}
		change, status, err := read(w, r)
		if err != nil {
			fail(w, status, err.Error())
			return
		}
		if change.Course != c.ID {
			fail(w, http.StatusUnprocessableEntity, "the change is about another course")
			return
		}
		now, outcome := store.Put(c.ID, change, c.Clip.Length)
		switch outcome {
		case course.Accepted, course.Repeated:
			reply(w, http.StatusOK, now)
		case course.Conflict:
			reply(w, http.StatusConflict, now)
		default:
			fail(w, http.StatusUnprocessableEntity, "the position, version or key is not valid")
		}
	})
	api.HandleFunc(base+"api/", func(w http.ResponseWriter, r *http.Request) {
		fail(w, http.StatusNotFound, "there is nothing at this address")
	})

	mux := http.NewServeMux()
	mux.Handle(base+"api/", patient(http.NewCrossOriginProtection().Handler(http.TimeoutHandler(api, 2*timeout, `{"error":"the server took too long"}`))))
	mux.HandleFunc("GET "+base+"{$}", func(w http.ResponseWriter, r *http.Request) {
		f, err := site.HomePage()
		serve(w, r, f, err)
	})
	mux.HandleFunc("GET "+base+"course/{id}/{$}", func(w http.ResponseWriter, r *http.Request) {
		c := find(site, r)
		if c == nil {
			missing(w, r, site)
			return
		}
		f, err := site.CoursePage(*c, store.Get(c.ID))
		serve(w, r, f, err)
	})
	mux.HandleFunc(base+"{path...}", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "this address only has a file", http.StatusMethodNotAllowed)
			return
		}
		f := site.Files[r.PathValue("path")]
		if f == nil {
			missing(w, r, site)
			return
		}
		serve(w, r, f, nil)
	})
	return local(mux)
}

// patient limits how long a client may take to send its request. Without it, the
// server would wait for the rest of a body before it answers.
func patient(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A test's recorder has no connection, and no deadline either.
		if err := http.NewResponseController(w).SetReadDeadline(time.Now().Add(timeout)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// find returns the course that an address names. A number has one spelling, so
// that a page has one address.
func find(site *client.Site, r *http.Request) *course.Course {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || strconv.Itoa(id) != r.PathValue("id") {
		return nil
	}
	return site.Course(id)
}

// read reads one change from the body of a request.
func read(w http.ResponseWriter, r *http.Request) (course.Progress, int, error) {
	var p course.Progress
	if kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || kind != "application/json" {
		return p, http.StatusUnsupportedMediaType, errors.New("the body has to be application/json")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		var big *http.MaxBytesError
		if errors.As(err, &big) {
			return p, http.StatusRequestEntityTooLarge, errors.New("the body is too long")
		}
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return p, http.StatusRequestTimeout, errors.New("the body took too long to arrive")
		}
		return p, http.StatusBadRequest, errors.New("the body is not a valid change")
	}
	if _, err := dec.Token(); err != io.EOF {
		return p, http.StatusBadRequest, errors.New("the body holds more than one change")
	}
	return p, 0, nil
}

func reply(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write(data)
}

func fail(w http.ResponseWriter, status int, why string) {
	reply(w, status, struct {
		Error string `json:"error"`
	}{why})
}

func missing(w http.ResponseWriter, r *http.Request, site *client.Site) {
	f, err := site.MissingPage()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", f.Type)
	w.WriteHeader(http.StatusNotFound)
	if r.Method != http.MethodHead {
		w.Write(f.Data)
	}
}

func serve(w http.ResponseWriter, r *http.Request, f *client.File, err error) {
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", f.Type)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-cache")
	if f.Fixed {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	data, tag := f.Data, f.Digest[:32]
	if f.Zipped != nil {
		h.Set("Vary", "Accept-Encoding")
		if acceptsGzip(r.Header.Get("Accept-Encoding")) {
			h.Set("Content-Encoding", "gzip")
			data, tag = f.Zipped, tag+"-gzip"
		}
	}
	h.Set("ETag", `"`+tag+`"`)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
}

func acceptsGzip(header string) bool {
	for part := range strings.SplitSeq(header, ",") {
		name, q, _ := strings.Cut(part, ";")
		if strings.TrimSpace(name) == "gzip" {
			return strings.ReplaceAll(q, " ", "") != "q=0"
		}
	}
	return false
}

// local only answers requests that name this computer. It keeps a web page that
// points its own name at this computer from reading the demonstration's data.
func local(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		host = strings.Trim(host, "[]")
		if ip := net.ParseIP(host); host != "localhost" && ip == nil {
			http.Error(w, "this server only answers to an IP address or localhost", http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Server returns a server with limits on how long a client may take.
func Server(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}
}
