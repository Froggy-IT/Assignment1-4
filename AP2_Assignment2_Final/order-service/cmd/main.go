package main

import (
	"log"
	"net"
	"os"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/client"
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/repository"
	transportGrpc "AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/transport/grpc"
	transportHttp "AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/transport/http"
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/usecase"

	pb "AP2_Assignment3/AP2_Assignment2_Generated/proto/v1"
)

func main() {
	repo := repository.NewOrderRepository()
	uc := usecase.NewOrderUseCase(repo)

	payClient, err := client.NewPaymentClient()
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		lis, err := net.Listen("tcp", ":50054")
		if err != nil {
			log.Fatal(err)
		}
		s := grpc.NewServer()
		streamHandler := transportGrpc.NewOrderStreamHandler(uc)
		pb.RegisterOrderTrackingServiceServer(s, streamHandler)
		reflection.Register(s)
		s.Serve(lis)
	}()

	r := gin.Default()
	h := transportHttp.NewOrderHandler(uc, payClient)

	r.POST("/orders", h.CreateOrder)
	r.GET("/orders/:id", h.GetOrder)

	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}
