package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A library is a script that a page can have next to Go Web. sum is the SHA-256 digest of the file.
type library struct{ name, address, sum, start string }

const cdn = "https://cdnjs.cloudflare.com/ajax/libs/"

// Those that change functions of the browser or of the language, the most used library of all, which doesn't, and
// one that collects errors.
var libraries = []library{
	{"jQuery 3.7.1", cdn + "jquery/3.7.1/jquery.min.js", "fc9a93dd241f6b045cbff0481cf4e1901becd0e12fb45166a8f17f95823f0b1a", ""},
	{"core-js 3.52.0", cdn + "core-js/3.52.0/minified.js", "39d68b6461f4550db36793468a2da279359f5c420b92b581f1ed23611b13d534", ""},
	{"babel-polyfill 6.26.0", cdn + "babel-polyfill/6.26.0/polyfill.min.js", "59173f786dd1f3802f7ab26fd339aac4099dc10c6cb54a6a92213e6af277592a", ""},
	{"es6-shim 0.35.8", cdn + "es6-shim/0.35.8/es6-shim.min.js", "da3ac4de0ff4e42951e9db1c2a81958e75cc092fe9f6005c9559a032db9abb56", ""},
	{"zone.js 0.16.4", cdn + "zone.js/0.16.4/zone.umd.min.js", "25ae00d791853bf7a6ea71e9a657ef3066ca8b5c020d8e5e04b7b9cbbec51c7c", ""},
	{"Sentry 11.29.0", "https://browser.sentry-cdn.com/11.29.0/bundle.min.js", "e5976f4a6e163eecfceba31bd9f3559092fcf2133cf8ef15d7d7fdb53d7c4719", `Sentry.init({ dsn: "http://nobody@" + location.host + "/1" });`},
	{"Sugar 1.4.1", cdn + "sugar/1.4.1/sugar.min.js", "689f01025e77a665a9db7cc761273ce4807c091d2bc316356a40f0ae4af708eb", ""},
	{"MooTools 1.4.5, with its old names", cdn + "mootools/1.4.5/mootools-core-full-compat.js", "8bf6db2a492251c8fbbb9cb55252f04eacc84ea5f6472b6bc551e0b122c37cc0", ""},
	{"MooTools 1.6.0", cdn + "mootools/1.6.0/mootools-core.min.js", "6f4a2858fdab530825170c9a789e0a74797f2cf08dc168dc4bca987ae66e7564", ""},
	{"Prototype 1.6.0.3", cdn + "prototype/1.6.0.3/prototype.js", "1c9418e68631fa52f9dc1f338a4fa7b238d99e9519ebbc82819d9eae8b257bd1", ""},
	{"Prototype 1.7.3", cdn + "prototype/1.7.3/prototype.js", "46bc7c7b853bf69ab0b165153453f7c1e84bf6982fe8adb6245088a5f3de8360", ""},
}

const nothing = "nothing.js"

// file is the name that the library with this number has in the folder with the scripts.
func file(i int) string { return fmt.Sprintf("library%d.js", i) }

// get writes the libraries with this text in their name into dir, and an empty script, and returns their names.
func get(dir, only string) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, nothing), nil, 0o644); err != nil {
		return nil, err
	}
	var names []string
	for _, l := range libraries {
		if !strings.Contains(strings.ToLower(l.name), strings.ToLower(only)) {
			continue
		}
		code, err := download(l.address)
		if err != nil { // once more, because networks have bad moments
			time.Sleep(3 * time.Second)
			code, err = download(l.address)
		}
		if err != nil {
			return nil, err
		}
		if sum := sha256.Sum256(code); hex.EncodeToString(sum[:]) != l.sum {
			return nil, fmt.Errorf("%s isn't the file that this test knows", l.address)
		}
		if err := os.WriteFile(filepath.Join(dir, file(len(names))), append(code, "\n"+l.start...), 0o644); err != nil {
			return nil, err
		}
		names = append(names, l.name)
	}
	return names, nil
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
