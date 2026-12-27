package main

import (
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) { //get
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		//w.Write([]byte("Nada"))
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	renderTemplate(w, "index.html", PageData{})
}

func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "405 Method Not Allowed ", http.StatusMethodNotAllowed)
		return
	}
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	bannerName := r.FormValue("banner")

	if text == "" {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	banner, exists := banners[bannerName]
	if !exists {
		http.Error(w, "404 Banner Not Found", http.StatusNotFound)
		return
	}

	asciiResult, valid := generateASCII(text, banner)
	if !valid {
		http.Error(w, "400 Bad Request: Only standard ASCII characters (32-126) are allowed", http.StatusBadRequest)
		return
	}

	renderTemplate(w, "index.html", PageData{
		Text:   text,
		Banner: bannerName,
		Result: asciiResult,
	})
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/about" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	renderTemplate(w, "about.html", PageData{})
}
