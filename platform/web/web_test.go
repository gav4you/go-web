package web_test

import (
	"testing"

	"github.com/gav4you/go-web/platform/web"
)

func TestHeader(t *testing.T) {
	h := web.Header{"content-type": "text/plain", "X-Ä": "x"}
	for name, want := range map[string]string{"Content-Type": "text/plain", "content-type": "text/plain", "CONTENT-TYPE": "text/plain", "Content": "", "x-Ä": "x", "": ""} {
		if got := h.Get(name); got != want {
			t.Errorf("Get(%q) = %q, want %q", name, got, want)
		}
	}
	if got := web.Header(nil).Get("Content-Type"); got != "" {
		t.Errorf("no headers have a Content-Type of %q", got)
	}
}
