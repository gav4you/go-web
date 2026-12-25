package emit

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"html"
	"strings"
)

// Tags writes the elements that connect a page to its code.
type Tags struct {
	// Head goes into the head of the page, before any other script.
	Head string
	// Policy is what script-src of a Content-Security-Policy needs besides
	// 'self', or empty. It allows the import map in Head and nothing else.
	Policy string

	modules map[string]string
}

// Tags returns the elements for a page. address says where the page finds a
// module: a path that starts with /, ./ or ../, or an address with its scheme.
// It returns "" for a module that this page never needs.
//
// The browser gets the digests of all modules, so it doesn't run a file that
// was changed. Those of the modules that come later are in an import map.
func (o *Output) Tags(address func(*Module) string) *Tags {
	t := &Tags{modules: map[string]string{}}
	digests := map[string]string{}
	for _, m := range o.Modules[1:] {
		if a := address(m); a != "" {
			t.modules[m.Name] = a
			digests[a] = Integrity([]byte(m.Code))
		}
	}
	if len(digests) > 0 {
		data, _ := json.Marshal(map[string]any{"integrity": digests}) // strings can always be written
		sum := sha256.Sum256(data)
		t.Policy = "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
		t.Head = `<script type="importmap">` + string(data) + "</script>\n"
	}
	first := o.Modules[0]
	t.Head += `<script type="module" src="` + html.EscapeString(address(first)) + `" integrity="` + Integrity([]byte(first.Code)) + `"></script>`
	return t
}

// Body returns the elements for the end of the body. key is the name under
// which the browser stores what the page saves. data is written as JSON and
// reaches the page's Open function in Start.Data. With trace, the page reports
// each step, so that native Go can repeat it.
func (t *Tags) Body(key string, data any, trace bool) (string, error) {
	config := struct {
		Key     string            `json:"key"`
		Modules map[string]string `json:"modules"`
		Trace   bool              `json:"trace,omitempty"`
	}{key, t.modules, trace}
	var b strings.Builder
	for _, e := range []struct {
		id    string
		value any
	}{{"goweb", config}, {"goweb-data", data}} {
		// Marshal writes < as \u003c, so that no text can end the element.
		text, err := json.Marshal(e.value)
		if err != nil {
			return "", err
		}
		b.WriteString(`<script type="application/json" id="` + e.id + `">` + string(text) + "</script>\n")
	}
	return strings.TrimSuffix(b.String(), "\n"), nil
}

// Integrity returns the digest of a file for an integrity attribute.
func Integrity(data []byte) string {
	sum := sha512.Sum384(data)
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}
