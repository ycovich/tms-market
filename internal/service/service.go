package service

import (
	"context"
	"errors"

	"market/internal/model"
)

var (
	ErrInvalidProduct  = errors.New("invalid product")
	ErrInvalidCustomer = errors.New("invalid customer")
)

type ProductRepository interface {
	CreateProduct(ctx context.Context, product *model.Product) error
	ProductByID(ctx context.Context, productID int64) (model.Product, error)
}

type CustomerRepository interface {
	CreateCustomer(ctx context.Context, customer *model.Customer) error
}

type Service struct {
	products  ProductRepository
	customers CustomerRepository
}

func New(products ProductRepository, customers CustomerRepository) *Service {
	return &Service{products: products, customers: customers}
}
