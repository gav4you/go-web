package pages

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
	"weak"
)

// events reads a reply as https://html.spec.whatwg.org/multipage/server-sent-events.html
// says. Of each event it gives the name, the last ID and the data, and of a line that
// only says that the server is there ":".
func events(r io.Reader) <-chan string {
	c := make(chan string)
	go func() {
		defer close(c)
		var name, id, data string
		filled := false
		for in := bufio.NewScanner(r); in.Scan(); {
			switch line := in.Text(); {
			case line == "":
				if filled {
					c <- name + "|" + id + "|" + strings.TrimSuffix(data, "\n")
				}
				name, data, filled = "", "", false
			case line[0] == ':':
				c <- ":"
			default:
				field, value, _ := strings.Cut(line, ":")
				value = strings.TrimPrefix(value, " ")
				switch field {
				case "event":
					name = value
				case "id":
					id = value
				case "data":
					data += value + "\n"
					filled = true
				default:
					c <- "strange line: " + line
				}
			}
		}
	}()
	return c
}

func want(t *testing.T, c <-chan string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		select {
		case got, ok := <-c:
			if !ok || got != text {
				t.Fatalf("got %q (%v), want %q", got, ok, text)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no %q in 5 seconds", text)
		}
	}
}

// tells starts a server whose handler tells what comes from news, and says how that ended.
func tells(t *testing.T, news <-chan Event, set func(*httptest.Server)) (*httptest.Server, <-chan error) {
	t.Helper()
	ended := make(chan error, 9)
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			time.Sleep(400 * time.Millisecond)
			io.WriteString(w, r.RemoteAddr)
			return
		}
		w.Header().Set("Address", r.RemoteAddr)
		ended <- Tell(w, r, news, func(e Event) Event { return e })
	}))
	set(s)
	t.Cleanup(s.Close)
	return s, ended
}

func plain(s *httptest.Server)  { s.Start() }
func secure(s *httptest.Server) { s.EnableHTTP2 = true; s.StartTLS() }

func ask(t *testing.T, s *httptest.Server) (*http.Response, context.CancelFunc) {
	t.Helper()
	ctx, leave := context.WithCancel(context.Background())
	t.Cleanup(leave)
	r, _ := http.NewRequestWithContext(ctx, "GET", s.URL, nil)
	answer, err := s.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { answer.Body.Close() })
	return answer, leave
}

