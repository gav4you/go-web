package export

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Files serves an export the way a host for plain files does: the files, an
// index.html for a directory, and 404.html for everything else. It has no API
// and doesn't know what a course is.
func Files(dir, base string) http.Handler {
	files := http.StripPrefix(strings.TrimSuffix(base, "/"), http.FileServer(http.Dir(dir)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "this server only has files", http.StatusMethodNotAllowed)
			return
		}
		name, ok := strings.CutPrefix(r.URL.Path, base)
		if ok {
			local := filepath.FromSlash(name)
			if name == "" {
				local = "."
			}
			if filepath.IsLocal(local) {
				info, err := os.Stat(filepath.Join(dir, local))
				if err == nil && info.IsDir() {
					_, err = os.Stat(filepath.Join(dir, local, "index.html"))
				}
				if err == nil {
					files.ServeHTTP(w, r)
					return
				}
			}
		}
		page, err := os.ReadFile(filepath.Join(dir, "404.html"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		w.Write(page)
	})
}
