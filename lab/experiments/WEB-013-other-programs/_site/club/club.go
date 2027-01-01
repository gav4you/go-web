// Package club is a page with what extensions of a browser look for: fields for a name, an address and a password, a
// long text, a question about cookies, an advertisement, buttons to share something, a search, and a key.
package club

import (
	"encoding/json"
	"strconv"
	"strings"

	"PLATFORM/web"
)

type State struct {
	data
	Ticks, Tip int
	Shared     int
}

type data struct{ Members, Offers, Tips []string }

type member struct{ Name, Email, About string }

func open(s *State, b *web.Browser, start web.Start) {
	if json.Unmarshal([]byte(start.Data), &s.data) != nil {
		b.SetText("tip", "This isn't JSON.")
		return
	}
	b.Show("cookies", start.Saved == "")
	b.SetText("offer", s.Offers[0])
	b.SetText("tip", s.Tips[0])
	b.SetText("price", "One moment")
	b.Fetch("price", "price", 5000)
	b.After("tick", 300)
	list(s, b, "")
}

func accept(s *State, b *web.Browser, e web.Event) {
	b.Show("cookies", false)
	b.Save("accepted")
}

func price(s *State, b *web.Browser, e web.Event) { b.SetText("price", e.Body) }

// tick shows the next advertisement, until everybody has seen all of them.
func tick(s *State, b *web.Browser, e web.Event) {
	s.Ticks++
	b.SetText("offer", s.Offers[s.Ticks])
	if s.Ticks < len(s.Offers)-1 {
		b.After("tick", 300)
	}
}

func about(s *State, b *web.Browser, e web.Event) {
	b.SetText("letters", strconv.Itoa(len(e.Value))+" letters")
}

func join(s *State, b *web.Browser, e web.Event) {
	form := e.Form()
	text, err := json.Marshal(member{form.Get("name"), form.Get("email"), form.Get("about")})
	if err != nil || form.Get("password") == "" {
		b.SetText("joined", "Something is missing")
		return
	}
	b.Enable("send", false)
	b.Post("joined", "join", string(text), 5000)
}

func joined(s *State, b *web.Browser, e web.Event) {
	b.SetText("joined", e.Body)
	b.Enable("send", true)
}

func find(s *State, b *web.Browser, e web.Event) { list(s, b, e.Value) }

func list(s *State, b *web.Browser, text string) {
	b.Empty("members")
	for _, name := range s.Members {
		if strings.Contains(name, text) {
			b.Add("members", "li", "row-"+name)
			b.SetText("row-"+name, name+" ")
			b.Add("row-"+name, "button", name)
			b.SetText(name, "Say hello")
			b.SetAttr(name, "value", name)
		}
	}
}

func hello(s *State, b *web.Browser, e web.Event) { b.SetText("said", "Hello "+e.Value) }

func share(s *State, b *web.Browser, e web.Event) {
	s.Shared++
	b.SetText("shares", "Shared "+strconv.Itoa(s.Shared)+" times")
}

func tip(s *State, b *web.Browser, e web.Event) {
	s.Tip = (s.Tip + 1) % len(s.Tips)
	b.SetText("tip", s.Tips[s.Tip])
}

var Page = web.Page[State]{Open: open, Actions: []web.Action[State]{
	{Name: "accept", On: "click", ID: "accept", Do: accept},
	{Name: "price", Do: price},
	{Name: "tick", Do: tick},
	{Name: "about", On: "input", ID: "about", Do: about},
	{Name: "join", On: "submit", Form: "join", Do: join},
	{Name: "joined", Do: joined},
	{Name: "find", On: "input", ID: "find", Do: find},
	{Name: "hello", On: "click", ID: "members", Do: hello},
	{Name: "share", On: "click", ID: "share", Do: share},
	{Name: "tip", On: "keydown", Keys: "n", Do: tip},
}}
