package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const cdn = "https://cdn.jsdelivr.net/npm/"

// scripts are the files that put pages into the document: Turbo 8.0.23, HTMX 2.0.11 and its extension for what
// stands in the head of a page. sum is the SHA-256 digest of the file.
var scripts = []struct{ file, address, sum string }{
	{"turbo.js", cdn + "@hotwired/turbo@8.0.23/dist/turbo.es2017-umd.js", "f9e09e3a3093874fe56d5341ca3594ac959f8b097c9b6171a5b37838da3aec81"},
	{"htmx.js", cdn + "htmx.org@2.0.11/dist/htmx.min.js", "d6fdc75f204e6bdefa99b69bf1e6d4ac69b8a364f77929f45c13476b4000f717"},
	{"head-support.js", cdn + "htmx-ext-head-support@2.0.5/head-support.js", "207f449ba70ad0d384b1734288ddae8493d26737bd74d8510829c0be5b737568"},
}

// get writes the scripts into dir.
func get(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, s := range scripts {
		code, err := download(s.address)
		if err != nil { // once more, because networks have bad moments
			time.Sleep(3 * time.Second)
			code, err = download(s.address)
		}
		if err != nil {
			return err
		}
		if sum := sha256.Sum256(code); hex.EncodeToString(sum[:]) != s.sum {
			return fmt.Errorf("%s isn't the file that this test knows", s.address)
		}
		if err := os.WriteFile(filepath.Join(dir, s.file), code, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func download(address string) ([]byte, error) {
	client := http.Client{Timeout: time.Minute}
	r, err := client.Get(address)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", address, r.Status)
	}
	return io.ReadAll(r.Body)
}
