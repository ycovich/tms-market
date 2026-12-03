package service

import (
	"context"

	"market/services/orders/internal/model"
)

func (s *Service) ByID(ctx context.Context, orderID int64) (model.Order, error) {
	if orderID <= 0 {
		return model.Order{}, ErrInvalid
	}

	return s.repository.ByID(ctx, orderID)
}
