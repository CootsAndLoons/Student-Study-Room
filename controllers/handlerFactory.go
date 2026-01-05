package controllers

import (
	"net/http"
	"studentStudyRoom/logger"
	"text/template"
)

type HandlerFactory struct {
	Templates *template.Template
	Logger    *logger.CustomLogger
}

func NewHandlerFactory(logger *logger.CustomLogger) (*HandlerFactory, error) {
	templates, err := template.ParseGlob("views/*.html")
	if err != nil {
		return nil, err
	}

	return &HandlerFactory{
		Templates: templates,
		Logger:    logger,
	}, nil
}

func (hf *HandlerFactory) Render(w http.ResponseWriter, templateName string, data interface{}) error {
	err := hf.Templates.ExecuteTemplate(w, templateName, data)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		hf.Logger.Error("Problem parsing the templates", err)
	}
	return nil
}
