package controllers

import (
	"fmt"
	"net/http"
	"text/template"
)

type HandlerFactory struct {
	Templates *template.Template
}

func NewHandlerFactory() (*HandlerFactory, error) {

	templates, err := template.ParseGlob("views/*.html")
	if err != nil {
		return nil, fmt.Errorf("template parse error: %w", err)
	}

	return &HandlerFactory{
		Templates: templates,
	}, nil
}

func (hf *HandlerFactory) Render(w http.ResponseWriter, templateName string, data interface{}) error {
	err := hf.Templates.ExecuteTemplate(w, templateName, data)
	if err != nil {
		fmt.Println("Template error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
	return nil
}
