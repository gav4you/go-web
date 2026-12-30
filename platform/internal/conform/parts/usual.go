package parts

import "github.com/gav4you/go-web/platform/web"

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
	soon := 5
	b.PostForm("reply", "reply.json", e.Form(), soon)
	b.Add("list", "li", "later")
	b.Save("tea")
	b.Empty("long")
}
