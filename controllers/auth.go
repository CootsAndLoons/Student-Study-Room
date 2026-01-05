package controllers

import (
	"fmt"
	"net/http"
	"text/template"
)

func ShowAuthHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("views/authenticate.html")
	if err != nil {
		fmt.Println("Template error:", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}
