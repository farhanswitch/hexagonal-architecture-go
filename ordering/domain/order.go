package domain

import "hexagonal-books/shared/money"

// OrderItem is Ordering context's own view of a "product":
// just a price snapshot at order time. No title, photo, stock, etc.
// This is intentionally NOT catalog.domain.Product.
type OrderItem struct {
	ProductID    uint16
	Qty          int64
	PriceAtOrder money.Money
}

type Order struct {
	Id    uint16
	Items []OrderItem
}

func (o Order) Total() (money.Money, error) {
	if len(o.Items) == 0 {
		return money.Money{}, nil
	}
	total := o.Items[0].PriceAtOrder.Multiply(o.Items[0].Qty)
	for _, it := range o.Items[1:] {
		var err error
		total, err = total.Add(it.PriceAtOrder.Multiply(it.Qty))
		if err != nil {
			return money.Money{}, err
		}
	}
	return total, nil
}
