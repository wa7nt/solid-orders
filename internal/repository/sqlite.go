// Package repository contains storage implementations.
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/wa7nt/solid-orders/internal/domain"
	"github.com/wa7nt/solid-orders/internal/ports"
)

var (
	_ ports.RepositoryWriter      = (*SQLiteRepo)(nil)
	_ ports.RepositoryInitializer = (*SQLiteRepo)(nil)
)

// SQLiteRepo stores orders in an SQLite database.
type SQLiteRepo struct {
	db *sql.DB
}

// NewSQLiteRepo creates an SQLite repository using an already opened
// database handle. The caller remains responsible for closing the handle.
func NewSQLiteRepo(db *sql.DB) *SQLiteRepo {
	return &SQLiteRepo{db: db}
}

// Init creates the schema required by the repository.
func (r *SQLiteRepo) Init(ctx context.Context) error {
	const schema = `
CREATE TABLE IF NOT EXISTS orders (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_name  TEXT NOT NULL,
    customer_email TEXT NOT NULL,
    customer_phone TEXT NOT NULL,
    products       TEXT NOT NULL,
    total          REAL NOT NULL,
    status         TEXT NOT NULL,
    created_at     TEXT NOT NULL
);`

	if _, err := r.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("создать схему SQLite: %w", err)
	}

	return nil
}

// Save inserts an order and returns its generated identifier.
func (r *SQLiteRepo) Save(ctx context.Context, order domain.Order) (int64, error) {
	products, err := json.Marshal(order.Products)
	if err != nil {
		return 0, fmt.Errorf("сериализовать список товаров: %w", err)
	}

	result, err := r.db.ExecContext(
		ctx,
		`INSERT INTO orders
			(customer_name, customer_email, customer_phone, products, total, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		order.Customer.Name,
		order.Customer.Email,
		order.Customer.Phone,
		string(products),
		order.Total,
		string(order.Status),
		order.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return 0, fmt.Errorf("вставить заказ: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("получить идентификатор заказа: %w", err)
	}

	return id, nil
}
