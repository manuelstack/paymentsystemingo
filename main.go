package main

import (
	"log"
	"net/http"

	"payment-gateway/handlers"
	"payment-gateway/storage"
)

func main() {
	// Create a new Store
	store := storage.NewStore()

	// Create a new Handler with the store
	handler := handlers.NewHandler(store)

	// Register routes
	http.HandleFunc("/payments", handler.HandlePayments)
	http.HandleFunc("/payments/", handler.HandlePaymentActions)

	// Log server start
	log.Println("Server starting on :8080")

	// Start the server
	log.Fatal(http.ListenAndServe(":8080", nil))
}
