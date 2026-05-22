package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"AP2_Assignment3/AP2_Assignment2_Final/models"

	"github.com/streadway/amqp"
)

var processedEvents sync.Map

func main() {
	conn, err := amqp.Dial("amqp://guest:guest@rabbitmq:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	_, err = ch.QueueDeclare(
		"payment.completed",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	_ = ch.Qos(1, 0, false)
	msgs, err := ch.Consume(
		"payment.completed",
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for d := range msgs {
			var event models.PaymentCompletedEvent
			err := json.Unmarshal(d.Body, &event)
			if err != nil {
				log.Printf("Error unmarshalling: %s", err)
				d.Nack(false, false)
				continue
			}

			if _, loaded := processedEvents.LoadOrStore(event.EventID, true); loaded {
				log.Printf("[Idempotency] Duplicate: %s", event.EventID)
				d.Ack(false)
				continue
			}

			log.Printf("[Notification] Sent email to %s for Order #%s. Amount: %d",
				event.CustomerEmail, event.OrderID, event.Amount)

			d.Ack(false)
		}
	}()

	log.Println("Notification service started...")
	<-stop
}
