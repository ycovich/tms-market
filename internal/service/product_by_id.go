package service

import (
	"context"

	"market/internal/model"
)

func (s *Service) ProductByID(ctx context.Context, productID int64) (model.Product, error) {
	if productID <= 0 {
		return model.Product{}, ErrInvalidProduct
	}

	return s.products.ProductByID(ctx, productID)
}
