package port

import (
	"context"

	"hexagonal-books/ordering/domain"
	"hexagonal-books/shared/money"
)

type OrderRepository interface {
	Save(ctx context.Context, o domain.Order) (domain.Order, error)
}

type OrderService interface {
	PlaceOrder(ctx context.Context, items []OrderItemRequest) (domain.Order, error)
}

type OrderItemRequest struct {
	ProductID uint16
	Qty       int64
}

// ProductInfo is what Ordering needs from "product" — its own shape,
// not Catalog's. This is the Anti-Corruption Layer's output type.
type ProductInfo struct {
	Id    uint16
	Price money.Money
}

// ProductLookup is an outbound port Ordering defines, phrased in
// Ordering's own language. Catalog context never sees this type;
// an adapter on Ordering's side implements it.
type ProductLookup interface {
	GetProduct(ctx context.Context, id uint16) (ProductInfo, error)
}
