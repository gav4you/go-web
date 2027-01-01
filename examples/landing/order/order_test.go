package order

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/gav4you/go-web/platform/web"
)

func TestCheck(t *testing.T) {
	good := web.Form{"name": {"Ünal"}, "mail": {"a@b.example"}, "kind": {"story"}, "pages": {"16"}, "copies": {"1"}}
	for _, x := range []struct{ field, value, wrong string }{
		{"name", " ", "name"},
		{"name", strings.Repeat("é", 80), ""},
		{"name", strings.Repeat("é", 81), "name"},
		{"mail", "", "mail"},
		{"mail", "a.b.example", "mail"},
		{"mail", "@b.example", "mail"},
		{"mail", "a@b", "mail"},
		{"mail", "a@.example", "mail"},
		{"mail", "a@b.", "mail"},
		{"mail", "a@b@c.example", "mail"},
		{"mail", "a b@c.example", "mail"},
		{"mail", " a+b@mail.c.example ", ""},
		{"kind", "", "kind"},
		{"kind", "comic", "kind"},
		{"kind", "other", "wish"},
		{"pages", "200", ""},
		{"pages", "18", "pages"},
		{"pages", "12", "pages"},
		{"pages", "204", "pages"},
		{"pages", "many", "pages"},
		{"copies", "0", "copies"},
		{"copies", " 500 ", ""},
		{"copies", "501", "copies"},
		{"copies", "1.5", "copies"},
		{"extras", "gold", "extras"},
		{"wish", strings.Repeat("x", 1001), "wish"},
	} {
		f := maps.Clone(good)
		f[x.field] = []string{x.value}
		if got := strings.Join(slices.Sorted(maps.Keys(Check(f))), " "); got != x.wrong {
			t.Errorf("%s %q: %q is wrong, want %q", x.field, x.value, got, x.wrong)
		}
	}
}

func TestPrice(t *testing.T) {
	for _, x := range []struct {
		pages, copies string
		extras        []string
		want          string
	}{
		{"16", "1", nil, "€38.54"},
		{"16", "19", nil, "€102.26"},
		{"16", "20", nil, "€98.72"},
		{"16", "100", []string{"cover", "ribbon", "box"}, "€1163.00"},
		{"17", "1", nil, ""},
		{"16", "", nil, ""},
		{"16", "1", []string{"gold"}, ""},
	} {
		got := ""
		if cents, ok := Price(web.Form{"pages": {x.pages}, "copies": {x.copies}, "extras": x.extras}); ok {
			got = Euros(cents)
		}
		if got != x.want {
			t.Errorf("%s pages, %s copies, %v: %s, want %s", x.pages, x.copies, x.extras, got, x.want)
		}
	}
	if s := Euros(1205); s != "€12.05" {
		t.Error(s)
	}
}
