package transport

import (
	"context"
	"fmt"
	"time"

	pb "AP2_Assignment3/AP2_Assignment2_Generated/proto/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentHandler struct {
	pb.UnimplementedPaymentServiceServer
}

func NewPaymentHandler() *PaymentHandler {
	return &PaymentHandler{}
}

func (h *PaymentHandler) ProcessPayment(ctx context.Context, req *pb.PaymentRequest) (*pb.PaymentResponse, error) {

	if req.GetOrderId() == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}

	if req.GetAmount() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount must be greater than zero")
	}

	transactionID := fmt.Sprintf("tr-%d", time.Now().UnixNano())

	return &pb.PaymentResponse{
		TransactionId: transactionID,
		Status:        "SUCCESS",
		CreatedAt:     time.Now().Format(time.RFC3339),
	}, nil
}
