package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

func main() {
	var err error

	loadTemplates()
	loadBanners()

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", noDirList(fs)))

	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/ascii-art", asciiHandler)
	mux.HandleFunc("/about", aboutHandler)

	fmt.Println("Server starting on http://localhost:8080 ...")
	err = http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatal("Error starting server: ", err)
	}

}

// noDirList hides directory listings from the static file server.
func noDirList(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
