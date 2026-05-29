// Package middleware provides reusable HTTP middleware for the Orders API.
package middleware

import (
	"encoding/json"
	"net/http"
)

// APIKeyAuth returns middleware that enforces API key authentication via the
// X-API-Key request header.  Requests that omit or supply an incorrect key
// receive a 401 Unauthorized response and are not forwarded to the next handler.
func APIKeyAuth(validKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("X-API-Key")
			if key == "" || key != validKey {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error": "unauthorized: missing or invalid X-API-Key header",
				})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
