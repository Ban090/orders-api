// Package handlers contains the HTTP handler functions for the Orders API.
package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sbaniya091/orders-api/models"
	"github.com/sbaniya091/orders-api/store"
)

// OrderHandler bundles the dependencies needed by order HTTP handlers.
type OrderHandler struct {
	Store *store.Store
}

// ── helpers ────────────────────────────────────────────────────────────────

// respond serialises body as JSON and writes it with the given status code.
func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// apiError is the standard error envelope returned on all failures.
type apiError struct {
	Error string `json:"error"`
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respond(w, status, apiError{Error: msg})
}

// ── handlers ───────────────────────────────────────────────────────────────

// CreateOrder handles POST /orders
//
//	Request body:
//	  { "client_name": "Acme Corp", "project_type": "Console System",
//	    "status": "Pending", "delivery_date": "2025-12-31" }
//
//	Responses:
//	  201 Created  – order JSON
//	  400 Bad Request – validation failure
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req models.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.ClientName == "" {
		respondError(w, http.StatusBadRequest, "client_name is required")
		return
	}
	if req.ProjectType == "" {
		respondError(w, http.StatusBadRequest, "project_type is required")
		return
	}
	if req.DeliveryDate == "" {
		respondError(w, http.StatusBadRequest, "delivery_date is required (format: YYYY-MM-DD)")
		return
	}
	if req.Status == "" {
		req.Status = models.StatusPending // sensible default
	} else if !req.Status.IsValid() {
		respondError(w, http.StatusBadRequest, "status must be one of: Pending, In Progress, Completed")
		return
	}

	order, err := h.Store.Create(req)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respond(w, http.StatusCreated, order)
}

// GetOrder handles GET /orders/{id}
//
//	Responses:
//	  200 OK       – order JSON
//	  404 Not Found
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	order, err := h.Store.GetByID(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			respondError(w, http.StatusNotFound, "order not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respond(w, http.StatusOK, order)
}

// UpdateOrder handles PUT /orders/{id}
//
//	Request body (all fields optional – only supplied fields are changed):
//	  { "client_name": "...", "project_type": "...",
//	    "status": "...", "delivery_date": "YYYY-MM-DD" }
//
//	Responses:
//	  200 OK       – updated order JSON
//	  400 Bad Request
//	  404 Not Found
func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req models.UpdateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Status != "" && !req.Status.IsValid() {
		respondError(w, http.StatusBadRequest, "status must be one of: Pending, In Progress, Completed")
		return
	}

	order, err := h.Store.Update(id, req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			respondError(w, http.StatusNotFound, "order not found")
			return
		}
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	respond(w, http.StatusOK, order)
}

// DeleteOrder handles DELETE /orders/{id}
//
//	Responses:
//	  204 No Content
//	  404 Not Found
func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.Store.Delete(id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			respondError(w, http.StatusNotFound, "order not found")
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListOrders handles GET /orders
//
//	Query params:
//	  status – optional filter: "Pending" | "In Progress" | "Completed"
//
//	Responses:
//	  200 OK – JSON array of orders (empty array when none match)
//	  400 Bad Request – invalid status value
func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	statusFilter := models.Status(r.URL.Query().Get("status"))
	if statusFilter != "" && !statusFilter.IsValid() {
		respondError(w, http.StatusBadRequest, "status must be one of: Pending, In Progress, Completed")
		return
	}

	orders := h.Store.List(statusFilter)
	if orders == nil {
		orders = []models.Order{} // always return an array, never null
	}

	respond(w, http.StatusOK, orders)
}
