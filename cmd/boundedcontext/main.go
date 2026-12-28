package main

import (
	"context"
	"fmt"
	"log"

	catalogRepo "hexagonal-books/catalog/adapter/repository"
	"hexagonal-books/catalog/domain"
	catalogService "hexagonal-books/catalog/service"

	orderingCatalogClient "hexagonal-books/ordering/adapter/catalogclient"
	orderingRepo "hexagonal-books/ordering/adapter/repository"
	"hexagonal-books/ordering/port"
	orderingService "hexagonal-books/ordering/service"

	"hexagonal-books/shared/money"
)

func main() {
	ctx := context.Background()

	// --- Catalog context: fully independent, own domain/port/service/adapter ---
	catalogRepository := catalogRepo.NewMemoryProductRepository()
	catalogSvc := catalogService.NewProductService(catalogRepository)

	listProduct := make([]domain.Product, 0, 2)
	product, err := catalogSvc.Create(ctx, "The Dragon Republic", money.New(250_000, "IDR")) // IDR has no minor unit in practice
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("[catalog] created product: %+v\n", product)
	listProduct = append(listProduct, product)
	product, err = catalogSvc.Create(ctx, "The Poppy War", money.New(275_000, "IDR")) // IDR has no minor unit in practice
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("[catalog] created product: %+v\n", product)
	listProduct = append(listProduct, product)
	// --- Ordering context: own domain/port/service/adapter ---
	// It never imports catalog/domain. The only bridge is the
	// Anti-Corruption Layer adapter below, which speaks Ordering's
	// port.ProductLookup language.
	orderRepository := orderingRepo.NewMemoryOrderRepository()
	productLookup := orderingCatalogClient.New(catalogSvc) // ACL adapter
	orderSvc := orderingService.NewOrderService(orderRepository, productLookup)

	listOrder := make([]port.OrderItemRequest, 0, len(listProduct))
	for _, p := range listProduct {
		listOrder = append(listOrder, port.OrderItemRequest{
			ProductID: p.Id,
			Qty:       2,
		})
	}
	order, err := orderSvc.PlaceOrder(ctx, listOrder)
	if err != nil {
		log.Fatal(err)
	}
	total, err := order.Total()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("[ordering] placed order: %+v total=%s\n", order, total)
}
