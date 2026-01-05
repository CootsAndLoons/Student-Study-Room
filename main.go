package main

import (
	"net/http"
	"studentStudyRoom/controllers"
	"studentStudyRoom/logger"
)

func main() {
	logger := logger.New()

	handlerFactory, err := controllers.NewHandlerFactory(logger)
	if err != nil {
		logger.Error("Problem initializing the factory", err)
	}
	http.HandleFunc("GET /", handlerFactory.ShowLandingHandler)
	http.HandleFunc("GET /authenticate", handlerFactory.ShowAuthHandler)

	logger.Info("Server starting on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
