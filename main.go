package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	log.Println("Serwer działa: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", newRouter()))
}

// newRouter jest osobno, żeby testy mogły sprawdzać adresy bez uruchamiania serwera.
func newRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleHome) // {$} = dokładnie "/", inne adresy dostają 404
	mux.HandleFunc("GET /api/photos", handlePhotos)
	return mux
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Galeria weselna")
}

func handlePhotos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// shortcut: zawsze pusta lista, prawdziwe zdjęcia dojdą w zadaniu 10
	fmt.Fprintln(w, "[]")
}
