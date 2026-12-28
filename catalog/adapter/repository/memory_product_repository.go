package repository

import (
	"context"
	"errors"
	"sync"

	"hexagonal-books/catalog/domain"
	"hexagonal-books/catalog/port"
)

var ErrProductNotFound = errors.New("Product not found")

type memoryProductReposity struct {
	mu       sync.RWMutex
	data     map[uint16]domain.Product
	latestId uint16
}

func NewMemoryProductRepository() port.ProductRepository {
	return &memoryProductReposity{data: make(map[uint16]domain.Product)}
}

func (r *memoryProductReposity) Save(_ context.Context, p domain.Product) (domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.latestId
	p.Id = id
	r.data[id] = p
	r.latestId = id + 1
	return p, nil
}

func (r *memoryProductReposity) FindByID(_ context.Context, id uint16) (domain.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.data[id]
	if !ok {
		return domain.Product{}, ErrProductNotFound
	}
	return p, nil
}
