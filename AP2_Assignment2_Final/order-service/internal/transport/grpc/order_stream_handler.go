package grpc

import (
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/domain"
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/usecase"
	"time"

	pb "AP2_Assignment3/AP2_Assignment2_Generated/proto/v1"
)

type OrderStreamHandler struct {
	pb.UnimplementedOrderTrackingServiceServer
	uc *usecase.OrderUseCase
}

func NewOrderStreamHandler(uc *usecase.OrderUseCase) *OrderStreamHandler {
	return &OrderStreamHandler{uc: uc}
}

func (h *OrderStreamHandler) SubscribeToOrderUpdates(req *pb.OrderRequest, stream pb.OrderTrackingService_SubscribeToOrderUpdatesServer) error {
	updateChan := make(chan domain.Order)
	h.uc.RegisterWatcher(req.OrderId, updateChan)
	defer h.uc.UnregisterWatcher(req.OrderId, updateChan)

	for {
		select {
		case order := <-updateChan:
			err := stream.Send(&pb.OrderStatusUpdate{
				OrderId:   order.ID,
				Status:    order.Status,
				UpdatedAt: time.Now().Format(time.RFC3339),
			})
			if err != nil {
				return err
			}
		case <-stream.Context().Done():
			return nil
		}
	}
}
