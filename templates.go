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
}

func loadTemplates() {
	var err error
	templates, err = template.ParseFiles("templates/index.html", "templates/about.html")
	if err != nil {
		log.Fatal("Error parsing templates: ", err)
	}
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
