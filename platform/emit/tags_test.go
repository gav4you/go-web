package emit

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

func TestTags(t *testing.T) {
	o := &Output{Modules: []*Module{{Code: "first"}, {Name: "a", Code: "second"}, {Name: "b", Code: "third"}, {Name: "c", Code: "fourth"}}}
	address := func(m *Module) string {
		if m.Name == "c" {
			return ""
		}
		return "/x/" + m.Name + ".js"
	}
	tags := o.Tags(address)
	head := regexp.MustCompile(`^<script type="importmap">(.*)</script>\n<script type="module" src="(.*)" integrity="(.*)"></script>$`).FindStringSubmatch(tags.Head)
	if head == nil {
		t.Fatalf("head: %s", tags.Head)
	}
	var list struct{ Integrity map[string]string }
	if err := json.Unmarshal([]byte(head[1]), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Integrity) != 2 || list.Integrity["/x/a.js"] != Integrity([]byte("second")) || list.Integrity["/x/b.js"] != Integrity([]byte("third")) {
		t.Errorf("import map: %s", head[1])
	}
	if sum := sha256.Sum256([]byte(head[1])); tags.Policy != "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'" {
		t.Errorf("the policy %s is not about the import map", tags.Policy)
	}
	if head[2] != "/x/.js" || head[3] != Integrity([]byte("first")) {
		t.Errorf("opening module: %s", tags.Head)
	}

	body, err := tags.Body("k", map[string]string{"text": "</script><script>alert(1)</script>"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if want := `<script type="application/json" id="goweb">{"key":"k","modules":{"a":"/x/a.js","b":"/x/b.js"},"trace":true}</script>`; !strings.HasPrefix(body, want+"\n") {
		t.Errorf("body: %s", body)
	}
	if n := strings.Count(body, "</script>"); n != 2 {
		t.Errorf("the page's data ends its element: %s", body)
	}
	if _, err := tags.Body("k", func() {}, false); err == nil {
		t.Error("a function was written as JSON")
	}

	// One bundle needs no list.
	o.Modules = o.Modules[:1]
	if tags := o.Tags(address); tags.Policy != "" || strings.Contains(tags.Head, "importmap") {
		t.Errorf("one bundle: %+v", tags)
	}
}
