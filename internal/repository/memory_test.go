package repository_test

import (
	"context"
	"testing"

	"github.com/wa7nt/solid-orders/internal/domain"
	"github.com/wa7nt/solid-orders/internal/repository"
)

func TestMemoryRepoSave(t *testing.T) {
	t.Parallel()

	repo := repository.NewMemoryRepo()
	ctx := context.Background()

	if err := repo.Init(ctx); err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	firstID, err := repo.Save(ctx, domain.Order{Customer: domain.Customer{Name: "Иван"}})
	if err != nil {
		t.Fatalf("first Save() error = %v", err)
	}
	secondID, err := repo.Save(ctx, domain.Order{Customer: domain.Customer{Name: "Мария"}})
	if err != nil {
		t.Fatalf("second Save() error = %v", err)
	}

	if firstID != 1 {
		t.Errorf("first Save() id = %d, want 1", firstID)
	}
	if secondID != 2 {
		t.Errorf("second Save() id = %d, want 2", secondID)
	}
}

func TestMemoryRepoReturnsContextError(t *testing.T) {
	t.Parallel()

	repo := repository.NewMemoryRepo()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repo.Save(ctx, domain.Order{}); err == nil {
		t.Fatal("Save() error = nil, want context cancellation error")
	}
}
