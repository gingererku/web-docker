package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	var err error

	loadTemplates()
	loadBanners()

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/ascii-art", asciiHandler)
	mux.HandleFunc("/about", aboutHandler)

	fmt.Println("Server starting on http://localhost:8080 ...")
	err = http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatal("Error starting server: ", err)
	}
  
}

/*
	func main() {
		fs := http.FileServer(http.Dir("static"))
		http.Handle("/static/", http.StripPrefix("/static/", fs))

		http.HandleFunc("/", homeHandler)
		http.HandleFunc("/ascii-art", asciiHandler)

		fmt.Println("Server starting on http://localhost:8080 ...")
		err := http.ListenAndServe(":8080", nil) //net , DefaultServeMux
		if err != nil {
			fmt.Println("Error starting server:", err)
		}

}
*/
