package service

import (
	"context"

	"hexagonal-books/domain"
	"hexagonal-books/port"
)

type bookService struct {
	repo port.BookRepository
}

func NewBookService(repo port.BookRepository) port.BookService {
	return &bookService{repo: repo}
}

func (s *bookService) Register(ctx context.Context, count uint, title, author string) (domain.Book, error) {

	b := domain.Book{
		Title:  title,
		Author: author,
		Count:  count,
		Id:     0,
	}
	if err := b.Validate(); err != nil {
		return domain.Book{}, err
	}
	if err := s.repo.Save(ctx, b); err != nil {
		return domain.Book{}, err
	}
	return b, nil
}

func (s *bookService) GetBook(ctx context.Context, id uint16) (domain.Book, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *bookService) ListBooks(ctx context.Context) ([]domain.Book, error) {
	return s.repo.FindAll(ctx)
}