func finishes(t *testing.T, ended <-chan error, text string) {
	t.Helper()
	select {
	case err := <-ended:
		if (err == nil) != (text == "") || err != nil && !strings.Contains(err.Error(), text) {
			t.Fatalf("Tell gave the error %v, want %q", err, text)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Tell didn't end")
	}
}

func TestTell(t *testing.T) {
	for name, set := range map[string]func(*httptest.Server){"HTTP/1.1": plain, "HTTP/2.0": secure} {
		t.Run(name, func(t *testing.T) {
			news := make(chan Event)
			s, ended := tells(t, news, set)
			answer, leave := ask(t, s)
			if answer.Proto != name || answer.Header.Get("Content-Type") != "text/event-stream" || answer.Header.Get("Cache-Control") != "no-store, no-transform" || answer.Header.Get("X-Accel-Buffering") != "no" {
				t.Fatal(answer.Proto, answer.Header)
			}
			c := events(answer.Body)
			want(t, c, ":")
			for _, x := range []struct {
				Event
				want string
			}{
				{Event{Data: "1"}, "||1"},
				{Event{Name: "price", Data: `{"a": 1}`}, `price||{"a": 1}`},
				{Event{Name: "row.html", ID: "7", Data: "<li>\n  a\r\n  b\r  c\n</li>\n"}, "row.html|7|<li>\n  a\n  b\n  c\n</li>\n"},
				{Event{Data: " data: x\n\n: y"}, "|7| data: x\n\n: y"},
				{Event{Name: "ping"}, "ping|7|"},
				{Event{Data: "שלום 🚣 \x00"}, "|7|שלום 🚣 \x00"},
			} {
				news <- Event{}
				news <- x.Event
				want(t, c, x.want)
			}
			leave()
			finishes(t, ended, "")
		})
	}
}

func TestTellRefuses(t *testing.T) {
	for _, x := range []struct {
		Event
		want string
	}{
		{Event{Name: "a\ndata: b"}, `"a\ndata: b" can't be the Name of an event`},
		{Event{ID: "a\rb"}, `"a\rb" can't be the ID of an event`},
		{Event{ID: "a\x00b"}, `can't be the ID`},
		{Event{ID: "7 ä"}, `"7 ä" can't be the ID`},
	} {
		news := make(chan Event, 1)
		s, ended := tells(t, news, plain)
		answer, _ := ask(t, s)
		news <- x.Event
		finishes(t, ended, x.want)
		if text, err := io.ReadAll(answer.Body); string(text) != ":\n\n" || err != nil {
			t.Fatalf("%q %v", text, err)
		}
	}
}

// The connection goes on for other requests when there is no more news, and an
// http.Server with a WriteTimeout doesn't end it before.
func TestTellForLong(t *testing.T) {
	defer func(a, b time.Duration) { pause, patience = a, b }(pause, patience)
	pause, patience = 100*time.Millisecond, 200*time.Millisecond
	for _, limit := range []time.Duration{0, 250 * time.Millisecond} {
		news := make(chan Event)
		s, ended := tells(t, news, func(s *httptest.Server) { s.Config.WriteTimeout = limit; s.Start() })
		answer, _ := ask(t, s)
		c := events(answer.Body)
		want(t, c, ":", ":", ":", ":", ":", ":")
		news <- Event{Data: "1"}
		for got := range c {
			if got == "||1" {
				break
			}
		}
		close(news)
		finishes(t, ended, "")
		for range c {
		}
		if limit != 0 {
			continue
		}
		slow, err := s.Client().Get(s.URL + "/slow")
		if err != nil {
			t.Fatal(err)
		}
		defer slow.Body.Close()
		if address, err := io.ReadAll(slow.Body); string(address) != answer.Header.Get("Address") || err != nil {
			t.Fatalf("the next request had another connection: %s and not %s, %v", address, answer.Header.Get("Address"), err)
		}
	}
}

// global is a server that no garbage collector looks at.
var global http.Server

func TestTellEndsWithTheServer(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	for name, start := range map[string]func(*httptest.Server){
		"HTTP/1.1": plain, "HTTP/2": secure,
		"global": func(s *httptest.Server) {
			global = http.Server{Handler: s.Config.Handler}
			ends.Delete(weak.Make(&global)) // with -count, it was another server before
			s.Config = &global
			s.Start()
		},
	} {
		t.Run(name, func(t *testing.T) {
			s, ended := tells(t, make(chan Event), start)
			for range 3 {
				answer, _ := ask(t, s)
				want(t, events(answer.Body), ":")
			}
			for range 2 {
				if err := s.Config.Shutdown(ctx); err != nil {
					t.Fatal(err)
				}
			}
			for range 3 {
				finishes(t, ended, "")
			}
			// One that was on its way ends as well.
			r := httptest.NewRequest("GET", "/", nil)
			r = r.WithContext(context.WithValue(r.Context(), http.ServerContextKey, s.Config))
			if err := Tell(httptest.NewRecorder(), r, make(chan Event), func(e Event) Event { return e }); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTellForgetsServers(t *testing.T) {
	left := func() (n int) {
		ends.Range(func(any, any) bool { n++; return true })
		return n
	}
	func() {
		for range 9 {
			r := httptest.NewRequest("GET", "/", nil)
			closing(r.WithContext(context.WithValue(r.Context(), http.ServerContextKey, new(http.Server))))
		}
		if left() < 9 {
			t.Fatal("it doesn't know the servers")
		}
	}()
	for end := time.Now().Add(5 * time.Second); left() > 1; time.Sleep(time.Millisecond) { // the global one stays
		if runtime.GC(); time.Now().After(end) {
			t.Fatal(left(), "servers are left")
		}
	}
}

type buffered struct{ http.ResponseWriter }

func (b buffered) Unwrap() {} // not the right one

func TestTellBehindMiddleware(t *testing.T) {
	w := httptest.NewRecorder()
	err := Tell(buffered{w}, httptest.NewRequest("GET", "/", nil), make(chan Event), func(e Event) Event { return e })
	const text = "pages.Tell: something around this handler, such as a middleware, keeps answers back"
	if err == nil || !strings.HasPrefix(err.Error(), text) {
		t.Fatal(err)
	}
	if w.Code != 500 || !strings.HasPrefix(w.Body.String(), text) || w.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Fatal(w.Code, w.Header(), w.Body)
	}
}

// deaf is a server that doesn't notice when somebody leaves, such as Fiber with the
// handlers of net/http. Only writing fails some time later, or sending does.
type deaf struct {
	http.ResponseWriter
	writes, flushes int
}

func (d *deaf) Write(p []byte) (int, error) {
	if d.writes--; d.writes < 0 {
		return 0, io.ErrClosedPipe
	}
	return len(p), nil
}

func (d *deaf) FlushError() error {
	if d.flushes--; d.flushes < 0 {
		return io.ErrClosedPipe
	}
	return nil
}

func TestTellNoticesWhoHasLeft(t *testing.T) {
	defer func(a time.Duration) { pause = a }(pause)
	pause = time.Hour // the first line shows it already
	for tries := range 4 {
		for _, w := range []*deaf{{httptest.NewRecorder(), tries, 1000}, {httptest.NewRecorder(), 1000, tries}} {
			if err := Tell(w, httptest.NewRequest("GET", "/", nil), make(chan Event), func(e Event) Event { return e }); err != nil {
				t.Fatal(err)
			}
			if w.writes > 900 && w.flushes > 900 {
				t.Fatal("it ended before")
			}
		}
		pause = 10 * time.Millisecond
	}
}
