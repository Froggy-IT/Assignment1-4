package provider

import (
	"context"

	"AP2_Assignment3/AP2_Assignment2_Final/models"
)

type EmailSender interface {
	Send(ctx context.Context, event models.PaymentCompletedEvent) error
}
