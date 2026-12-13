// Command orders demonstrates the order service with different storage and
// notification implementations. The service code itself is never changed.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"

	"github.com/wa7nt/solid-orders/internal/domain"
	"github.com/wa7nt/solid-orders/internal/notification"
	"github.com/wa7nt/solid-orders/internal/ports"
	"github.com/wa7nt/solid-orders/internal/repository"
	"github.com/wa7nt/solid-orders/internal/service"
)

type scenario struct {
	title    string
	repo     ports.RepositoryWriter
	notifier ports.Notifier
	input    service.CreateOrderInput
}

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	db, err := sql.Open("sqlite3", "orders.db")
	if err != nil {
		return fmt.Errorf("открыть базу данных: %w", err)
	}
	defer db.Close()

	sqliteRepo := repository.NewSQLiteRepo(db)
	if err := sqliteRepo.Init(ctx); err != nil {
		return err
	}

	memoryRepo := repository.NewMemoryRepo()
	if err := memoryRepo.Init(ctx); err != nil {
		return err
	}

	emailSender := notification.NewEmailSender(os.Stdout)
	smsSender := notification.NewSMSSender(os.Stdout)

	scenarios := []scenario{
		{
			title:    "SQLite + e-mail",
			repo:     sqliteRepo,
			notifier: emailSender,
			input: service.CreateOrderInput{
				Customer: domain.Customer{
					Name:  "Иван",
					Email: "ivan@example.com",
					Phone: "+7 900 123-45-67",
				},
				Products: []string{"apple", "banana"},
				Total:    10.5,
			},
		},
		{
			title:    "SQLite + SMS",
			repo:     sqliteRepo,
			notifier: smsSender,
			input: service.CreateOrderInput{
				Customer: domain.Customer{
					Name:  "Мария",
					Email: "maria@example.com",
					Phone: "+7 900 765-43-21",
				},
				Products: []string{"coffee", "milk"},
				Total:    12.9,
			},
		},
		{
			title:    "in-memory + e-mail",
			repo:     memoryRepo,
			notifier: emailSender,
			input: service.CreateOrderInput{
				Customer: domain.Customer{
					Name:  "Пётр",
					Email: "petr@example.com",
					Phone: "+7 900 555-55-55",
				},
				Products: []string{"tea"},
				Total:    5.4,
			},
		},
	}

	for _, current := range scenarios {
		if err := runScenario(ctx, current); err != nil {
			return err
		}
	}

	return nil
}

func runScenario(ctx context.Context, current scenario) error {
	fmt.Printf("=== %s ===\n", current.title)

	orderService := service.NewOrderService(current.repo, current.notifier)
	order, err := orderService.CreateOrder(ctx, current.input)
	if err != nil {
		return fmt.Errorf("%s: %w", current.title, err)
	}

	fmt.Printf(
		"Итог: заказ #%d сохранён, клиент %s уведомлён.\n\n",
		order.ID,
		order.Customer.Name,
	)

	return nil
}
