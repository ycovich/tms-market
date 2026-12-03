package service

import "context"

func (s *Service) ReleaseExpired(ctx context.Context) error {
	reservationIDs, err := s.products.ExpiredReservations(ctx)
	if err != nil {
		return err
	}
	for _, reservationID := range reservationIDs {
		productIDs, releaseErr := s.products.ReleaseExpired(ctx, reservationID)
		if releaseErr != nil {
			return releaseErr
		}
		for _, productID := range productIDs {
			s.cache.Delete(ctx, productID)
		}
	}
	return nil
}
