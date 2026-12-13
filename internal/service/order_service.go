// Package service contains application business logic. It depends only on
// interfaces and knows nothing about SQLite, e-mail or SMS.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wa7nt/solid-orders/internal/domain"
	"github.com/wa7nt/solid-orders/internal/ports"
)

// ErrInvalidOrder is returned when order input fails validation.
var ErrInvalidOrder = errors.New("некорректный заказ")

// OrderService creates orders and notifies customers.
type OrderService struct {
	repository ports.RepositoryWriter
	notifier   ports.Notifier
}

// NewOrderService injects storage and notification dependencies through
// their interfaces.
func NewOrderService(repository ports.RepositoryWriter, notifier ports.Notifier) *OrderService {
	return &OrderService{
		repository: repository,
		notifier:   notifier,
	}
}

// CreateOrderInput describes the data required to create an order.
type CreateOrderInput struct {
	Customer domain.Customer
	Products []string
	Total    float64
}

// CreateOrder validates the input, saves the order and notifies the
// customer. The service does not know which implementations are used.
func (s *OrderService) CreateOrder(ctx context.Context, input CreateOrderInput) (domain.Order, error) {
	if err := validateInput(input); err != nil {
		return domain.Order{}, err
	}

	order := domain.Order{
		Customer:  input.Customer,
		Products:  append([]string(nil), input.Products...),
		Total:     input.Total,
		Status:    domain.StatusPending,
		CreatedAt: time.Now().UTC(),
	}

	id, err := s.repository.Save(ctx, order)
	if err != nil {
		return domain.Order{}, fmt.Errorf("сохранить заказ: %w", err)
	}
	order.ID = id

	if err := s.notifier.Send(ctx, domain.NewOrderCreatedMessage(order)); err != nil {
		return domain.Order{}, fmt.Errorf("уведомить клиента по заказу #%d: %w", id, err)
	}

	return order, nil
}

func validateInput(input CreateOrderInput) error {
	if strings.TrimSpace(input.Customer.Name) == "" {
		return fmt.Errorf("%w: имя клиента обязательно", ErrInvalidOrder)
	}
	if len(input.Products) == 0 {
		return fmt.Errorf("%w: нужен хотя бы один товар", ErrInvalidOrder)
	}
	for _, product := range input.Products {
		if strings.TrimSpace(product) == "" {
			return fmt.Errorf("%w: название товара не может быть пустым", ErrInvalidOrder)
		}
	}
	if input.Total <= 0 {
		return fmt.Errorf("%w: сумма заказа должна быть больше нуля", ErrInvalidOrder)
	}

	return nil
}
