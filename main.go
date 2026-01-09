package main

import (
	"log"
	"net/http"
	"studentStudyRoom/controllers"
	"studentStudyRoom/database"
	"studentStudyRoom/logger"
)

func main() {
	logger := logger.New()

	db, err := database.New()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	err = database.CreateTables(db)
	if err != nil {
		logger.Error("Couldn't initialize the database")
	}

	handlerFactory, err := controllers.NewHandlerFactory(logger, db)
	if err != nil {
		logger.Error("Problem initializing the factory", err)
	}
	http.HandleFunc("GET /", handlerFactory.ShowLandingHandler)

	http.HandleFunc("GET /signup", handlerFactory.ShowSignupHandler)
	http.HandleFunc("POST /signup", handlerFactory.SignUp)

	http.HandleFunc("GET /login", handlerFactory.ShowLoginHandler)
	http.HandleFunc("POST /login", handlerFactory.Login)

	http.HandleFunc("GET /app", handlerFactory.ShowAppHandler)

	http.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	logger.Info("Server starting on http://localhost:8000")
	http.ListenAndServe(":8000", nil)
}
