// Package models defines the core domain types for the Orders API.
package models

import "time"

// Status represents the lifecycle state of a project order.
type Status string

const (
	StatusPending    Status = "Pending"
	StatusInProgress Status = "In Progress"
	StatusCompleted  Status = "Completed"
)

// IsValid reports whether s is a recognised order status.
func (s Status) IsValid() bool {
	switch s {
	case StatusPending, StatusInProgress, StatusCompleted:
		return true
	}
	return false
}

// Order is the core domain model for a project order.
type Order struct {
	ID           string    `json:"id"`
	ClientName   string    `json:"client_name"`
	ProjectType  string    `json:"project_type"`
	Status       Status    `json:"status"`
	DeliveryDate time.Time `json:"delivery_date"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// CreateOrderRequest holds the fields required to create a new order.
// DeliveryDate must be supplied in YYYY-MM-DD format.
type CreateOrderRequest struct {
	ClientName   string `json:"client_name"`
	ProjectType  string `json:"project_type"`
	Status       Status `json:"status"`
	DeliveryDate string `json:"delivery_date"`
}

// UpdateOrderRequest holds fields that may be changed on an existing order.
// Any field left empty is ignored (partial update semantics).
type UpdateOrderRequest struct {
	ClientName   string `json:"client_name,omitempty"`
	ProjectType  string `json:"project_type,omitempty"`
	Status       Status `json:"status,omitempty"`
	DeliveryDate string `json:"delivery_date,omitempty"`
}
