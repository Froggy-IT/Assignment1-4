package provider

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"time"

	"AP2_Assignment3/AP2_Assignment2_Final/models"
)

type MockEmailSender struct {
	latency     time.Duration
	failureRate int
	rnd         *rand.Rand
}

func NewMockEmailSender(latency time.Duration, failureRate int) *MockEmailSender {
	return &MockEmailSender{
		latency:     latency,
		failureRate: failureRate,
		rnd:         rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *MockEmailSender) Send(ctx context.Context, event models.PaymentCompletedEvent) error {
	timer := time.NewTimer(s.latency)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}

	if s.failureRate > 0 && s.rnd.Intn(100) < s.failureRate {
		return errors.New("simulated provider failure")
	}

	log.Printf("[MockEmail] sent to %s for order %s, payment %s, amount %d",
		event.CustomerEmail, event.OrderID, event.PaymentID, event.Amount)
	return nil
}
