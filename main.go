package main

import (
	"fmt"
	"log"
	"net/http"
	"stocks-go-postgres/router"
)

// Starts the HTTP server.
func main() {
	r := router.Router()
	fmt.Println("Starting server on the port 8080....")

	log.Fatal(http.ListenAndServe(":8080", r))
}
