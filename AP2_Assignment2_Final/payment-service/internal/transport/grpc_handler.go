package transport

import (
	"context"
	"log"
	"time"

	"AP2_Assignment3/AP2_Assignment2_Final/payment-service/internal/usecase"
	pb "AP2_Assignment3/AP2_Assignment2_Generated/proto/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentGRPCHandler struct {
	pb.UnimplementedPaymentServiceServer
	uc *usecase.PaymentUseCase
}

func NewPaymentGRPCHandler(uc *usecase.PaymentUseCase) *PaymentGRPCHandler {
	return &PaymentGRPCHandler{uc: uc}
}

func (h *PaymentGRPCHandler) ProcessPayment(ctx context.Context, req *pb.PaymentRequest) (*pb.PaymentResponse, error) {
	log.Printf("gRPC: Processing payment for Order: %s", req.GetOrderId())

	payment, err := h.uc.Authorize(req.GetOrderId(), int64(req.GetAmount()))
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &pb.PaymentResponse{
		TransactionId: payment.ID,
		Status:        payment.Status,
		CreatedAt:     time.Now().Format(time.RFC3339),
	}, nil
}
