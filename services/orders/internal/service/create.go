package service

import (
	"context"

	"market/services/orders/internal/model"
)

func (s *Service) Create(
	ctx context.Context,
	customerID int64,
	key string,
	requested []model.Line,
) (model.Order, error) {
	if customerID <= 0 || key == "" || len(requested) == 0 {
		return model.Order{}, ErrInvalid
	}
	if existing, err := s.repository.ByKey(ctx, key); err == nil {
		return existing, nil
	}
	if err := s.customers.Exists(ctx, customerID); err != nil {
		return model.Order{}, err
	}

	reservation, err := s.products.Reserve(ctx, key, requested)
	if err != nil {
		return model.Order{}, err
	}
	order := model.Order{
		CustomerID:    customerID,
		Key:           key,
		ReservationID: reservation.ID,
		Status:        "pending",
		Lines:         reservation.Lines,
	}
	for _, line := range order.Lines {
		order.Total += line.Price * int64(line.Quantity)
	}
	if err = s.repository.Create(ctx, &order); err != nil {
		_ = s.products.Release(ctx, reservation.ID)
		return model.Order{}, err
	}
	if err = s.products.Confirm(ctx, reservation.ID); err != nil {
		_ = s.products.Release(ctx, reservation.ID)
		_ = s.repository.SetStatus(ctx, order.ID, "cancelled")
		return model.Order{}, err
	}
	if err = s.repository.SetStatus(ctx, order.ID, "created"); err != nil {
		return model.Order{}, err
	}
	order.Status = "created"
	return order, nil
}
