package service

import (
	"context"

	"market/services/products/internal/model"
)

func (s *Service) Reviews(ctx context.Context, productID int64) ([]model.Review, error) {
	if productID <= 0 {
		return nil, ErrInvalid
	}

	return s.reviews.ByProduct(ctx, productID)
}
