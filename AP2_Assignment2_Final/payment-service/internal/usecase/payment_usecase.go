package usecase

import (
	"AP2_Assignment3/AP2_Assignment2_Final/models"
	"AP2_Assignment3/AP2_Assignment2_Final/payment-service/internal/domain"
	"errors"

	"github.com/google/uuid"
)

type MessagePublisher interface {
	PublishPaymentCompleted(event models.PaymentCompletedEvent) error
}

type PaymentUseCase struct {
	Repo      domain.PaymentRepository
	Publisher MessagePublisher
}

func (u *PaymentUseCase) Authorize(orderID string, amount int64) (*domain.Payment, error) {
	if amount > 100000 {
		return nil, errors.New("declined: amount exceeds limit")
	}

	p := &domain.Payment{
		ID:      uuid.New().String(),
		OrderID: orderID,
		Amount:  amount,
		Status:  "Authorized",
	}

	err := u.Repo.Save(p)
	if err != nil {
		return nil, err
	}

	event := models.PaymentCompletedEvent{
		EventID:       uuid.New().String(),
		PaymentID:     p.ID,
		OrderID:       p.OrderID,
		Amount:        p.Amount,
		CustomerEmail: "user@example.com",
		Status:        p.Status,
	}

	_ = u.Publisher.PublishPaymentCompleted(event)

	return p, nil
}
