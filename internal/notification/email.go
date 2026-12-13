// Package notification contains message delivery implementations.
package notification

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/wa7nt/solid-orders/internal/domain"
	"github.com/wa7nt/solid-orders/internal/ports"
)

var _ ports.Notifier = (*EmailSender)(nil)

// EmailSender delivers messages by e-mail. In this training project the
// message is written to the configured output stream; a real SMTP client
// can be added later without changing OrderService.
type EmailSender struct {
	out io.Writer
}

// NewEmailSender creates an e-mail sender that writes to out.
func NewEmailSender(out io.Writer) *EmailSender {
	return &EmailSender{out: out}
}

// Send delivers a message as an e-mail.
func (s *EmailSender) Send(ctx context.Context, message domain.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	recipient := message.Recipient()
	if strings.TrimSpace(recipient.Email) == "" {
		return fmt.Errorf("отправить e-mail клиенту %q: адрес не указан", recipient.Name)
	}

	_, err := fmt.Fprintf(
		s.out,
		"[EMAIL] Кому: %s <%s>\nТема: %s\n%s\n",
		recipient.Name,
		recipient.Email,
		message.Subject(),
		message.Body(),
	)
	if err != nil {
		return fmt.Errorf("отправить e-mail: %w", err)
	}

	return nil
}
