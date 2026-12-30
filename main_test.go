package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(path string) *httptest.ResponseRecorder {
	web := fstest.MapFS{"index.html": {Data: []byte("<h1>Strona testowa</h1>")}}
	w := httptest.NewRecorder()
	newRouter(web).ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestHome(t *testing.T) {
	w := get("/")
	if w.Code != http.StatusOK {
		t.Errorf("GET / zwrócił %d, oczekiwano 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Strona testowa") {
		t.Errorf("GET / nie zwrócił index.html, tylko %q", w.Body)
	}
}

func TestPhotos(t *testing.T) {
	w := get("/api/photos")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/photos zwrócił %d, oczekiwano 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type to %q, oczekiwano application/json", ct)
	}
	var photos []any
	if err := json.Unmarshal(w.Body.Bytes(), &photos); err != nil || photos == nil {
		t.Errorf("odpowiedź %q nie jest listą JSON", w.Body)
	}
}

func TestUnknownPath(t *testing.T) {
	if w := get("/nie-ma"); w.Code != http.StatusNotFound {
		t.Errorf("GET /nie-ma zwrócił %d, oczekiwano 404", w.Code)
	}
}
