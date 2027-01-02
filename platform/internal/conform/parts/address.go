package parts

import (
	"strconv"
	"strings"

	"github.com/gav4you/go-web/platform/web"
)

// The pages in this file look at the address and change it, answer links, and
// scroll.

// Address looks at the address with which it opens, and at nothing else.
var Address = page{Open: address}

func address(s *State, b *web.Browser, start web.Start) {
	b.SetAttr("out", "title", start.Site)
	places(s, b, "open", start.Address)
}

// places says what stands in an address.
func places(s *State, b *web.Browser, name, address string) {
	say(s, b, name, address, web.Path(address), web.Query(address).Encode(), web.Fragment(address))
}

// Moves does what stands in a field: it changes the address, goes back, asks for a
// file, or scrolls.
var Moves = page{Open: quiet, Actions: []action{
	{Name: "do", On: "change", ID: "field", Do: moves},
	{Name: "now", On: "popstate", Do: moved},
	{Name: "place", On: "hashchange", Do: moved},
	{Name: "reply", Do: event},
}}

func moves(s *State, b *web.Browser, e web.Event) {
	if e.Restored { // Firefox fills in the field again when it loads the page again
		return
	}
	for one := range strings.SplitSeq(e.Value, " ") {
		what, address, _ := strings.Cut(one, "=")
		switch what {
		case "push":
			b.PushAddress(address)
		case "replace":
			b.ReplaceAddress(address)
		case "back":
			b.GoBack()
		case "fetch":
			b.Fetch("reply", address, 5000)
		case "to":
			b.ScrollTo(address)
		case "reveal":
			b.Reveal(address)
		case "focus":
			b.Focus(address)
		}
	}
}

func moved(s *State, b *web.Browser, e web.Event) { places(s, b, e.Name, e.Address) }

// Search keeps the words of a search in the address.
var Search = page{Open: address, Actions: []action{{Name: "typed", On: "input", ID: "field", Do: searched}}}

func searched(s *State, b *web.Browser, e web.Event) {
	words := web.Form{}
	if e.Value != "" {
		words.Set("q", e.Value)
	}
	b.ReplaceAddress("?" + words.Encode())
}

// Anchors only hears when the part behind # changes.
var Anchors = page{Open: quiet, Actions: []action{{Name: "place", On: "hashchange", Do: anchored}}}

func anchored(s *State, b *web.Browser, e web.Event) { say(s, b, e.Name, web.Fragment(e.Address)) }

// Closes hears of Back, and doesn't look at the address.
var Closes = page{Open: quiet, Actions: []action{
	{Name: "closed", On: "popstate", Do: closes},
	{Name: "back", On: "click", ID: "button", Do: closes},
}}

func closes(s *State, b *web.Browser, e web.Event) {
	say(s, b, e.Name)
	if e.Name == "back" {
		b.GoBack()
	}
}

// Menu answers the links in one element.
var Menu = page{Open: quiet, Actions: []action{{Name: "go", On: "click", ID: "links", Links: true, Do: followed}}}

func followed(s *State, b *web.Browser, e web.Event) { say(s, b, e.Name, e.Target, e.Address) }

// Visits answers all links of the page, and shows another part of it for each.
var Visits = page{Open: quiet, Actions: []action{
	{Name: "go", On: "click", Links: true, Do: visits},
	{Name: "now", On: "popstate", Do: visits},
}}

func visits(s *State, b *web.Browser, e web.Event) {
	if e.Name == "go" {
		b.PushAddress(e.Address)
		b.Focus("title")
	}
	say(s, b, e.Name, e.Address)
}

// Shelf has a long list, which it draws with the answer to a request, also after
// Back.
var Shelf = page{Open: shelf, Actions: []action{
	{Name: "book", On: "click", ID: "list", Links: true, Do: book},
	{Name: "now", On: "popstate", Do: book},
	{Name: "books", Do: books},
}}

func shelf(s *State, b *web.Browser, start web.Start) { b.Fetch("books", "reply.json", 5000) }

func book(s *State, b *web.Browser, e web.Event) {
	b.Empty("list")
	if e.Name == "book" {
		b.PushAddress(e.Address)
	} else if web.Query(e.Address).Get("book") == "" {
		b.Fetch("books", "reply.json", 5000)
	}
	say(s, b, e.Name, e.Address)
}

func books(s *State, b *web.Browser, e web.Event) {
	for i := range 100 {
		name := strconv.Itoa(i)
		b.Add("list", "li", "row"+name)
		b.Add("row"+name, "a", "book"+name)
		b.SetAttr("book"+name, "href", "?book="+name)
		b.SetText("book"+name, "Book "+name)
	}
	say(s, b, e.Name)
}

// Chat scrolls to its newest line, or to its title.
var Chat = page{Open: quiet, Actions: []action{
	{Name: "write", On: "keydown", ID: "field", Keys: "Enter", Do: chat},
	{Name: "top", On: "click", ID: "button", Do: chat},
}}

func chat(s *State, b *web.Browser, e web.Event) {
	if e.Name == "top" {
		b.ScrollTo("title")
		return
	}
	s.Count++
	id := "line" + strconv.Itoa(s.Count)
	b.Add("list", "li", id)
	b.SetText(id, "new")
	b.Reveal(id)
}
