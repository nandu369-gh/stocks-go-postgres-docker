// Package router configures the stock API routes.
package router

import (
	"stocks-go-postgres/middleware"

	"github.com/gorilla/mux"
)

// Router maps API paths to handlers.
func Router() *mux.Router {
	router := mux.NewRouter()

	// Fetch a single stock by ID.
	router.HandleFunc("/api/stock/{id}", middleware.GetStock).Methods("GET", "OPTIONS")

	// Fetch all stocks.
	router.HandleFunc("/api/stock", middleware.GetAllStock).Methods("GET", "OPTIONS")

	// Create a new stock.
	router.HandleFunc("/api/newstock", middleware.CreateStock).Methods("POST", "OPTIONS")

	// Update an existing stock by ID.
	router.HandleFunc("/api/stock/{id}", middleware.UpdateStock).Methods("PUT", "OPTIONS")

	// Delete a stock by ID.
	router.HandleFunc("/api/deletestock/{id}", middleware.DeleteStock).Methods("DELETE", "OPTIONS")

	return router
}
