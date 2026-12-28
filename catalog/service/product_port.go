package service

import (
	"context"

	"hexagonal-books/catalog/domain"
	"hexagonal-books/catalog/port"
	"hexagonal-books/shared/money"
)

type productService struct {
	repo port.ProductRepository
}

func NewProductService(repo port.ProductRepository) port.ProductService {
	return &productService{repo}
}

func (s *productService) Create(ctx context.Context, title string, price money.Money) (domain.Product, error) {
	p := domain.Product{
		Id:    0,
		Title: title,
		Price: price,
	}
	p, err := s.repo.Save(ctx, p)
	if err != nil {
		return domain.Product{}, err
	}
	return p, nil
}

func (s *productService) Get(ctx context.Context, id uint16) (domain.Product, error) {
	return s.repo.FindByID(ctx, id)
}
