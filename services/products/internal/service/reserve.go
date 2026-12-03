package service

import (
	"context"

	"market/services/products/internal/model"

	"github.com/google/uuid"
)

func (s *Service) Reserve(
	ctx context.Context,
	key string,
	requested []model.ReservationLine,
) (model.Reservation, error) {
	if key == "" || len(requested) == 0 {
		return model.Reservation{}, ErrInvalid
	}
	if existing, err := s.products.ReservationByKey(ctx, key); err == nil {
		return existing, nil
	}
	for _, line := range requested {
		if line.ProductID <= 0 || line.Quantity <= 0 {
			return model.Reservation{}, ErrInvalid
		}
	}

	reservation := model.Reservation{
		ID:     uuid.NewString(),
		Key:    key,
		Status: "pending",
		Lines:  append([]model.ReservationLine(nil), requested...),
	}
	if err := s.products.Reserve(ctx, &reservation); err != nil {
		if existing, findErr := s.products.ReservationByKey(ctx, key); findErr == nil {
			return existing, nil
		}
		return model.Reservation{}, err
	}
	for _, line := range reservation.Lines {
		s.cache.Delete(ctx, line.ProductID)
	}

	return reservation, nil
}
