package main

import (
	"context"
	"log"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/client"
	orderCache "AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/infrastructure/cache"
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/infrastructure/ratelimiter"
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/repository"
	transportGrpc "AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/transport/grpc"
	transportHttp "AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/transport/http"
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/usecase"

	pb "AP2_Assignment3/AP2_Assignment2_Generated/proto/v1"
)

func main() {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     env("REDIS_ADDR", "localhost:6379"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       envInt("REDIS_DB", 0),
	})
	redisAvailable := true
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		redisAvailable = false
		log.Printf("redis is unavailable, cache and rate limiter disabled: %v", err)
	}

	repo := repository.NewOrderRepository()
	cacheTTL := time.Duration(envInt("ORDER_CACHE_TTL_SECONDS", 300)) * time.Second
	var cacheAdapter usecase.OrderCache
	if redisAvailable {
		cacheAdapter = orderCache.NewRedisOrderCache(redisClient)
	}
	uc := usecase.NewOrderUseCase(repo, cacheAdapter, cacheTTL)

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
	if redisAvailable {
		r.Use(ratelimiter.NewRedisRateLimiter(
			redisClient,
			int64(envInt("RATE_LIMIT_REQUESTS", 10)),
			time.Duration(envInt("RATE_LIMIT_WINDOW_SECONDS", 60))*time.Second,
		).Middleware())
	}

	h := transportHttp.NewOrderHandler(uc, payClient)

	r.POST("/orders", h.CreateOrder)
	r.GET("/orders/:id", h.GetOrder)

	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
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
