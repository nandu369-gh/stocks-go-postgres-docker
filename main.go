package main

import (
	"fmt"
	"log"
	"net/http"
	"stocks-go-postgres/router"

	"github.com/joho/godotenv"
)

// Starts the API server.
func main() {

	// Load environment variables.
	_ = godotenv.Load()

	// Initialize routes.
	r := router.Router()

	// Server startup message.
	fmt.Println("Starting server on the port 8080....")

	// Start HTTP server.
	log.Fatal(http.ListenAndServe(":8080", r))
}
