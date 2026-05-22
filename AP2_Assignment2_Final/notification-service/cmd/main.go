package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"AP2_Assignment3/AP2_Assignment2_Final/notification-service/internal/idempotency"
	"AP2_Assignment3/AP2_Assignment2_Final/notification-service/internal/provider"
	"AP2_Assignment3/AP2_Assignment2_Final/notification-service/internal/worker"

	"github.com/redis/go-redis/v9"
	"github.com/streadway/amqp"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	redisClient := redis.NewClient(&redis.Options{
		Addr:     env("REDIS_ADDR", "localhost:6379"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       envInt("REDIS_DB", 0),
	})
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}

	conn, err := amqp.Dial(env("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/"))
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

	sender := buildSender()
	store := idempotency.NewRedisStore(
		redisClient,
		time.Duration(envInt("NOTIFICATION_IDEMPOTENCY_TTL_HOURS", 24))*time.Hour,
		time.Duration(envInt("NOTIFICATION_LOCK_TTL_SECONDS", 120))*time.Second,
	)
	notificationWorker := worker.NewNotificationWorker(
		sender,
		store,
		envInt("NOTIFICATION_MAX_RETRIES", 3),
		time.Duration(envInt("NOTIFICATION_BACKOFF_SECONDS", 2))*time.Second,
	)

	go func() {
		for d := range msgs {
			notificationWorker.Handle(ctx, d)
		}
	}()

	log.Println("Notification worker started...")
	<-ctx.Done()
	log.Println("Notification worker stopped")
}

func buildSender() provider.EmailSender {
	mode := strings.ToUpper(env("PROVIDER_MODE", "SIMULATED"))
	if mode == "REAL" {
		return provider.NewSMTPSender(
			env("SMTP_HOST", "localhost"),
			env("SMTP_PORT", "1025"),
			os.Getenv("SMTP_USERNAME"),
			os.Getenv("SMTP_PASSWORD"),
			env("SMTP_FROM", "noreply@example.com"),
		)
	}

	return provider.NewMockEmailSender(
		time.Duration(envInt("MOCK_PROVIDER_LATENCY_MS", 500))*time.Millisecond,
		envInt("MOCK_PROVIDER_FAILURE_RATE", 30),
	)
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
