package pages

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"time"
	"weak"
)

// An Event is something that a server tells a page by itself, see Tell.
type Event struct {
	// Name is Value in the web.Event of page code. When it ends with "html", such as
	// "comment.html", SetHTML and its relatives show Data as HTML.
	Name string
	// Data is Body in the web.Event. It can have several lines.
	Data string
	// ID comes back in r.Header.Get("Last-Event-ID") when the page asks again after its
	// connection broke, so that a server can go on behind this event. It has only the
	// letters, digits and signs of ASCII, because Safari writes others in its own way.
	ID string
}

// Tell answers what Listen in page code asks for. It sends an event for each value from
// news as soon as it comes, until news is closed or nobody listens any more:
//
//	func prices(w http.ResponseWriter, r *http.Request) {
//		news := shop.Subscribe() // a channel, first with the price of now
//		defer shop.Unsubscribe(news)
//		err := pages.Tell(w, r, news, func(price string) pages.Event {
//			return pages.Event{Data: price}
//		})
//		if err != nil {
//			log.Print(err)
//		}
//	}
//
// Connections break, and then the page asks again. It doesn't hear what happens in
// between, so let news begin with what the page should show now. An Event without
// anything in it isn't sent. If there is nothing more to come, answer the next
// request with http.StatusNoContent, and the page asks no more.
//
// While nothing happens, Tell sends a line now and then, so that both sides notice when
// the other one is gone. The WriteTimeout of an http.Server doesn't end it, but Shutdown
// does. Tell returns an error if an event can't be sent, or if something around the
// handler, such as a middleware, keeps answers back until they are complete.
func Tell[T any](w http.ResponseWriter, r *http.Request, news <-chan T, event func(T) Event) error {
	end := closing(r)
	c := http.NewResponseController(w)
	send := func(text string) error {
		c.SetWriteDeadline(time.Now().Add(patience)) // in place of the one for the whole answer
		if _, err := io.WriteString(w, text); err != nil {
			return err
		}
		return c.Flush()
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store, no-transform")
	h.Set("X-Accel-Buffering", "no") // otherwise nginx waits for more
	if err := c.Flush(); errors.Is(err, http.ErrNotSupported) {
		err = errors.New("pages.Tell: something around this handler, such as a middleware, keeps answers back until they are complete. Its http.ResponseWriter has neither Flush nor Unwrap")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return err
	}
	// Firefox takes a connection for open when its first letter has come.
	if send(":\n\n") != nil {
		return nil
	}
	still := time.NewTicker(pause)
	defer still.Stop()
	for {
		text := ":\n\n"
		select {
		case <-r.Context().Done():
			return nil
		case <-end:
			return nil
		case <-still.C:
		case x, ok := <-news:
			if !ok {
				return nil
			}
			var err error
			if text, err = event(x).text(); err != nil {
				return err
			}
		}
		// Some servers only tell this way that nobody is there any more.
		if text != "" && send(text) != nil {
			return nil
		}
	}
}

// pause is the time between two lines that only say that the server is there. Many
// services in front of a server end a connection on which nothing happens for a minute.
// patience is how long somebody can take to receive an event.
var pause, patience = 15 * time.Second, 30 * time.Second

// text is what a browser gets, see
// https://html.spec.whatwg.org/multipage/server-sent-events.html.
func (e Event) text() (string, error) {
	if e == (Event{}) {
		return "", nil
	}
	var b strings.Builder
	if strings.ContainsAny(e.Name, "\r\n\x00") {
		return "", fmt.Errorf("pages.Tell: %q can't be the Name of an event, because it isn't one line", e.Name)
	}
	if strings.ContainsFunc(e.ID, func(r rune) bool { return r < ' ' || r > '~' }) {
		return "", fmt.Errorf("pages.Tell: %q can't be the ID of an event, because not every browser sends it back as it is", e.ID)
	}
	if e.Name != "" {
		b.WriteString("event: " + e.Name + "\n")
	}
	if e.ID != "" {
		b.WriteString("id: " + e.ID + "\n")
	}
	for line := range strings.SplitSeq(breaks.Replace(e.Data), "\n") {
		b.WriteString("data: " + line + "\n")
	}
	b.WriteString("\n")
	return b.String(), nil
}

// Each of these ends a line of an event.
var breaks = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// ends has a channel for each server, which closes when the server shuts down.
var ends sync.Map

// closing tells when the server of a request shuts down. It would wait for all handlers
// then, and somebody may listen for days.
func closing(r *http.Request) <-chan struct{} {
	s, ok := r.Context().Value(http.ServerContextKey).(*http.Server)
	if !ok {
		return nil
	}
	key := weak.Make(s) // a server that is gone doesn't stay in memory
	x, old := ends.LoadOrStore(key, make(chan struct{}))
	c := x.(chan struct{})
	if !old {
		s.RegisterOnShutdown(sync.OnceFunc(func() { close(c) }))
		runtime.AddCleanup(s, func(key weak.Pointer[http.Server]) { ends.Delete(key) }, key)
	}
	return c
}
