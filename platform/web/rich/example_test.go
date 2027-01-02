package rich_test

import (
	"fmt"
	"html/template"
	"os"
	"strconv"

	"github.com/gav4you/go-web/platform/web"
	"github.com/gav4you/go-web/platform/web/rich"
	"github.com/gav4you/go-web/platform/web/webtest"
)

type State struct{ Note string }

// A button for bold words, and a page that keeps the text.
var Page = web.Page[State]{
	Open: func(s *State, b *web.Browser, start web.Start) {
		rich.Set(b, "note", s.Note)
		rich.Edit(b, "text", "note")
	},
	Actions: []web.Action[State]{
		{Name: "bold", On: "click", ID: "bold", Do: func(s *State, b *web.Browser, e web.Event) { rich.Format(b, "note", rich.Bold) }},
		{Name: "text", Do: func(s *State, b *web.Browser, e web.Event) {
			b.SetAttr("bold", "aria-pressed", strconv.FormatBool(rich.Has(e, rich.Bold)))
			if e.OK { // the text is new, and not only the place of the cursor
				s.Note = e.Value
			}
		}},
	},
}

func ExampleEdit() {
	s := webtest.Open(Page, web.Start{})
	s.Fire("text", web.Event{OK: true, Value: "<p>Bring <strong>two</strong> lamps</p>", Body: "strong"})
	s.Fire("text", web.Event{Value: "<p>Bring <strong>two</strong> lamps</p>"})
	fmt.Println(s.State.Note)
	// Output: <p>Bring <strong>two</strong> lamps</p>
}

// What a visitor sends can be anything.
func ExampleClean() {
	sent := `<p onclick="steal()">Hello</p><a href="javascript:steal()">you</a> <strong>there`
	note := template.Must(template.New("").Parse("<article>{{.}}</article>\n"))
	note.Execute(os.Stdout, template.HTML(rich.Clean(sent)))
	// Output: <article><p>&lt;p onclick=&#34;steal()&#34;&gt;Hello</p><p>you <strong>there</strong></p></article>
}

func ExamplePlain() {
	fmt.Println(rich.Plain("<h2>Lamps</h2><p>one <em>red</em> &amp; one blue</p>"))
	// Output:
	// Lamps
	// one red & one blue
}
