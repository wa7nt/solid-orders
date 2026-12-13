package domain

import (
	"fmt"
	"strings"
)

// Message is the base contract for a message that can be delivered to a
// customer. Email, SMS and future notification channels work with this
// abstraction instead of a concrete order type.
type Message interface {
	Recipient() Customer
	Subject() string
	Body() string
}

// OrderCreatedMessage is an immutable message built from an order.
type OrderCreatedMessage struct {
	recipient Customer
	subject   string
	body      string
}

var _ Message = OrderCreatedMessage{}

// NewOrderCreatedMessage creates a notification about a successfully
// created order.
func NewOrderCreatedMessage(order Order) OrderCreatedMessage {
	return OrderCreatedMessage{
		recipient: order.Customer,
		subject:   fmt.Sprintf("Заказ #%d оформлен", order.ID),
		body: fmt.Sprintf(
			"Здравствуйте, %s!\nВаш заказ #%d на сумму %.2f руб. успешно создан.\nСостав: %s.\nСтатус: %s.",
			order.Customer.Name,
			order.ID,
			order.Total,
			strings.Join(order.Products, ", "),
			order.Status,
		),
	}
}

// Recipient returns the customer who should receive the message.
func (m OrderCreatedMessage) Recipient() Customer { return m.recipient }

// Subject returns the message subject. SMS senders may ignore it.
func (m OrderCreatedMessage) Subject() string { return m.subject }

// Body returns the message text.
func (m OrderCreatedMessage) Body() string { return m.body }
