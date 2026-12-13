package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/wa7nt/solid-orders/internal/domain"
	"github.com/wa7nt/solid-orders/internal/ports"
	"github.com/wa7nt/solid-orders/internal/service"
)

// mockWriter is a RepositoryWriter test double: it records saved orders and
// never touches a real database.
type mockWriter struct {
	saved []domain.Order
	id    int64
	err   error
}

var _ ports.RepositoryWriter = (*mockWriter)(nil)

func (m *mockWriter) Save(_ context.Context, order domain.Order) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}

	m.saved = append(m.saved, order)

	return m.id, nil
}

// mockNotifier is a Notifier test double that records delivered messages.
type mockNotifier struct {
	sent []domain.Message
	err  error
}

var _ ports.Notifier = (*mockNotifier)(nil)

func (m *mockNotifier) Send(_ context.Context, message domain.Message) error {
	if m.err != nil {
		return m.err
	}

	m.sent = append(m.sent, message)

	return nil
}

func validInput() service.CreateOrderInput {
	return service.CreateOrderInput{
		Customer: domain.Customer{
			Name:  "Иван",
			Email: "ivan@example.com",
			Phone: "+7 900 123-45-67",
		},
		Products: []string{"apple", "banana"},
		Total:    10.5,
	}
}

func TestCreateOrderSuccess(t *testing.T) {
	t.Parallel()

	writer := &mockWriter{id: 42}
	notifier := &mockNotifier{}
	orderService := service.NewOrderService(writer, notifier)

	order, err := orderService.CreateOrder(context.Background(), validInput())
	if err != nil {
		t.Fatalf("CreateOrder() error = %v", err)
	}

	if order.ID != 42 {
		t.Errorf("order.ID = %d, want 42", order.ID)
	}
	if order.Status != domain.StatusPending {
		t.Errorf("order.Status = %q, want %q", order.Status, domain.StatusPending)
	}
	if order.CreatedAt.IsZero() {
		t.Error("order.CreatedAt is zero")
	}

	if len(writer.saved) != 1 {
		t.Fatalf("saved orders = %d, want 1", len(writer.saved))
	}
	saved := writer.saved[0]
	if saved.Customer.Name != "Иван" {
		t.Errorf("saved customer = %q, want %q", saved.Customer.Name, "Иван")
	}
	if len(saved.Products) != 2 {
		t.Errorf("saved products = %d, want 2", len(saved.Products))
	}

	if len(notifier.sent) != 1 {
		t.Fatalf("sent messages = %d, want 1", len(notifier.sent))
	}
	message := notifier.sent[0]
	if !strings.Contains(message.Subject(), "42") {
		t.Errorf("message subject = %q, want order ID", message.Subject())
	}
	if !strings.Contains(message.Body(), "apple") {
		t.Errorf("message body = %q, want product list", message.Body())
	}
	if message.Recipient().Email != "ivan@example.com" {
		t.Errorf("message recipient = %q, want %q", message.Recipient().Email, "ivan@example.com")
	}
}

func TestCreateOrderReturnsErrorWhenSaveFails(t *testing.T) {
	t.Parallel()

	saveErr := errors.New("база данных недоступна")
	writer := &mockWriter{err: saveErr}
	notifier := &mockNotifier{}
	orderService := service.NewOrderService(writer, notifier)

	_, err := orderService.CreateOrder(context.Background(), validInput())
	if !errors.Is(err, saveErr) {
		t.Fatalf("CreateOrder() error = %v, want wrapped %v", err, saveErr)
	}

	if len(notifier.sent) != 0 {
		t.Errorf("sent messages = %d, want 0 after save error", len(notifier.sent))
	}
}

func TestCreateOrderReturnsErrorWhenNotificationFails(t *testing.T) {
	t.Parallel()

	sendErr := errors.New("SMTP недоступен")
	writer := &mockWriter{id: 7}
	notifier := &mockNotifier{err: sendErr}
	orderService := service.NewOrderService(writer, notifier)

	_, err := orderService.CreateOrder(context.Background(), validInput())
	if !errors.Is(err, sendErr) {
		t.Fatalf("CreateOrder() error = %v, want wrapped %v", err, sendErr)
	}

	if len(writer.saved) != 1 {
		t.Errorf("saved orders = %d, want 1", len(writer.saved))
	}
}

func TestCreateOrderValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*service.CreateOrderInput)
	}{
		{
			name: "empty customer name",
			mutate: func(input *service.CreateOrderInput) {
				input.Customer.Name = "   "
			},
		},
		{
			name: "no products",
			mutate: func(input *service.CreateOrderInput) {
				input.Products = nil
			},
		},
		{
			name: "empty product name",
			mutate: func(input *service.CreateOrderInput) {
				input.Products = []string{"apple", " "}
			},
		},
		{
			name: "non-positive total",
			mutate: func(input *service.CreateOrderInput) {
				input.Total = 0
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			input := validInput()
			test.mutate(&input)

			writer := &mockWriter{id: 1}
			notifier := &mockNotifier{}
			orderService := service.NewOrderService(writer, notifier)

			_, err := orderService.CreateOrder(context.Background(), input)
			if !errors.Is(err, service.ErrInvalidOrder) {
				t.Fatalf("CreateOrder() error = %v, want ErrInvalidOrder", err)
			}

			if len(writer.saved) != 0 {
				t.Errorf("saved orders = %d, want 0", len(writer.saved))
			}
			if len(notifier.sent) != 0 {
				t.Errorf("sent messages = %d, want 0", len(notifier.sent))
			}
		})
	}
}
