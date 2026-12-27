package main

import (
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) { //get
	if r.URL.Path != "/" {
		renderError(w, http.StatusNotFound, PageData{}, "404: Page not found.")
		return
	}
	if r.Method != http.MethodGet {
		renderError(w, http.StatusMethodNotAllowed, PageData{}, "405: Method not allowed.")
		return
	}

	renderTemplate(w, "index.html", PageData{})
}

func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed, PageData{}, "405: Use the form to generate ASCII art.")
		return
	}
	err := r.ParseForm()
	if err != nil {
		renderError(w, http.StatusBadRequest, PageData{}, "400: The request could not be read.")
		return
	}

	text := r.FormValue("text")
	bannerName := r.FormValue("banner")

	if text == "" {
		renderError(w, http.StatusBadRequest, PageData{Text: text, Banner: bannerName}, "400: Please type some text first.")
		return
	}

	banner, exists := banners[bannerName]
	if !exists {
		renderError(w, http.StatusNotFound, PageData{Text: text}, "404: Banner not found.")
		return
	}

	asciiResult, valid := generateASCII(text, banner)
	if !valid {
		renderError(w, http.StatusBadRequest, PageData{Text: text, Banner: bannerName}, "400: Only English letters, numbers and symbols are allowed.")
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
