package client

import (
	"context"
	"os"

	pb "AP2_Assignment3/AP2_Assignment2_Generated/proto/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type PaymentClient struct {
	client pb.PaymentServiceClient
}

func NewPaymentClient() (*PaymentClient, error) {
	addr := os.Getenv("PAYMENT_SERVICE_ADDR")
	if addr == "" {
		addr = "localhost:50051"
	}

	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &PaymentClient{
		client: pb.NewPaymentServiceClient(conn),
	}, nil
}

func (c *PaymentClient) Pay(ctx context.Context, orderID string, amount int64) (*pb.PaymentResponse, error) {
	return c.client.ProcessPayment(ctx, &pb.PaymentRequest{
		OrderId: orderID,
		Amount:  float64(amount),
	})
}
