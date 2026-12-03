package service

import (
	"context"
	"errors"
	"fmt"

	"market/services/orders/internal/model"
)

func (s *Service) reserveAndConfirm(ctx context.Context, order model.Order) (model.Order, error) {
	reservation, err := s.products.Reserve(ctx, order.Key, order.Lines)
	if err != nil {
		if errors.Is(err, model.ErrInsufficientStock) {
			_ = s.repository.SetStatus(ctx, order.ID, "cancelled")
		}
		return model.Order{}, err
	}

	if err = applyReservation(&order, reservation); err != nil {
		return model.Order{}, err
	}
	if err = s.repository.AttachReservation(ctx, &order); err != nil {
		return model.Order{}, fmt.Errorf("%w: %v", ErrInProgress, err)
	}
	return s.confirm(ctx, order)
}
