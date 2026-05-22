package main

import (
	"AP2_Assignment3/AP2_Assignment2_Final/payment-service/internal/infrastructure/mq"
	"AP2_Assignment3/AP2_Assignment2_Final/payment-service/internal/repository"
	"AP2_Assignment3/AP2_Assignment2_Final/payment-service/internal/transport"
	"AP2_Assignment3/AP2_Assignment2_Final/payment-service/internal/usecase"
	"log"
	"net"
	"os"

	pb "AP2_Assignment3/AP2_Assignment2_Generated/proto/v1"

	"github.com/streadway/amqp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@rabbitmq:5672/"
	}

	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("failed to connect to rabbitmq: %v", err)
	}
	defer conn.Close()

	repo := repository.NewPaymentRepository()

	publisher, err := mq.NewRabbitPublisher(conn)
	if err != nil {
		log.Fatalf("failed to create publisher: %v", err)
	}

	paymentUC := &usecase.PaymentUseCase{
		Repo:      repo,
		Publisher: publisher,
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterPaymentServiceServer(s, transport.NewPaymentGRPCHandler(paymentUC))
	reflection.Register(s)

	log.Println("Payment gRPC Server on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
