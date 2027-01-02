package pages_test

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"sync"

	"github.com/gav4you/go-web/platform/pages"
)

// A shop tells everybody who listens each new price.
type shop struct {
	mu    sync.Mutex
	price string
	all   map[chan string]bool
}

// Subscribe gives a channel with the price of now and all that come after it.
func (s *shop) Subscribe() chan string {
	s.mu.Lock()
	defer s.mu.Unlock()
	news := make(chan string, 16)
	news <- s.price
	s.all[news] = true
	return news
}

func (s *shop) Unsubscribe(news chan string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.all, news)
}

func (s *shop) Set(price string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.price = price
	for news := range s.all {
		select {
		case news <- price:
		default: // somebody has a slow connection. The page asks again, and gets the price of then
			close(news)
			delete(s.all, news)
		}
	}
}

func (s *shop) prices(w http.ResponseWriter, r *http.Request) {
	news := s.Subscribe()
	defer s.Unsubscribe(news)
	err := pages.Tell(w, r, news, func(price string) pages.Event {
		return pages.Event{Data: price}
	})
	if err != nil {
		log.Print(err)
	}
}

func ExampleTell() {
	s := &shop{price: "2.50", all: map[chan string]bool{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /prices", s.prices)

	// Page code would say b.Listen("price", "/prices").
	server := httptest.NewServer(mux)
	defer server.Close()
	answer, err := http.Get(server.URL + "/prices")
	if err != nil {
		log.Fatal(err)
	}
	defer answer.Body.Close()
	for lines := bufio.NewScanner(answer.Body); lines.Scan(); {
		switch lines.Text() {
		case "data: 2.50":
			fmt.Println(lines.Text())
			s.Set("2.80")
		case "data: 2.80":
			fmt.Println(lines.Text())
			return
		}
	}
	// Output:
	// data: 2.50
	// data: 2.80
}
