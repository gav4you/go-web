package rich

import (
	"testing"

	"github.com/gav4you/go-web/platform/web"
)

func TestLink(t *testing.T) {
	for address, want := range map[string]string{
		"https://example.org/a b":  "no",
		" example.org ":            "https://example.org",
		"example.org/a?b=1#c":      "https://example.org/a?b=1#c",
		"ann@example.org":          "mailto:ann@example.org",
		"ann@example.org/x":        "no",
		"mailto:ann@example.org":   "mailto:ann@example.org",
		"tel:+15550100":            "tel:+15550100",
		"/notes/7":                 "/notes/7",
		"#end":                     "#end",
		"HTTP://EXAMPLE.ORG":       "HTTP://EXAMPLE.ORG",
		"":                         "",
		"javascript:alert(1)":      "no",
		"javascript:alert(1)//a.b": "no",
		"localhost:8080":           "no",
		"word":                     "no",
		"data:text/html,x.y":       "no",
		`example.org/"onclick=`:    "no",
	} {
		b := &web.Browser{}
		ok := Link(b, "x", address)
		got := "no"
		if list := b.Take(); ok && len(list) == 1 {
			got = list[0].Text
		} else if ok || len(list) > 0 {
			t.Errorf("Link(%q) returns %t and asks for %v", address, ok, list)
		}
		if got != want {
			t.Errorf("Link(%q): got %q, want %q", address, got, want)
		}
		if ok && got != "" && !leads(got) {
			t.Errorf("Link(%q) gives %q, which Clean takes away", address, got)
		}
	}
}

func TestHas(t *testing.T) {
	e := web.Event{Body: "strong u h2"}
	if !Has(e, Bold) || !Has(e, Underline) || !Has(e, Heading) || Has(e, Strike) || Has(e, Italic) || Has(web.Event{}, Bold) {
		t.Error("wrong looks")
	}
}
