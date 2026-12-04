package service

import (
	"context"
	"strings"

	"market/internal/model"
)

func (s *Service) CreateProduct(ctx context.Context, product *model.Product) error {
	if strings.TrimSpace(product.Name) == "" || product.Price <= 0 || product.Stock < 0 {
		return ErrInvalidProduct
	}

	return s.products.CreateProduct(ctx, product)
}
