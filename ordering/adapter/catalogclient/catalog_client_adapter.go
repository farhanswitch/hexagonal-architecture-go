package catalogclient

import (
	"context"

	catalogPort "hexagonal-books/catalog/port"
	orderingPort "hexagonal-books/ordering/port"
)

// catalogClientAdapter is the Anti-Corruption Layer.
// It implements Ordering's port.ProductLookup by calling into Catalog
// context and translating catalog.domain.Product -> ordering port.ProductInfo.
// If Catalog changes its model, only this file needs to change —
// Ordering's domain/service never see catalog.domain.Product directly.
type catalogClientAdapter struct {
	catalog catalogPort.ProductService
}

func New(catalog catalogPort.ProductService) orderingPort.ProductLookup {
	return &catalogClientAdapter{catalog: catalog}
}

func (c *catalogClientAdapter) GetProduct(ctx context.Context, id uint16) (orderingPort.ProductInfo, error) {
	p, err := c.catalog.Get(ctx, id)
	if err != nil {
		return orderingPort.ProductInfo{}, err
	}
	// translation step: drop fields Ordering doesn't care about (Title)
	return orderingPort.ProductInfo{
		Id:    p.Id,
		Price: p.Price,
	}, nil
}
