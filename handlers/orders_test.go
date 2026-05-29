package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sbaniya091/orders-api/handlers"
	"github.com/sbaniya091/orders-api/models"
	"github.com/sbaniya091/orders-api/store"
)

// newHandler returns a handler backed by a fresh, empty store.
func newHandler() *handlers.OrderHandler {
	return &handlers.OrderHandler{Store: store.New()}
}

// seedOrder is a helper that creates one order directly in the store.
func seedOrder(t *testing.T, h *handlers.OrderHandler, clientName string) models.Order {
	t.Helper()
	o, err := h.Store.Create(models.CreateOrderRequest{
		ClientName:   clientName,
		ProjectType:  "Console System",
		Status:       models.StatusPending,
		DeliveryDate: "2025-12-31",
	})
	if err != nil {
		t.Fatalf("seedOrder: %v", err)
	}
	return o
}

// ── CreateOrder ─────────────────────────────────────────────────────────────

func TestCreateOrder_Success(t *testing.T) {
	h := newHandler()

	body := `{"client_name":"Acme Corp","project_type":"Console System","status":"Pending","delivery_date":"2025-12-31"}`
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateOrder(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", w.Code, w.Body.String())
	}

	var order models.Order
	if err := json.NewDecoder(w.Body).Decode(&order); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if order.ID == "" {
		t.Error("expected non-empty ID in response")
	}
	if order.ClientName != "Acme Corp" {
		t.Errorf("client_name: got %q, want %q", order.ClientName, "Acme Corp")
	}
	if order.Status != models.StatusPending {
		t.Errorf("status: got %q, want %q", order.Status, models.StatusPending)
	}
}

func TestCreateOrder_DefaultsStatusToPending(t *testing.T) {
	h := newHandler()

	body := `{"client_name":"Acme","project_type":"Rack","delivery_date":"2025-06-01"}`
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateOrder(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}
	var order models.Order
	_ = json.NewDecoder(w.Body).Decode(&order)
	if order.Status != models.StatusPending {
		t.Errorf("expected default status Pending, got %q", order.Status)
	}
}

