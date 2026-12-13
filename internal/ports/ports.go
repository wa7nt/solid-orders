// Package ports declares the contracts that the application layer depends
// on. Concrete implementations live in the repository and notification
// packages and are connected to the service only in main.
package ports

import (
	"context"

	"github.com/wa7nt/solid-orders/internal/domain"
)

// RepositoryWriter persists orders. The contract is intentionally small:
// OrderService only needs to save an order and receive the assigned ID.
type RepositoryWriter interface {
	Save(ctx context.Context, order domain.Order) (int64, error)
}

// RepositoryInitializer prepares storage for use, for example by creating
// the required tables. It is separated from RepositoryWriter so that code
// which only writes orders is not forced to know about schema management.
type RepositoryInitializer interface {
	Init(ctx context.Context) error
}

// Notifier delivers a message to a customer.
type Notifier interface {
	Send(ctx context.Context, message domain.Message) error
}
