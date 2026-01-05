package main

import (
	"fmt"
	"net/http"
	"studentStudyRoom/controllers"
)

func main() {
	handlerFactory, err := controllers.NewHandlerFactory()
	if err != nil {
		fmt.Println(err)
	}
	http.HandleFunc("GET /", handlerFactory.ShowLandingHandler)
	http.HandleFunc("GET /authenticate", handlerFactory.ShowAuthHandler)

	fmt.Println("Server starting on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
