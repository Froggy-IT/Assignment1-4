package usecase

import (
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/domain"
	"AP2_Assignment3/AP2_Assignment2_Final/order-service/internal/repository"
	"sync"
)

type OrderUseCase struct {
	Repo     *repository.OrderRepository
	mu       sync.RWMutex
	watchers map[string][]chan domain.Order
}

func NewOrderUseCase(repo *repository.OrderRepository) *OrderUseCase {
	return &OrderUseCase{
		Repo:     repo,
		watchers: make(map[string][]chan domain.Order),
	}
}

func (uc *OrderUseCase) CreateOrder(customerID, itemName string, amount int64) (domain.Order, error) {
	return uc.Repo.Create(customerID, itemName, amount)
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
