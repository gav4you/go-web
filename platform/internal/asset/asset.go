// Package asset holds the files that a site gives out.
package asset

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"path"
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
	data, tag := f.Data, f.Digest[:32]
	if f.Zipped != nil {
		h.Set("Vary", "Accept-Encoding")
		if acceptsGzip(r.Header.Get("Accept-Encoding")) {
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

// A List has the files with the page code of each page, by the page's name.
type List map[string]Code

// Code names the files with the code of a page.
type Code struct {
	Opening string            `json:"opening"`
	Later   map[string]string `json:"later,omitempty"` // by the name of the Go package
}
