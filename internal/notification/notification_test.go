package notification_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/wa7nt/solid-orders/internal/domain"
	"github.com/wa7nt/solid-orders/internal/notification"
)

type testMessage struct {
	recipient domain.Customer
	subject   string
	body      string
}

var _ domain.Message = testMessage{}

func (m testMessage) Recipient() domain.Customer { return m.recipient }
func (m testMessage) Subject() string            { return m.subject }
func (m testMessage) Body() string               { return m.body }

func TestEmailSenderSend(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	sender := notification.NewEmailSender(&output)

	err := sender.Send(context.Background(), testMessage{
		recipient: domain.Customer{Name: "Иван", Email: "ivan@example.com"},
		subject:   "Заказ #1 оформлен",
		body:      "Спасибо за заказ!",
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	got := output.String()
	for _, want := range []string{"[EMAIL]", "Иван", "ivan@example.com", "Заказ #1 оформлен", "Спасибо за заказ!"} {
		if !strings.Contains(got, want) {
			t.Errorf("email output does not contain %q:\n%s", want, got)
		}
	}
}

func TestEmailSenderRejectsMissingEmail(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	sender := notification.NewEmailSender(&output)

	err := sender.Send(context.Background(), testMessage{
		recipient: domain.Customer{Name: "Иван"},
	})
	if err == nil {
		t.Fatal("Send() error = nil, want error about missing e-mail")
	}
	if output.Len() != 0 {
		t.Errorf("output = %q, want empty output", output.String())
	}
}

func TestSMSSenderSend(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	sender := notification.NewSMSSender(&output)

	err := sender.Send(context.Background(), testMessage{
		recipient: domain.Customer{Name: "Мария", Phone: "+7 900 765-43-21"},
		subject:   "Заказ #2 оформлен",
		body:      "Ваш заказ успешно создан.",
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	got := output.String()
	for _, want := range []string{"[SMS]", "Мария", "+7 900 765-43-21", "Ваш заказ успешно создан."} {
		if !strings.Contains(got, want) {
			t.Errorf("SMS output does not contain %q:\n%s", want, got)
		}
	}
}

func TestSMSSenderRejectsMissingPhone(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	sender := notification.NewSMSSender(&output)

	err := sender.Send(context.Background(), testMessage{
		recipient: domain.Customer{Name: "Мария"},
	})
	if err == nil {
		t.Fatal("Send() error = nil, want error about missing phone")
	}
	if output.Len() != 0 {
		t.Errorf("output = %q, want empty output", output.String())
	}
}
