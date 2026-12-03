package service

import (
	"context"

	"market/services/customers/internal/model"
)

func (s *Service) ByID(ctx context.Context, customerID int64) (model.Customer, error) {
	if customerID <= 0 {
		return model.Customer{}, ErrInvalid
	}

	return s.repository.ByID(ctx, customerID)
}
