package usecase

import (
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/domain"
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/repository"
	"context"
	"log"
	"sync"
	"time"
)

type OrderCache interface {
	Get(ctx context.Context, id string) (domain.Order, bool, error)
	Set(ctx context.Context, order domain.Order, ttl time.Duration) error
	Delete(ctx context.Context, id string) error
}

type OrderUseCase struct {
	Repo     *repository.OrderRepository
	Cache    OrderCache
	CacheTTL time.Duration
	mu       sync.RWMutex
	watchers map[string][]chan domain.Order
}

func NewOrderUseCase(repo *repository.OrderRepository, cache OrderCache, cacheTTL time.Duration) *OrderUseCase {
	return &OrderUseCase{
		Repo:     repo,
		Cache:    cache,
		CacheTTL: cacheTTL,
		watchers: make(map[string][]chan domain.Order),
	}
}

func (uc *OrderUseCase) CreateOrder(customerID, itemName string, amount int64) (domain.Order, error) {
	return uc.Repo.Create(customerID, itemName, amount)
}

func (uc *OrderUseCase) GetOrder(ctx context.Context, id string) (domain.Order, error) {
	if uc.Cache != nil {
		order, found, err := uc.Cache.Get(ctx, id)
		if err != nil {
			log.Printf("[OrderCache] read failed for %s: %v", id, err)
		}
		if found {
			log.Printf("[OrderCache] hit for %s", id)
			return order, nil
		}
		log.Printf("[OrderCache] miss for %s", id)
	}

	order, err := uc.Repo.GetByID(id)
	if err != nil {
		return domain.Order{}, err
	}

	if uc.Cache != nil {
		if err := uc.Cache.Set(ctx, order, uc.CacheTTL); err != nil {
			log.Printf("[OrderCache] write failed for %s: %v", id, err)
		}
	}

	return order, nil
}

func (uc *OrderUseCase) RegisterWatcher(orderID string, ch chan domain.Order) {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	uc.watchers[orderID] = append(uc.watchers[orderID], ch)
}

func (uc *OrderUseCase) UnregisterWatcher(orderID string, ch chan domain.Order) {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	chans := uc.watchers[orderID]
	for i, c := range chans {
		if c == ch {
			uc.watchers[orderID] = append(chans[:i], chans[i+1:]...)
			break
		}
	}
}

func (uc *OrderUseCase) UpdateAndNotify(orderID string, status string) {
	order, err := uc.Repo.UpdateStatus(orderID, status)
	if err != nil {
		return
	}

	if uc.Cache != nil {
		if err := uc.Cache.Delete(context.Background(), orderID); err != nil {
			log.Printf("[OrderCache] invalidation failed for %s: %v", orderID, err)
		}
	}

	uc.mu.RLock()
	defer uc.mu.RUnlock()
	if chans, ok := uc.watchers[orderID]; ok {
		for _, ch := range chans {
			select {
			case ch <- order:
			default:
			}
		}
	}
}
