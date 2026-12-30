package web_test

import (
	"maps"
	"math/rand/v2"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gav4you/go-web/platform/web"
)

// An address gives what it gives in package net/url, as long as that can read it.
func TestAddresses(t *testing.T) {
	list := []string{
		"", "/", "/shop", "/shop/", "/shop?size=L#top", "?size=L", "#top", "#", "?", "/shop?#", "/shop?a?b#c#d?e",
		"/a%20b/c%C3%A9?q=a%20b+c%2Bd&q=e&q=#x%20y+z", "/größe?größe=ä#ü", "/a+b?a+b=c+d", "/%2F?%26=%3D&%23#%23",
		"/shop?a&b=&=c&&d=1=2", "/shop?a;b=1&c=2;d&e=3", "/shop?a=%zz&b=%4&c=%&d=1&%zz=3", "/shop?a=%FF%C3&b=%E2%82", "/shop#%FF",
		"https://example.org", "https://example.org/", "https://example.org/shop?size=L#top", "https://example.org?size=L",
		"http://example.org:8080/a//b", "//example.org/shop", "/a//b", "/http://example.org/x",
		"/?q=https://example.org/a?b=c", "/shop?__proto__=1&constructor=2&toString=3", "/shop?a=%00%7F",
		"/shop?a=%4G&b=%g4&c=%:0&d=%@0&e=%`0&f=%fF", "/%E0%9F%BF?a=%E0%9F%BF#%E0%A0%80", "/%F0%8F%BF%BF?a=%F0%8F%BF%BF#%F0%90%80%80",
	}
	parts := strings.Fields("/ ? # & = ; + % 0 aF 2C é :. ~x %c3 %A9 %E2%82%AC %E2%82 %F0%9F%98%80 %F0%9F %C0%AF %ED%A0%80 %E0%9F%BF %F0%8F%BF%BF %f4%90%80%80 %4G %FF %80 %41 %0a")
	for range 20000 {
		s := []byte("/")
		for range rand.IntN(12) {
			s = append(s, parts[rand.IntN(len(parts))]...)
		}
		if !strings.HasPrefix(string(s), "//") {
			list = append(list, string(s))
		}
	}
	// Several bytes that aren't UTF-8 count as one here.
	several := regexp.MustCompile("\uFFFD+")
	valid := func(s string) string { return several.ReplaceAllString(string([]rune(s)), "\uFFFD") }
	read := 0
	for _, address := range list {
		form := web.Query(address)
		got := map[string][]string(form)
		rest, _, _ := strings.Cut(address, "#")
		_, rest, _ = strings.Cut(rest, "?")
		want := map[string][]string{}
		values, _ := url.ParseQuery(rest)
		for name, list := range values {
			for _, value := range list {
				want[valid(name)] = append(want[valid(name)], valid(value))
			}
		}
		for name, list := range got {
			delete(got, name)
			for i := range list {
				list[i] = valid(list[i])
			}
			got[valid(name)] = list
		}
		if len(want) == len(values) && !maps.EqualFunc(got, want, slices.Equal) {
			t.Errorf("the fields of %q are %q, and not %q", address, want, got)
		}
		if len(want) == len(values) && form.Encode() != url.Values(want).Encode() {
			t.Errorf("%q becomes %q, and not %q", got, url.Values(want).Encode(), form.Encode())
		}
		u, err := url.Parse(address)
		if err != nil {
			continue
		}
		read++
		if got := valid(web.Path(address)); got != valid(u.Path) {
			t.Errorf("the path of %q is %q, and not %q", address, u.Path, got)
		}
		if got := valid(web.Fragment(address)); got != valid(u.Fragment) {
			t.Errorf("the fragment of %q is %q, and not %q", address, u.Fragment, got)
		}
	}
	if read < 5000 {
		t.Errorf("package net/url could only read %d addresses", read)
	}
}

// Whoever writes an address by hand can make mistakes. Nothing gets lost then.
func TestBrokenAddresses(t *testing.T) {
	for _, c := range [][3]string{
		{"/100%?a=1#50%", "/100%", "50%"},
		{"/a%2?b", "/a%2", ""},
		{"/a%é/%20#%é%20", "/a%é/%20", "%é%20"},
		{"/%4G/%20#%g4%20", "/%4G/%20", "%g4%20"},
	} {
		if path, fragment := web.Path(c[0]), web.Fragment(c[0]); path != c[1] || fragment != c[2] {
			t.Errorf("%q has the path %q and the fragment %q", c[0], path, fragment)
		}
	}
}

// A Form is changed and written like url.Values.
func TestForm(t *testing.T) {
	f, want := web.Query("/shop?size=L&color=red&color=blue&page=3"), url.Values{}
	want.Set("size", "XL")
	want.Add("color", "red")
	want.Add("color", "blue")
	want.Add("color", "größer & schöner")
	f.Set("size", "XL")
	f.Add("color", "größer & schöner")
	f.Del("page")
	f.Del("nothing")
	if got := f.Encode(); got != want.Encode() || !strings.HasPrefix(got, "color=red&color=blue&color=gr%C3%B6%C3%9Fer+%26+sch%C3%B6ner&size=XL") {
		t.Errorf("got %q", got)
	}
	var all []rune
	for c := range rune(0x110000) {
		if c < 3000 || c%97 == 0 || (c+1)&0xFFFF < 2 || utf8.ValidRune(c) != utf8.ValidRune(c+1) {
			all = append(all, c)
		}
	}
	list := string(all)
	if got := (web.Form{"all": {list}}).Encode(); got != (url.Values{"all": {list}}).Encode() || web.Query("?"+got).Get("all") != list {
		t.Errorf("got %q", got)
	}
}
