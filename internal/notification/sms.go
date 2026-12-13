package notification

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/wa7nt/solid-orders/internal/domain"
	"github.com/wa7nt/solid-orders/internal/ports"
)

var _ ports.Notifier = (*SMSSender)(nil)

// SMSSender delivers messages by SMS. Like EmailSender, it writes to an
// injected output stream so that the transport can be replaced easily.
type SMSSender struct {
	out io.Writer
}

// NewSMSSender creates an SMS sender that writes to out.
func NewSMSSender(out io.Writer) *SMSSender {
	return &SMSSender{out: out}
}

// Send delivers a message as an SMS.
func (s *SMSSender) Send(ctx context.Context, message domain.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	recipient := message.Recipient()
	if strings.TrimSpace(recipient.Phone) == "" {
		return fmt.Errorf("отправить SMS клиенту %q: номер телефона не указан", recipient.Name)
	}

	_, err := fmt.Fprintf(
		s.out,
		"[SMS] Кому: %s (%s)\n%s\n",
		recipient.Name,
		recipient.Phone,
		message.Body(),
	)
	if err != nil {
		return fmt.Errorf("отправить SMS: %w", err)
	}

	return nil
}
