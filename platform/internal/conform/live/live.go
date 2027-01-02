// Package live is a wall on which several people pin notes. The server tells each of them what
// is on it, and the page changes as little as it can: whoever has the focus on a note keeps it.
package live

import (
	"encoding/json"
	"strconv"

	"github.com/gav4you/go-web/platform/web"
)

// Page is the wall.
var Page = web.Page[wall]{Open: watches, Actions: []web.Action[wall]{
	{Name: "wall", Do: changed},
	{Name: "pin", On: "click", ID: "area", Do: pin},
	{Name: "hold", On: "pointerdown", ID: "list", Do: hold},
	{Name: "pull", On: "pointermove", ID: "list", Do: pull},
	{Name: "drop", On: "pointerup", ID: "list", Do: let},
	{Name: "remove", On: "click", ID: "list", Do: remove},
	{Name: "leave", On: "click", ID: "button", Do: leaves},
	{Name: "sent", Do: sent},
}}

type wall struct {
	Notes []note
	Shown []string
	Held  string
	X, Y  int
	Moved bool
}

type note struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

func watches(s *wall, b *web.Browser, start web.Start) { b.Listen("wall", "/wall") }

func changed(s *wall, b *web.Browser, e web.Event) {
	b.Show("note", !e.OK) // whoever has no connection sees it
	var notes []note
	if !e.OK || json.Unmarshal([]byte(e.Body), &notes) != nil {
		return
	}
	// What somebody holds is where they have it, and the server hears of that later.
	for i := range notes {
		for _, n := range s.Notes {
			if n.ID == s.Held && n.ID == notes[i].ID {
				notes[i].X, notes[i].Y = n.X, n.Y
			}
		}
	}
	s.Notes = notes
	var ids []string
	for _, n := range notes {
		ids = append(ids, n.ID)
	}
	b.Arrange("list", s.Shown, ids, func(id string) {
		b.Add("list", "li", id)
		b.Add(id, "a", id+"-text")
		b.SetAttr(id+"-text", "href", "/notes/"+id)
		b.Add(id, "button", id+"-remove")
		b.SetAttr(id+"-remove", "value", id)
		b.SetText(id+"-remove", "Remove")
	})
	s.Shown = ids
	for _, n := range notes {
		b.SetText(n.ID+"-text", n.Text)
		if n.ID != s.Held {
			puts(b, n)
		}
	}
	b.SetText("out", strconv.Itoa(len(notes))+" notes")
}

func puts(b *web.Browser, n note) {
	b.SetAttr(n.ID, "style", "left: "+strconv.Itoa(n.X)+"px; top: "+strconv.Itoa(n.Y)+"px")
}

// pin puts a note where somebody has tapped.
func pin(s *wall, b *web.Browser, e web.Event) {
	b.PostForm("sent", "/pin", web.Form{"x": {strconv.Itoa(e.X)}, "y": {strconv.Itoa(e.Y)}}, 5000)
}

func hold(s *wall, b *web.Browser, e web.Event) {
	for _, n := range s.Notes {
		if n.ID == e.Target {
			s.Held, s.X, s.Y, s.Moved = n.ID, e.X-n.X, e.Y-n.Y, false
		}
	}
}

func pull(s *wall, b *web.Browser, e web.Event) {
	for i := range s.Notes {
		if n := &s.Notes[i]; n.ID == s.Held && s.Held != "" {
			n.X, n.Y, s.Moved = e.X-s.X, e.Y-s.Y, true
			puts(b, *n)
		}
	}
}

func let(s *wall, b *web.Browser, e web.Event) {
	for _, n := range s.Notes {
		if n.ID == s.Held && s.Moved {
			b.PostForm("sent", "/move", web.Form{"id": {n.ID}, "x": {strconv.Itoa(n.X)}, "y": {strconv.Itoa(n.Y)}}, 5000)
		}
	}
	s.Held = ""
}

// remove hears of the buttons of all notes, also of those that came later: Value is the value of
// the one that was pressed.
func remove(s *wall, b *web.Browser, e web.Event) {
	if e.Value != "" {
		b.PostForm("sent", "/remove", web.Form{"id": {e.Value}}, 5000)
	}
}

func leaves(s *wall, b *web.Browser, e web.Event) {
	b.Cancel("wall")
	b.SetText("out", "left")
}

func sent(s *wall, b *web.Browser, e web.Event) {
	if !e.OK {
		b.SetText("out", "not sent")
	}
}
