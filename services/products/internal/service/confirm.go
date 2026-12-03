package service

import "context"

func (s *Service) Confirm(ctx context.Context, reservationID string) error {
	if reservationID == "" {
		return ErrInvalid
	}
	return s.products.Confirm(ctx, reservationID)
}
