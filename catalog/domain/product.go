package domain

import "hexagonal-books/shared/money"

// Product is Catalog context's own model.
// Here "Product" means: display info for the storefront.
type Product struct {
	Id    uint16
	Title string
	Price money.Money
}
