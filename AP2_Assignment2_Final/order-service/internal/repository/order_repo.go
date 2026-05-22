package repository

import (
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/domain"
	"errors"
	"sync"
	"time"
)

type OrderRepository struct {
	mu     sync.RWMutex
	orders map[string]domain.Order
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		orders: make(map[string]domain.Order),
	}
}

func (r *OrderRepository) Create(customerID, itemName string, amount int64) (domain.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := time.Now().Format("20060102150405")
	order := domain.Order{
		ID:         id,
		CustomerID: customerID,
		ItemName:   itemName,
		Amount:     amount,
		Status:     "PENDING",
		UpdatedAt:  time.Now(),
	}
	r.orders[id] = order
	return order, nil
}

func (r *OrderRepository) GetByID(id string) (domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, ok := r.orders[id]
	if !ok {
		return domain.Order{}, errors.New("order not found")
	}
	return order, nil
}

func (r *OrderRepository) UpdateStatus(id string, status string) (domain.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	order, ok := r.orders[id]
	if !ok {
		return domain.Order{}, errors.New("order not found")
	}
	order.Status = status
	order.UpdatedAt = time.Now()
	r.orders[id] = order
	return order, nil
}