func TestCreateOrder_MissingClientName(t *testing.T) {
	h := newHandler()

	body := `{"project_type":"Console System","status":"Pending","delivery_date":"2025-12-31"}`
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCreateOrder_MissingDeliveryDate(t *testing.T) {
	h := newHandler()

	body := `{"client_name":"Acme","project_type":"Console","status":"Pending"}`
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCreateOrder_InvalidStatus(t *testing.T) {
	h := newHandler()

	body := `{"client_name":"Acme","project_type":"Console","status":"Shipped","delivery_date":"2025-12-31"}`
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCreateOrder_InvalidDateFormat(t *testing.T) {
	h := newHandler()

	body := `{"client_name":"Acme","project_type":"Console","delivery_date":"31-12-2025"}`
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	h.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCreateOrder_InvalidJSON(t *testing.T) {
	h := newHandler()

	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()

	h.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// ── GetOrder ────────────────────────────────────────────────────────────────

func TestGetOrder_Success(t *testing.T) {
	h := newHandler()
	seeded := seedOrder(t, h, "GetClient")

	req := httptest.NewRequest(http.MethodGet, "/orders/"+seeded.ID, nil)
	req.SetPathValue("id", seeded.ID)
	w := httptest.NewRecorder()

	h.GetOrder(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var order models.Order
	_ = json.NewDecoder(w.Body).Decode(&order)
	if order.ID != seeded.ID {
		t.Errorf("ID mismatch: got %q, want %q", order.ID, seeded.ID)
	}
}

func TestGetOrder_NotFound(t *testing.T) {
	h := newHandler()

	req := httptest.NewRequest(http.MethodGet, "/orders/does-not-exist", nil)
	req.SetPathValue("id", "does-not-exist")
	w := httptest.NewRecorder()

	h.GetOrder(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ── UpdateOrder ─────────────────────────────────────────────────────────────

func TestUpdateOrder_Success(t *testing.T) {
	h := newHandler()
	seeded := seedOrder(t, h, "OldName")

	body := `{"client_name":"NewName","status":"In Progress"}`
	req := httptest.NewRequest(http.MethodPut, "/orders/"+seeded.ID, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", seeded.ID)
	w := httptest.NewRecorder()

	h.UpdateOrder(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var updated models.Order
	_ = json.NewDecoder(w.Body).Decode(&updated)
	if updated.ClientName != "NewName" {
		t.Errorf("client_name: got %q, want %q", updated.ClientName, "NewName")
	}
	if updated.Status != models.StatusInProgress {
		t.Errorf("status: got %q, want %q", updated.Status, models.StatusInProgress)
	}
}

func TestUpdateOrder_NotFound(t *testing.T) {
	h := newHandler()

	body := `{"client_name":"Whoever"}`
	req := httptest.NewRequest(http.MethodPut, "/orders/ghost", bytes.NewBufferString(body))
	req.SetPathValue("id", "ghost")
	w := httptest.NewRecorder()

	h.UpdateOrder(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestUpdateOrder_InvalidStatus(t *testing.T) {
	h := newHandler()
	seeded := seedOrder(t, h, "Client")

	body := `{"status":"Unknown"}`
	req := httptest.NewRequest(http.MethodPut, "/orders/"+seeded.ID, bytes.NewBufferString(body))
	req.SetPathValue("id", seeded.ID)
	w := httptest.NewRecorder()

	h.UpdateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// ── DeleteOrder ─────────────────────────────────────────────────────────────

func TestDeleteOrder_Success(t *testing.T) {
	h := newHandler()
	seeded := seedOrder(t, h, "ToDelete")

	req := httptest.NewRequest(http.MethodDelete, "/orders/"+seeded.ID, nil)
	req.SetPathValue("id", seeded.ID)
	w := httptest.NewRecorder()

	h.DeleteOrder(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}

	// Confirm it's gone.
	req2 := httptest.NewRequest(http.MethodGet, "/orders/"+seeded.ID, nil)
	req2.SetPathValue("id", seeded.ID)
	w2 := httptest.NewRecorder()
	h.GetOrder(w2, req2)
	if w2.Code != http.StatusNotFound {
		t.Errorf("expected 404 after deletion, got %d", w2.Code)
	}
}

func TestDeleteOrder_NotFound(t *testing.T) {
	h := newHandler()

	req := httptest.NewRequest(http.MethodDelete, "/orders/ghost", nil)
	req.SetPathValue("id", "ghost")
	w := httptest.NewRecorder()

	h.DeleteOrder(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ── ListOrders ──────────────────────────────────────────────────────────────

func TestListOrders_Empty(t *testing.T) {
	h := newHandler()

	req := httptest.NewRequest(http.MethodGet, "/orders", nil)
	w := httptest.NewRecorder()

	h.ListOrders(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var orders []models.Order
	_ = json.NewDecoder(w.Body).Decode(&orders)
	if len(orders) != 0 {
		t.Errorf("expected 0 orders, got %d", len(orders))
	}
}

func TestListOrders_All(t *testing.T) {
	h := newHandler()
	seedOrder(t, h, "Client A")
	seedOrder(t, h, "Client B")

	req := httptest.NewRequest(http.MethodGet, "/orders", nil)
	w := httptest.NewRecorder()

	h.ListOrders(w, req)

	var orders []models.Order
	_ = json.NewDecoder(w.Body).Decode(&orders)
	if len(orders) != 2 {
		t.Errorf("expected 2 orders, got %d", len(orders))
	}
}

func TestListOrders_FilterByStatus(t *testing.T) {
	h := newHandler()
	seedOrder(t, h, "Pending Client")

	// Seed a Completed order directly.
	_, _ = h.Store.Create(models.CreateOrderRequest{
		ClientName:   "Done Client",
		ProjectType:  "Rack",
		Status:       models.StatusCompleted,
		DeliveryDate: "2025-01-01",
	})

	req := httptest.NewRequest(http.MethodGet, "/orders?status=Pending", nil)
	w := httptest.NewRecorder()

	h.ListOrders(w, req)

	var orders []models.Order
	_ = json.NewDecoder(w.Body).Decode(&orders)
	if len(orders) != 1 {
		t.Errorf("expected 1 pending order, got %d", len(orders))
	}
	if orders[0].Status != models.StatusPending {
		t.Errorf("expected Pending, got %q", orders[0].Status)
	}
}

func TestListOrders_InvalidStatusFilter(t *testing.T) {
	h := newHandler()

	req := httptest.NewRequest(http.MethodGet, "/orders?status=Unknown", nil)
	w := httptest.NewRecorder()

	h.ListOrders(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
