package service

import "context"

func (s *Service) Release(ctx context.Context, reservationID string) error {
	if reservationID == "" {
		return ErrInvalid
	}
	productIDs, err := s.products.Release(ctx, reservationID)
	if err != nil {
		return err
	}
	for _, productID := range productIDs {
		s.cache.Delete(ctx, productID)
	}
	return nil
}
