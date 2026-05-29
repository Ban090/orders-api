// Package store provides a thread-safe, in-memory repository for orders.
package store

import (
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/sbaniya091/orders-api/models"
)

// ErrNotFound is returned when an order cannot be located by ID.
var ErrNotFound = errors.New("order not found")

// Store is a thread-safe in-memory store for orders.
type Store struct {
	mu     sync.RWMutex
	orders map[string]models.Order
}

// New returns an initialised, empty Store.
func New() *Store {
	return &Store{
		orders: make(map[string]models.Order),
	}
}

// generateID creates a random UUID v4-formatted string using crypto/rand.
// No external dependencies are required.
func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40 // Version 4
	b[8] = (b[8] & 0x3f) | 0x80 // Variant: RFC 4122
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Create validates and stores a new order, returning the persisted record.
func (s *Store) Create(req models.CreateOrderRequest) (models.Order, error) {
	deliveryDate, err := time.Parse("2006-01-02", req.DeliveryDate)
	if err != nil {
		return models.Order{}, fmt.Errorf("invalid delivery_date %q: must be YYYY-MM-DD", req.DeliveryDate)
	}

	now := time.Now().UTC()
	order := models.Order{
		ID:           generateID(),
		ClientName:   req.ClientName,
		ProjectType:  req.ProjectType,
		Status:       req.Status,
		DeliveryDate: deliveryDate.UTC(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	s.mu.Lock()
	s.orders[order.ID] = order
	s.mu.Unlock()

	return order, nil
}

// GetByID retrieves a single order by its unique identifier.
func (s *Store) GetByID(id string) (models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	o, ok := s.orders[id]
	if !ok {
		return models.Order{}, ErrNotFound
	}
	return o, nil
}

// Update applies non-empty fields from req onto the existing order.
// Unknown IDs return ErrNotFound.
func (s *Store) Update(id string, req models.UpdateOrderRequest) (models.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	o, ok := s.orders[id]
	if !ok {
		return models.Order{}, ErrNotFound
	}

	if req.ClientName != "" {
		o.ClientName = req.ClientName
	}
	if req.ProjectType != "" {
		o.ProjectType = req.ProjectType
	}
	if req.Status != "" {
		o.Status = req.Status
	}
	if req.DeliveryDate != "" {
		d, err := time.Parse("2006-01-02", req.DeliveryDate)
		if err != nil {
			return models.Order{}, fmt.Errorf("invalid delivery_date %q: must be YYYY-MM-DD", req.DeliveryDate)
		}
		o.DeliveryDate = d.UTC()
	}

	o.UpdatedAt = time.Now().UTC()
	s.orders[id] = o
	return o, nil
}

// Delete removes an order from the store.
// Returns ErrNotFound if no order with the given ID exists.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.orders[id]; !ok {
		return ErrNotFound
	}
	delete(s.orders, id)
	return nil
}

// List returns all orders, optionally filtered by status.
// Pass an empty Status to return all orders.
func (s *Store) List(status models.Status) []models.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.Order, 0, len(s.orders))
	for _, o := range s.orders {
		if status == "" || o.Status == status {
			result = append(result, o)
		}
	}
	return result
}
