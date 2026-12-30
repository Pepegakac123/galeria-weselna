package main

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
)

func main() {
	log.Println("Serwer działa: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", newRouter(os.DirFS("web/dist"))))
}

func newRouter(web fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web))
	mux.HandleFunc("GET /api/photos", handlePhotos)
	return mux
}

func handlePhotos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, "[]")
}
