package port

import (
	"context"

	"hexagonal-books/domain"
)

// Outbound
type BookRepository interface {
	Save(ctx context.Context, b domain.Book) error
	FindByID(ctx context.Context, id uint16) (domain.Book, error)
	FindAll(ctx context.Context) ([]domain.Book, error)
}

// Inbound
type BookService interface {
	Register(ctx context.Context, count uint, title, author string) (domain.Book, error)
	GetBook(ctx context.Context, id uint16) (domain.Book, error)
	ListBooks(ctx context.Context) ([]domain.Book, error)
}
