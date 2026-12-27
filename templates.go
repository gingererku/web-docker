package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

var templates *template.Template

type PageData struct {
	Text   string
	Banner string
	Result string
	Error  string
}

func loadTemplates() {
	var err error
	templates, err = template.ParseFiles("templates/index.html", "templates/about.html")
	if err != nil {
		log.Fatal("Error parsing templates: ", err)
	}
}

// renderError shows the message inside the main page with the given status code.
func renderError(w http.ResponseWriter, status int, data PageData, message string) {
	data.Error = message
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "index.html", data); err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func renderTemplate(w http.ResponseWriter, tmplName string, data PageData) {
	var buf bytes.Buffer

	err := templates.ExecuteTemplate(&buf, tmplName, data)
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	buf.WriteTo(w)
}
