package worker

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"AP2_Assignment3/AP2_Assignment2_Final/models"
	"AP2_Assignment3/AP2_Assignment2_Final/notification-service/internal/idempotency"
	"AP2_Assignment3/AP2_Assignment2_Final/notification-service/internal/provider"

	"github.com/streadway/amqp"
)

type NotificationWorker struct {
	sender      provider.EmailSender
	store       *idempotency.RedisStore
	maxRetries  int
	baseBackoff time.Duration
}

func NewNotificationWorker(sender provider.EmailSender, store *idempotency.RedisStore, maxRetries int, baseBackoff time.Duration) *NotificationWorker {
	return &NotificationWorker{
		sender:      sender,
		store:       store,
		maxRetries:  maxRetries,
		baseBackoff: baseBackoff,
	}
}

func (w *NotificationWorker) Handle(ctx context.Context, d amqp.Delivery) {
	var event models.PaymentCompletedEvent
	if err := json.Unmarshal(d.Body, &event); err != nil {
		log.Printf("[Worker] bad message: %v", err)
		_ = d.Nack(false, false)
		return
	}

	paymentID := event.PaymentID
	if paymentID == "" {
		paymentID = event.EventID
	}

	sent, err := w.store.IsSent(ctx, paymentID)
	if err != nil {
		log.Printf("[Idempotency] read failed: %v", err)
		_ = d.Nack(false, true)
		return
	}
	if sent {
		log.Printf("[Idempotency] already sent for payment %s", paymentID)
		_ = d.Ack(false)
		return
	}

	locked, err := w.store.TryStart(ctx, paymentID)
	if err != nil {
		log.Printf("[Idempotency] lock failed: %v", err)
		_ = d.Nack(false, true)
		return
	}
	if !locked {
		log.Printf("[Idempotency] duplicate in progress for payment %s", paymentID)
		time.Sleep(w.baseBackoff)
		_ = d.Nack(false, true)
		return
	}

	if err := w.sendWithRetry(ctx, event); err != nil {
		log.Printf("[Worker] notification failed for payment %s: %v", paymentID, err)
		_ = w.store.ClearProcessing(ctx, paymentID)
		_ = d.Nack(false, true)
		return
	}

	if err := w.store.MarkSent(ctx, paymentID); err != nil {
		log.Printf("[Idempotency] mark sent failed: %v", err)
		_ = d.Nack(false, true)
		return
	}

	_ = d.Ack(false)
}

func (w *NotificationWorker) sendWithRetry(ctx context.Context, event models.PaymentCompletedEvent) error {
	var lastErr error

	for attempt := 1; attempt <= w.maxRetries; attempt++ {
		lastErr = w.sender.Send(ctx, event)
		if lastErr == nil {
			return nil
		}

		log.Printf("[Retry] attempt %d/%d failed: %v", attempt, w.maxRetries, lastErr)
		if attempt == w.maxRetries {
			break
		}

		backoff := w.baseBackoff * time.Duration(1<<(attempt-1))
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}

	return lastErr
}
