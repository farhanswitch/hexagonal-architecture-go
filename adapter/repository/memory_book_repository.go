package repository

import (
	"context"
	"sync"

	"hexagonal-books/domain"
	"hexagonal-books/port"
)

type memoryBookRepository struct {
	mu       sync.RWMutex
	data     map[uint16]domain.Book
	latestId uint16
}

func NewMemoryBookRepository() port.BookRepository {
	return &memoryBookRepository{data: make(map[uint16]domain.Book)}
}

func (r *memoryBookRepository) Save(ctx context.Context, b domain.Book) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.latestId
	r.latestId = id + 1
	b.Id = id
	r.data[b.Id] = b
	return nil
}

func (r *memoryBookRepository) FindByID(ctx context.Context, id uint16) (domain.Book, error) {
	r.mu.RLock()
	defer r.mu.Unlock()
	b, ok := r.data[id]
	if !ok {
		return domain.Book{}, domain.ErrBookNotFound
	}
	return b, nil
}
func (r *memoryBookRepository) FindAll(ctx context.Context) ([]domain.Book, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	listBook := make([]domain.Book, 0, len(r.data))
	for _, b := range r.data {
		listBook = append(listBook, b)
	}
	return listBook, nil
}
