// Package domain contains the core business entities. It has no knowledge
// of databases, transport protocols or notification channels.
package domain

import "time"

// Status describes the lifecycle state of an order.
type Status string

const (
	// StatusPending is assigned to a newly created order.
	StatusPending Status = "pending"
)

// Customer contains the contact details required for notifications.
type Customer struct {
	Name  string
	Email string
	Phone string
}

// Order is the central business entity.
type Order struct {
	ID        int64
	Customer  Customer
	Products  []string
	Total     float64
	Status    Status
	CreatedAt time.Time
}
