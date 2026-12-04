package web

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// Without a built panel every page explains how to build it.
func TestPlaceholderOrPanel(t *testing.T) {
	rec := get(t, "/")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("/ answered %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
}

// With the panel built (tools/build-panel.sh): its routes fall back to index.html, its service
// worker and assets are served, and a missing file is a 404, not the page.
func TestBuiltPanel(t *testing.T) {
	dist, _ := fs.Sub(files, "dist")
	if _, err := fs.Stat(dist, "index.html"); err != nil {
		t.Skip("panel not built")
	}
	for _, p := range []string{"/", "/login", "/settings"} {
		rec := get(t, p)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `<div id="app">`) {
			t.Fatalf("%s answered %d without the panel's page", p, rec.Code)
		}
		if rec.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("%s is cached: %q", p, rec.Header().Get("Cache-Control"))
		}
	}
	for _, p := range []string{"/sw.js", "/sw-kit.js"} {
		if rec := get(t, p); rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
			t.Fatalf("%s answered %d %q", p, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
	if rec := get(t, "/missing.js"); rec.Code != http.StatusNotFound {
		t.Fatalf("/missing.js answered %d", rec.Code)
	}
}
