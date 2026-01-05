package main

import (
	"fmt"
	"net/http"
	"studentStudyRoom/controllers"
)

func main() {

	http.HandleFunc("GET /", controllers.ShowLandingHandler)
	http.HandleFunc("GET /authenticate", controllers.ShowAuthHandler)

	fmt.Println("Routes registered:")
	fmt.Println("  GET /")
	fmt.Println("  GET /authenticate")

	fmt.Println("Server starting on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
