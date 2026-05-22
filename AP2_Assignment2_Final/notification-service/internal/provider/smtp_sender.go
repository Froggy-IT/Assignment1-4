package provider

import (
	"context"
	"fmt"
	"net/smtp"

	"AP2_Assignment3/AP2_Assignment2_Final/models"
)

type SMTPSender struct {
	host     string
	port     string
	username string
	password string
	from     string
}

func NewSMTPSender(host, port, username, password, from string) *SMTPSender {
	return &SMTPSender{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

func (s *SMTPSender) Send(ctx context.Context, event models.PaymentCompletedEvent) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	addr := fmt.Sprintf("%s:%s", s.host, s.port)
	auth := smtp.PlainAuth("", s.username, s.password, s.host)
	message := []byte(fmt.Sprintf(
		"To: %s\r\nSubject: Payment notification\r\n\r\nPayment %s for order %s was %s. Amount: %d\r\n",
		event.CustomerEmail,
		event.PaymentID,
		event.OrderID,
		event.Status,
		event.Amount,
	))

	return smtp.SendMail(addr, auth, s.from, []string{event.CustomerEmail}, message)
}
