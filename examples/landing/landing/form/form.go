// Package form checks and sends the order form. Its rules are in package order,
// which the server uses as well.
package form

import (
	"encoding/json"
	"strconv"

	"example.org/landing/order"
	"github.com/gav4you/go-web/platform/web"
)

// State is what the page remembers while it is open.
type State struct {
	Tried   bool // someone pressed Send, so mistakes are shown from now on
	Sending bool
	Wrong   map[string]string // the mistakes that are shown
}

const (
	patience = 10000 // milliseconds to wait for an answer
	slow     = 4000  // milliseconds after which people hear that it takes longer
)

// Typed runs for every change of the form.
func Typed(s *State, b *web.Browser, e web.Event) {
	f := e.Form()
	price(b, f)
	if s.Tried {
		show(s, b, order.Check(f))
	} else {
		b.SetText("status", "") // it may say that this code was slow
	}
}

// Send checks the form and sends it.
func Send(s *State, b *web.Browser, e web.Event) {
	if s.Sending {
		return
	}
	f := e.Form()
	price(b, f)
	s.Tried = true
	if wrong := order.Check(f); len(wrong) > 0 {
		refuse(s, b, wrong)
		return
	}
	show(s, b, nil)
	s.Sending = true
	b.Enable("send", false)
	b.SetText("status", "Sending")
	// The form has a hidden key. If the answer gets lost and someone presses Send
	// again, the server knows the order by its key.
	b.PostForm("answer", "/orders", f, patience)
	b.After("slow", slow)
}

// Slow runs when an answer takes some seconds.
func Slow(s *State, b *web.Browser, e web.Event) {
	b.SetText("status", "Sending takes longer than usual. Please wait.")
}

// Reply is what the server answers.
type Reply struct {
	Number string            `json:"number"` // of the order, or empty if something is wrong
	Wrong  map[string]string `json:"wrong"`
}

// Answer gets the reply of the server.
func Answer(s *State, b *web.Browser, e web.Event) {
	b.Cancel("slow")
	s.Sending = false
	b.Enable("send", true)
	var r Reply
	err := json.Unmarshal([]byte(e.Body), &r)
	switch {
	case e.OK && err == nil && r.Number != "":
		b.SetText("number", r.Number)
		b.Show("order", false)
		b.Show("thanks", true)
		b.Focus("thanks")
	case e.Status == 422 && err == nil && len(r.Wrong) > 0:
		refuse(s, b, r.Wrong)
	default:
		reason := e.Body
		if e.Status != 0 {
			reason = "the server had a problem (" + strconv.Itoa(e.Status) + ")"
		}
		b.SetText("status", "Your order did not arrive: "+reason+". Your answers are still here. Please press Send again.")
	}
}

// refuse shows what is wrong and goes to the first mistake.
func refuse(s *State, b *web.Browser, wrong map[string]string) {
	show(s, b, wrong)
	b.SetText("status", "Please look at the marked answers.")
	for _, name := range order.Fields {
		if wrong[name] != "" {
			b.Focus(name)
			return
		}
	}
}

// show writes each mistake below its question.
func show(s *State, b *web.Browser, wrong map[string]string) {
	for _, name := range order.Fields {
		if wrong[name] == s.Wrong[name] {
			continue
		}
		b.SetText(name+"-wrong", wrong[name])
		if wrong[name] != "" {
			b.SetAttr(name, "aria-invalid", "true")
		} else {
			b.RemoveAttr(name, "aria-invalid")
		}
	}
	s.Wrong = wrong
	if len(wrong) == 0 {
		b.SetText("status", "")
	}
}

func price(b *web.Browser, f web.Form) {
	text := "Pages and copies make the price."
	if cents, ok := order.Price(f); ok {
		text = "About " + order.Euros(cents)
	}
	b.SetText("price", text)
}
