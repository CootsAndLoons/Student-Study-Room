package main

import (
	"fmt"
	"log"
	"net/http"
	"studentStudyRoom/controllers"
	"studentStudyRoom/database"
	"studentStudyRoom/logger"
	"studentStudyRoom/services"
)

func main() {
	logger := logger.New()

	db, err := database.New()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
		fmt.Println(err)
	}
	defer db.Close()

	err = database.CreateTables(db)
	if err != nil {
		logger.Error("Couldn't initialize the database")
		fmt.Println(err)
	}
	canvasService := services.NewCanvasService(&http.Client{})
	courseService := services.NewCourseService(db, canvasService)

	handlerFactory, err := controllers.NewHandlerFactory(logger, db, courseService)
	if err != nil {
		logger.Error("Problem initializing the factory", err)
	}

	http.HandleFunc("GET /", handlerFactory.ShowLandingHandler)

	http.HandleFunc("GET /signup", handlerFactory.ShowSignupHandler)
	http.HandleFunc("POST /signup", handlerFactory.SignUp)

	http.HandleFunc("GET /login", handlerFactory.ShowLoginHandler)
	http.HandleFunc("POST /login", handlerFactory.Login)

	http.HandleFunc("GET /app", handlerFactory.Authenticate(handlerFactory.ShowAppHandler))
	http.HandleFunc("POST /app", handlerFactory.Authenticate(handlerFactory.AddSubject))

	// Course-based study room routes
	// WebSocket subscribe handler with authentication
	http.HandleFunc("GET /studyroom/{course}/subscribe", handlerFactory.Authenticate(handlerFactory.SubscribeHandler))
	// Study room page
	http.HandleFunc("GET /studyroom/{course}", handlerFactory.Authenticate(handlerFactory.ShowStudyRoomHandler))

	http.HandleFunc("GET /settings", handlerFactory.Authenticate(handlerFactory.ShowSettingsHandler))
	http.HandleFunc("GET /insights", handlerFactory.Authenticate(handlerFactory.ShowInsightsHandler))
	http.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	logger.Info("Server starting on http://localhost:8000")
	http.ListenAndServe(":8000", nil)
}
