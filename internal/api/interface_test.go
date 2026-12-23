package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestServeInterface(t *testing.T) {
	built := serveInterface(fstest.MapFS{"index.html": {Data: []byte("pagina")}, "icon.svg": {Data: []byte("<svg/>")}, "assets/a-1.js": {Data: []byte("codigo")}})
	for _, test := range []struct{ method, path, body, cache string }{
		{"GET", "/", "pagina", "no-cache"},
		{"GET", "/agentes/coder", "pagina", "no-cache"},
		{"GET", "/assets", "pagina", "no-cache"},
		{"GET", "/icon.svg", "<svg/>", "no-cache"},
		{"GET", "/assets/a-1.js", "codigo", "private, max-age=31536000, immutable"},
		{"GET", "/assets/old.js", "", ""},
		{"GET", "/../go.mod", "", ""},
		{"POST", "/", "", ""},
	} {
		request := httptest.NewRequest(test.method, "/", nil)
		request.URL.Path = test.path
		response := httptest.NewRecorder()
		err := built(response, request)
		if test.body == "" {
			var refusal *apiError
			if !errors.As(err, &refusal) || refusal.Status != http.StatusNotFound {
				t.Errorf("%s %s: got %v", test.method, test.path, err)
			}
			continue
		}
		if err != nil || response.Code != 200 || response.Body.String() != test.body || response.Header().Get("Cache-Control") != test.cache || response.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: got %v, %d, %q, %v", test.path, err, response.Code, response.Body, response.Header())
		}
	}
	err := serveInterface(fstest.MapFS{})(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if err == nil || !strings.Contains(err.Error(), "npm run build") {
		t.Errorf("got %v", err)
	}
}
