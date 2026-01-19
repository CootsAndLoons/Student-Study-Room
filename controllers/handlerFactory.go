package controllers

import (
	"net/http"
	"os"
	"studentStudyRoom/logger"
	"studentStudyRoom/services"
	"text/template"

	"github.com/gorilla/sessions"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
)

type HandlerFactory struct {
	Templates     *template.Template
	Logger        *logger.CustomLogger
	DB            *sqlx.DB
	Store         *sessions.CookieStore
	Client        *http.Client
	CourseService *services.CourseService
	Hub           *Hub
}

func NewHandlerFactory(logger *logger.CustomLogger, db *sqlx.DB, courseService *services.CourseService) (*HandlerFactory, error) {
	funcMap := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	}
	
	templates, err := template.New("").Funcs(funcMap).ParseGlob("static/views/*.html")
	if err != nil {
		return nil, err
	}

	err = godotenv.Load()
	if err != nil {
		logger.Error("Warning: .env file not found")
	}

	return &HandlerFactory{
		Templates:     templates,
		Logger:        logger,
		DB:            db,
		Store:         sessions.NewCookieStore([]byte(os.Getenv("SESSION_KEY"))),
		Client:        &http.Client{},
		CourseService: courseService,
		Hub:           NewHub(db),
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
