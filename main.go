// orders-api is a RESTful API for managing project orders at Russ Bassett Corporation.
// It uses only the Go standard library (net/http, encoding/json, crypto/rand) and
// requires Go 1.22 or later for method-qualified routing and PathValue support.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/sbaniya091/orders-api/handlers"
	"github.com/sbaniya091/orders-api/middleware"
	"github.com/sbaniya091/orders-api/store"
)

func main() {
	// Configuration via environment variables with sane local defaults.
	apiKey := getEnv("API_KEY", "russ-bassett-secret-key")
	port := getEnv("PORT", "8080")

	// Initialise dependencies.
	s := store.New()
	h := &handlers.OrderHandler{Store: s}

	// Register routes using Go 1.22 method-qualified patterns.
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", h.CreateOrder)
	mux.HandleFunc("GET /orders", h.ListOrders)
	mux.HandleFunc("GET /orders/{id}", h.GetOrder)
	mux.HandleFunc("PUT /orders/{id}", h.UpdateOrder)
	mux.HandleFunc("DELETE /orders/{id}", h.DeleteOrder)

	// Wrap the entire mux with API key authentication.
	protected := middleware.APIKeyAuth(apiKey)(mux)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Orders API starting on %s", addr)
	log.Printf("Authenticate requests with header: X-API-Key: %s", apiKey)

	if err := http.ListenAndServe(addr, protected); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

// getEnv returns the value of the environment variable named key,
// or fallback when the variable is unset or empty.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
