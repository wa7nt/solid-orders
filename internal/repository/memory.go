package repository

import (
	"context"
	"sync"

	"github.com/wa7nt/solid-orders/internal/domain"
	"github.com/wa7nt/solid-orders/internal/ports"
)

var (
	_ ports.RepositoryWriter      = (*MemoryRepo)(nil)
	_ ports.RepositoryInitializer = (*MemoryRepo)(nil)
)

// MemoryRepo is an in-memory storage implementation. It shows that new
// storage types can be added without changing OrderService.
type MemoryRepo struct {
	mu     sync.Mutex
	nextID int64
	orders map[int64]domain.Order
}

// NewMemoryRepo creates an empty in-memory repository.
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{orders: make(map[int64]domain.Order)}
}

// Init implements RepositoryInitializer. No preparation is required for
// in-memory storage.
func (r *MemoryRepo) Init(ctx context.Context) error {
	return ctx.Err()
}

// Save stores a copy of the order and returns its assigned identifier.
func (r *MemoryRepo) Save(ctx context.Context, order domain.Order) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextID++
	order.ID = r.nextID
	r.orders[order.ID] = order

	return order.ID, nil
}
