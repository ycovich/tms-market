package service

import (
	"context"

	"market/services/products/internal/model"
)

func (s *Service) Sell(ctx context.Context, productID int64, quantity int) (model.Sale, error) {
	if productID <= 0 || quantity <= 0 {
		return model.Sale{}, ErrInvalid
	}

	sale, err := s.products.Sell(ctx, productID, quantity)
	if err == nil {
		s.cache.Delete(ctx, productID)
	}

	return sale, err
}
