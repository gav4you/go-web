// Package asset holds the files that a site gives out.
package asset

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"path"
	"regexp"
	"runtime/debug"
	"strings"
	"time"
)

// File is one file, ready to be sent.
type File struct {
	Path    string // relative to the site, such as assets/style-0123456789abcdef.css
	Type    string // its media type
	Data    []byte
	Zipped  []byte // the same after gzip, or nil if that doesn't help
	Digest  string // SHA-256 in hexadecimal
	Trigger string // what makes a browser fetch it
	Fixed   bool   // the name holds the digest, so the file never changes
}

// New describes a file.
func New(name, kind string, data []byte, trigger string) *File {
	sum := sha256.Sum256(data)
	f := &File{Path: name, Type: kind, Data: data, Digest: hex.EncodeToString(sum[:]), Trigger: trigger}
	switch {
	case strings.HasPrefix(kind, "text/"), strings.HasPrefix(kind, "application/json"), kind == "image/svg+xml":
		var b bytes.Buffer
		w, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
		w.Write(data)
		w.Close()
		if b.Len() < len(data) {
			f.Zipped = b.Bytes()
		}
	}
	return f
}

// Fix puts the start of the digest into the name.
func (f *File) Fix() *File {
	ext := path.Ext(f.Path)
	f.Path = strings.TrimSuffix(f.Path, ext) + "-" + f.Digest[:16] + ext
	f.Fixed = true
	return f
}

// mapped begins the last line of a file with code. It names the source map.
const mapped = "//# sourceMappingURL="

// Code describes a file with code and its source map, which leads from there to
// the lines of its source. The digest in their names is that of the code alone.
// So a page asks for the same file as before when only the lines have moved.
func Code(name, code string, lines []byte, trigger string) (file, source *File) {
	f := New(name, "text/javascript; charset=utf-8", []byte(code), "").Fix()
	source = New(f.Path+".map", "application/json", lines, "someone opens the browser's tools for developers")
	file = New(f.Path, f.Type, []byte(code+mapped+path.Base(source.Path)+"\n"), trigger)
	file.Fixed = true
	return file, source
}

// Compressed returns how many bytes a browser downloads for the file.
func (f *File) Compressed() int {
	if f.Zipped != nil {
		return len(f.Zipped)
	}
	return len(f.Data)
}

// ServeHTTP sends the file. Browsers keep a fixed one for a year, and ask each
// time whether another one has changed.
func (f *File) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", f.Type)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-cache")
	if f.Fixed {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	// The file is the same for everybody. Middleware for sessions has often named the
	// header Cookie here by now, and browsers would load the file again whenever a cookie
	// has changed. Only what lets other websites ask for it has to stay.
	before := strings.ToLower(strings.Join(h.Values("Vary"), ","))
	varies := strings.Contains(before, "accept-encoding")
	var vary []string
	if strings.Contains(before, "origin") {
		vary = append(vary, "Origin")
	}
	if varies || f.Zipped != nil {
		vary = append(vary, "Accept-Encoding")
	}
	h.Del("Vary")
	if vary != nil {
		h.Set("Vary", strings.Join(vary, ", "))
	}
	data, tag := f.Data, f.Digest[:32]
	if f.Zipped != nil {
		// Middleware that compresses every answer has said so by now, in one of these two
		// lines. It gets the file as it is. That of Echo would compress it a second time, and
		// that of Gin wouldn't tell the browser that it is compressed already.
		if !varies && h.Get("Content-Encoding") == "" && acceptsGzip(r.Header.Get("Accept-Encoding")) {
			h.Set("Content-Encoding", "gzip")
			data, tag = f.Zipped, tag+"-gzip"
		}
	}
	h.Set("ETag", `"`+tag+`"`)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
}

func acceptsGzip(header string) bool {
	for part := range strings.SplitSeq(header, ",") {
		name, q, _ := strings.Cut(part, ";")
		if strings.TrimSpace(name) == "gzip" {
			return strings.ReplaceAll(q, " ", "") != "q=0"
		}
	}
	return false
}

// Integrity returns the digest of a file for an integrity attribute.
func Integrity(data []byte) string {
	sum := sha512.Sum384(data)
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}

// ListName is the file in which goweb build writes a List of what it made.
const ListName = "goweb.json"

// Version changes with what page code expects of the elements that package pages
// writes. Code from another version doesn't work with them.
const Version = 1

// A List names the files that goweb build put into a directory.
type List struct {
	Version int              `json:"version"`
	Pages   map[string]Names `json:"pages"` // the code of each page, by the page's name
	Hints   string           `json:"hints"` // names usual mistakes on the maker's computer
	// Go is the version of Go that made goweb, such as go1.27. Page code gives the
	// same answers as this one, for example about new letters.
	Go string `json:"go,omitempty"`
	// Module is the module that the pages are in, and Sources has the digests of the
	// files there that they were made from. See Source.
	Module  string            `json:"module"`
	Sources map[string]string `json:"sources"`
	// Others has the other modules that the pages were made from, Go Web's own too.
	Others map[string]Module `json:"others,omitempty"`
	// Earlier has files that newer ones replaced, and since which day. A page that
	// has been open since then may still ask for them.
	Earlier map[string]string `json:"earlier,omitempty"`
}

// Names has the files with the code of a page.
type Names struct {
	Opening string            `json:"opening"`
	Later   map[string]string `json:"later,omitempty"` // by the names in web.Load.Feature
	Forms   []string          `json:"forms,omitempty"` // the ids of the forms that only page code can send
}

// Module is another module that the pages were made from.
type Module struct {
	Version string            `json:"version,omitempty"` // what go.mod says, or nothing if that is a directory
	Sources map[string]string `json:"sources,omitempty"` // as in List, but without those of Go Web
}

// Equal says whether both are the same.
func (m Module) Equal(other Module) bool {
	return m.Version == other.Version && maps.Equal(m.Sources, other.Sources)
}

// VersionOf returns the version of a module, and nothing if go takes it from a
// directory.
func VersionOf(m debug.Module) string {
	from, version := "", m.Version
	if m.Replace != nil {
		from, version = m.Replace.Path+"@", m.Replace.Version
	}
	if version == "" || version == "(devel)" {
		return ""
	}
	return from + version
}

// Source returns the digest of a source file. Git can change the ends of its lines.
func Source(data []byte) string {
	sum := sha256.Sum256(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	return hex.EncodeToString(sum[:8])
}

// Files returns the names of all files of the page.
func (c Names) Files() []string {
	list := []string{c.Opening}
	for _, name := range c.Later {
		list = append(list, name)
	}
	return list
}

var fixed = regexp.MustCompile(`^[^/\\]+-([0-9a-f]{16})\.js$`)

// IsCode reports whether a file can be from goweb build, going by its name.
func IsCode(name string) bool { return fixed.MatchString(name) }

// Read reads a file with page code. The digest in its name has to fit. Git can
// change the ends of the lines when it writes a file, and does so on Windows. Read
// changes them back.
func Read(files fs.FS, name string) ([]byte, error) {
	data, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, err
	}
	for _, data := range [][]byte{data, bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))} {
		if Fits(name, data) {
			return data, nil
		}
	}
	return nil, fmt.Errorf("%s was changed since goweb build wrote it", name)
}

// Fits reports whether the digest in the name of a file with page code is right.
func Fits(name string, data []byte) bool {
	m := fixed.FindStringSubmatch(name)
	code, _ := bytes.CutSuffix(data, []byte(mapped+name+".map\n"))
	sum := sha256.Sum256(code)
	return m != nil && m[1] == hex.EncodeToString(sum[:8])
}
