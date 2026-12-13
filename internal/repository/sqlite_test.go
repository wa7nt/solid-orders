package repository_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/wa7nt/solid-orders/internal/domain"
	"github.com/wa7nt/solid-orders/internal/repository"
)

func TestSQLiteRepoSave(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "orders.db"))
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("db.Close() error = %v", err)
		}
	})

	repo := repository.NewSQLiteRepo(db)
	ctx := context.Background()

	if err := repo.Init(ctx); err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	// Init must be safe to call more than once.
	if err := repo.Init(ctx); err != nil {
		t.Fatalf("second Init() error = %v", err)
	}

	order := domain.Order{
		Customer: domain.Customer{
			Name:  "Иван",
			Email: "ivan@example.com",
			Phone: "+7 900 123-45-67",
		},
		Products:  []string{"apple", "banana"},
		Total:     10.5,
		Status:    domain.StatusPending,
		CreatedAt: time.Now().UTC(),
	}

	id, err := repo.Save(ctx, order)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if id != 1 {
		t.Errorf("Save() id = %d, want 1", id)
	}

	var (
		customerName string
		products     string
		total        float64
		status       string
	)
	err = db.QueryRowContext(
		ctx,
		`SELECT customer_name, products, total, status FROM orders WHERE id = ?`,
		id,
	).Scan(&customerName, &products, &total, &status)
	if err != nil {
		t.Fatalf("select saved order: %v", err)
	}

	if customerName != "Иван" {
		t.Errorf("customer_name = %q, want %q", customerName, "Иван")
	}
	if products != `["apple","banana"]` {
		t.Errorf("products = %q, want JSON array", products)
	}
	if total != 10.5 {
		t.Errorf("total = %v, want 10.5", total)
	}
	if status != string(domain.StatusPending) {
		t.Errorf("status = %q, want %q", status, domain.StatusPending)
	}
}
