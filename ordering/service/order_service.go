package service

import (
	"context"

	"hexagonal-books/ordering/domain"
	"hexagonal-books/ordering/port"
)

type orderService struct {
	product port.ProductLookup
	repo    port.OrderRepository
}

func NewOrderService(repo port.OrderRepository, product port.ProductLookup) port.OrderService {
	return &orderService{product, repo}
}

func (s *orderService) PlaceOrder(ctx context.Context, reqs []port.OrderItemRequest) (domain.Order, error) {
	items := make([]domain.OrderItem, 0, len(reqs))
	for _, r := range reqs {
		p, err := s.product.GetProduct(ctx, r.ProductID)
		if err != nil {
			return domain.Order{}, err
		}
		items = append(items, domain.OrderItem{
			ProductID:    p.Id,
			Qty:          r.Qty,
			PriceAtOrder: p.Price,
		})
	}

	o := domain.Order{
		Items: items,
	}
	return s.repo.Save(ctx, o)
}
