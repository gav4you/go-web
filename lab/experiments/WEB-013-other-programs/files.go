package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// A file comes from this address, and has this SHA-256 digest.
type file struct{ address, sum string }

// rocketLoader is what Cloudflare gives to the visitors of websites that have it switched on.
var rocketLoader = file{
	"https://ajax.cloudflare.com/cdn-cgi/scripts/7d0fa10a/cloudflare-static/rocket-loader.min.js",
	"ccf00d1923b0131a10e0c6d26f95e5dee6ebf8621a27e83c5a2f68a2e0093142",
}

// errGone says that nobody gives out this file any more.
var errGone = errors.New("isn't there any more")

// get downloads a file, and checks that it's the one that this test knows.
func get(f file, to string) error {
	data, err := download(f.address)
	if err != nil { // once more, because networks have bad moments
		time.Sleep(3 * time.Second)
		data, err = download(f.address)
	}
	if err != nil {
		return err
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != f.sum {
		return fmt.Errorf("%s isn't the file that this test knows", f.address)
	}
	return os.WriteFile(to, data, 0o644)
}

func download(address string) ([]byte, error) {
	client := http.Client{Timeout: 2 * time.Minute}
	r, err := client.Get(address)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	switch r.StatusCode {
	case http.StatusOK:
		return io.ReadAll(r.Body)
	case http.StatusNotFound, http.StatusGone:
		return nil, fmt.Errorf("%s %w", address, errGone)
	}
	return nil, fmt.Errorf("%s: %s", address, r.Status)
}
