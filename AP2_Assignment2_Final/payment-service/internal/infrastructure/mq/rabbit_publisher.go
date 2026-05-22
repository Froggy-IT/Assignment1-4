package mq

import (
	"AP2_Assignment3/AP2_Assignment2_Final/models"
	"encoding/json"

	"github.com/streadway/amqp"
)

type RabbitPublisher struct {
	ch *amqp.Channel
}

func NewRabbitPublisher(conn *amqp.Connection) (*RabbitPublisher, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	_, err = ch.QueueDeclare("payment.completed", true, false, false, false, nil)
	return &RabbitPublisher{ch: ch}, err
}

func (r *RabbitPublisher) PublishPaymentCompleted(event models.PaymentCompletedEvent) error {
	body, _ := json.Marshal(event)
	return r.ch.Publish(
		"",
		"payment.completed",
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
		},
	)
}
