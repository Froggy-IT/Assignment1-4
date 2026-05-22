package repository

import (
	"AP2_Assignment3/AP2_Assignment2_Final/payment-service/internal/domain"
	"sync"
)

type PaymentRepository interface {
	Save(p *domain.Payment) error
	ListByStatus(status string) ([]*domain.Payment, error)
}

type paymentRepository struct {
	mu       sync.RWMutex
	payments []*domain.Payment
}

func NewPaymentRepository() domain.PaymentRepository {
	return &paymentRepository{
		payments: make([]*domain.Payment, 0),
	}
}

func (r *paymentRepository) Save(p *domain.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.payments = append(r.payments, p)
	return nil
}

func (r *paymentRepository) ListByStatus(status string) ([]*domain.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var filtered []*domain.Payment
	for _, p := range r.payments {
		if p.Status == status {
			filtered = append(filtered, p)
		}
	}
	return filtered, nil
}
