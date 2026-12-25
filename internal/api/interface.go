package api

import (
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// contentPolicy lets the page use only what comes from CubeTrail, so a text written by a
// model or an app cannot load or send anything.
const contentPolicy = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// serveInterface serves the files of the web interface. Any other address gets index.html,
// because the routes of the interface exist only in the browser.
func serveInterface(files fs.FS) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		notFound := &apiError{Status: http.StatusNotFound, Code: "not_found", Message: "page not found"}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			return notFound
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if info, err := fs.Stat(files, name); err != nil || info.IsDir() {
			if path.Ext(name) != "" {
				return notFound // A missing file, which must not look like a page.
			}
			name = "index.html"
		}
		if _, err := fs.Stat(files, name); errors.Is(err, fs.ErrNotExist) {
			return &apiError{Status: http.StatusNotFound, Code: "interface_not_built", Message: "the interface was not included: run npm run build in web/ and compile again"}
		}
		w.Header().Set("Content-Security-Policy", contentPolicy)
		// Vite puts a hash in the name of everything in assets.
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeFileFS(w, r, files, name)
		return nil
	}
}
