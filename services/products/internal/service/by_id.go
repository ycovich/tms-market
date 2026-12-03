package service

import (
	"context"

	"market/services/products/internal/model"
)

func (s *Service) ByID(ctx context.Context, productID int64) (model.Product, error) {
	if productID <= 0 {
		return model.Product{}, ErrInvalid
	}
	if product, ok := s.cache.Get(ctx, productID); ok {
		return product, nil
	}

	product, err := s.products.ByID(ctx, productID)
	if err == nil {
		s.cache.Set(ctx, product)
	}

	return product, err
}
