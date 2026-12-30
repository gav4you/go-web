package parts

import (
	"strings"

	"github.com/gav4you/go-web/platform/web"
)

// Usual makes mistakes that no browser speaks of. On the computer of whoever
// makes a page, the console names them. Its values stand in variables, because
// goweb build refuses such constants.
var Usual = page{Open: usual, Actions: []action{
	{Name: "double", On: "click", ID: "double", Do: quietly},
	{Name: "add", On: "click", ID: "add", Do: quietly},
	{Name: "help", On: "click", ID: "help", Do: help},
	{Name: "send", On: "submit", Form: "other", Do: quietly},
	{Name: "typed", On: "input", ID: "heard", Do: quietly},
	{Name: "reply", Do: quietly},
	{Name: "write", On: "input", Form: "later", Do: quietly, Optional: true},
	{Name: "photos", On: "submit", Form: "photos", Do: photos},
	{Name: "picture", On: "change", ID: "picture", Do: quietly},
}}

func usual(s *State, b *web.Browser, start web.Start) {
	off, seconds, form := "false", 5, "kind=milk"
	b.SetText("thing", "tea")
	b.SetText("bar", "half")
	b.Empty("thing")
	b.SetValue("tick", "true")
	b.SetValue("choice", "three")
	b.SetValue("many", "a lot")
	b.SetAttr("tick", "checked", off)
	b.SetAttr("long", "value", "text")
	b.Show("styled", true)
	b.Show("flexible", false)
	b.Show("dialog", true)
	b.Focus("styled")
	b.Fetch("reply", "reply.json", seconds)
	b.Post("reply", "reply.json", form, 5000)
	b.Send(web.Request{Action: "reply", Address: "reply.json", Timeout: seconds})
	b.Send(web.Request{Action: "reply", Address: "reply.json", Body: form})
	header := "cookie"
	b.Send(web.Request{Action: "reply", Address: "reply.json", Header: web.Header{header: "a=b"}})
	b.OpenPage("https://shop.example/")
	b.OpenWebsite("mailto:shop.example")
	b.OpenWebsite("https://[")
	b.SetCookie("large", strings.Repeat("a", 5000), 1)
	b.SetText("double", "A")
}

func quietly(s *State, b *web.Browser, e web.Event) {}

// help does what is right, although it looks a little like the mistakes, and then
// three more of them.
func help(s *State, b *web.Browser, e web.Event) {
	b.SetValue("choice", "three")
	b.SetValue("choice", "two")
	b.SetValue("tick", "milk")
	b.SetAttr("many", "value", "7")
	b.SetAttr("many", "title", "no")
	b.Show("flexible", false)
	b.Show("flexible", true)
	b.Add("list", "li", "more")
	b.SetText("more", "more")
	b.Focus("styled")
	b.Focus("help")
	b.Post("reply", "reply.json", "{}", 5000)
	b.Send(web.Request{Action: "reply", Address: "reply.json", Body: "{}", Header: web.Header{"X-Kind": "milk"}})
	b.Send(web.Request{Action: "reply", Address: "reply.json", Body: "kind=milk", Header: web.Header{"content-type": "text/plain"}})
	b.SetCookie("small", "", 1)
	b.SetCookie("small", "", -1)
	soon := 5
	b.PostForm("reply", "reply.json", e.Form(), soon)
	b.Add("list", "li", "later")
	b.Save("tea")
	b.Empty("long")
}

// photos sends a form, but not the files in it.
func photos(s *State, b *web.Browser, e web.Event) {
	b.PostForm("reply", "reply.json", e.Form(), 5000)
}
