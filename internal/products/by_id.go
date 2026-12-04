package products

import "context"

func (s *Service) ByID(ctx context.Context, productID int64) (Product, error) {
	return s.repository.ByID(ctx, productID)
}
