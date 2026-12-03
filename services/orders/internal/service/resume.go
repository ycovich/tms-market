package service

import (
	"context"
	"errors"

	"market/services/orders/internal/model"
)

func (s *Service) resume(ctx context.Context, order model.Order) (model.Order, error) {
	switch order.Status {
	case "created":
		return order, nil
	case "cancelled":
		return model.Order{}, ErrCancelled
	case "pending":
		if order.ReservationID == "" {
			if err := s.customers.Exists(ctx, order.CustomerID); err != nil {
				if errors.Is(err, model.ErrCustomerNotFound) {
					_ = s.repository.SetStatus(ctx, order.ID, "cancelled")
				}
				return model.Order{}, err
			}
			return s.reserveAndConfirm(ctx, order)
		}
		return s.confirm(ctx, order)
	default:
		return model.Order{}, ErrInProgress
	}
}
