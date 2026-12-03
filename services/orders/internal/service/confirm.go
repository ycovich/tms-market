package service

import (
	"context"
	"errors"
	"fmt"

	"market/services/orders/internal/model"
)

func (s *Service) confirm(ctx context.Context, order model.Order) (model.Order, error) {
	err := s.products.Confirm(ctx, order.ReservationID)
	if errors.Is(err, model.ErrReservationExpired) {
		reservation, reserveErr := s.products.Reserve(ctx, order.Key, order.Lines)
		if reserveErr != nil {
			return model.Order{}, reserveErr
		}
		if applyErr := applyReservation(&order, reservation); applyErr != nil {
			return model.Order{}, applyErr
		}
		if attachErr := s.repository.AttachReservation(ctx, &order); attachErr != nil {
			return model.Order{}, fmt.Errorf("%w: %v", ErrInProgress, attachErr)
		}
		err = s.products.Confirm(ctx, order.ReservationID)
	}
	if err != nil {
		return model.Order{}, fmt.Errorf("%w: %v", ErrInProgress, err)
	}
	if err = s.repository.SetStatus(ctx, order.ID, "created"); err != nil {
		return model.Order{}, err
	}
	order.Status = "created"
	return order, nil
}
