package service

import (
	"context"
	"sort"
	"time"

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
	lines := append([]model.ReservationLine(nil), requested...)
	sort.Slice(lines, func(i, j int) bool { return lines[i].ProductID < lines[j].ProductID })
	for i, line := range lines {
		if line.ProductID <= 0 || line.Quantity <= 0 {
			return model.Reservation{}, ErrInvalid
		}
		if i > 0 && lines[i-1].ProductID == line.ProductID {
			return model.Reservation{}, ErrInvalid
		}
	}
	requestHash := reservationHash(lines)
	if existing, err := s.products.ReservationByKey(ctx, key); err == nil {
		return s.reuseReservation(ctx, existing, requestHash)
	}

	reservation := model.Reservation{
		ID:          uuid.NewString(),
		Key:         key,
		RequestHash: requestHash,
		ExpiresAt:   time.Now().UTC().Add(15 * time.Minute),
		Status:      "pending",
		Lines:       lines,
	}
	if err := s.products.Reserve(ctx, &reservation); err != nil {
		if existing, findErr := s.products.ReservationByKey(ctx, key); findErr == nil {
			return s.reuseReservation(ctx, existing, requestHash)
		}
		return model.Reservation{}, err
	}
	for _, line := range reservation.Lines {
		s.cache.Delete(ctx, line.ProductID)
	}

	return reservation, nil
}
