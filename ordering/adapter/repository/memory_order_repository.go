package repository

import (
	"context"
	"sync"

	"hexagonal-books/ordering/domain"
	"hexagonal-books/ordering/port"
)

type memoryOrderRepository struct {
	mu       sync.RWMutex
	data     map[uint16]domain.Order
	latestId uint16
}

func NewMemoryOrderRepository() port.OrderRepository {
	return &memoryOrderRepository{data: make(map[uint16]domain.Order)}
}

func (r *memoryOrderRepository) Save(_ context.Context, o domain.Order) (domain.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.latestId
	o.Id = id
	r.data[id] = o
	r.latestId = id + 1
	return o, nil
}
