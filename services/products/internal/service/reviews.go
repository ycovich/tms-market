package service

import (
	"context"

	"market/services/products/internal/model"
)

func (s *Service) Reviews(ctx context.Context, productID int64, limit int, offset int64) ([]model.Review, int64, error) {
	if productID <= 0 || limit < 1 || limit > 100 || offset < 0 {
		return nil, 0, ErrInvalid
	}

	return s.reviews.ByProduct(ctx, productID, limit, offset)
}
