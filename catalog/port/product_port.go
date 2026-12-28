package port

import (
	"context"

	"hexagonal-books/catalog/domain"
	"hexagonal-books/shared/money"
)

type ProductRepository interface {
	Save(ctx context.Context, p domain.Product) (domain.Product, error)
	FindByID(ctx context.Context, id uint16) (domain.Product, error)
}

type ProductService interface {
	Create(ctx context.Context, title string, price money.Money) (domain.Product, error)
	Get(ctx context.Context, id uint16) (domain.Product, error)
}
