package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func get(path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	newRouter().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestHome(t *testing.T) {
	if w := get("/"); w.Code != http.StatusOK {
		t.Errorf("GET / zwrócił %d, oczekiwano 200", w.Code)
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
