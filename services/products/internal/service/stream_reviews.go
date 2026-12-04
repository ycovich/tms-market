package service

import (
	"context"

	"market/services/products/internal/model"
)

func (s *Service) StreamReviews(ctx context.Context, productID int64, yield func(model.Review) error) error {
	if productID <= 0 || yield == nil {
		return ErrInvalid
	}

	return s.reviews.StreamByProduct(ctx, productID, yield)
}
