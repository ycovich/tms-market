package service

import (
	"context"
	"errors"

	"market/internal/model"
)

var ErrInvalidProduct = errors.New("invalid product")

type ProductRepository interface {
	CreateProduct(ctx context.Context, product *model.Product) error
	ProductByID(ctx context.Context, productID int64) (model.Product, error)
}

type Service struct {
	products ProductRepository
}

func New(products ProductRepository) *Service {
	return &Service{products: products}
}
