package service

import (
	"context"
	"time"

	"market/services/products/internal/model"
)

func (s *Service) reuseReservation(ctx context.Context, existing model.Reservation, requestHash string) (model.Reservation, error) {
	if existing.RequestHash != requestHash {
		return model.Reservation{}, ErrConflict
	}
	if existing.Status == "confirmed" {
		return existing, nil
	}
	if existing.Status == "pending" && time.Now().UTC().Before(existing.ExpiresAt) {
		return existing, nil
	}
	if existing.Status == "pending" {
		if err := s.Release(ctx, existing.ID); err != nil {
			return model.Reservation{}, err
		}
		existing.Status = "released"
	}
	if existing.Status != "released" {
		return model.Reservation{}, ErrInvalid
	}

	existing.ExpiresAt = time.Now().UTC().Add(15 * time.Minute)
	if err := s.products.Reopen(ctx, &existing); err != nil {
		return model.Reservation{}, err
	}
	existing.Status = "pending"
	for _, line := range existing.Lines {
		s.cache.Delete(ctx, line.ProductID)
	}
	return existing, nil
}
