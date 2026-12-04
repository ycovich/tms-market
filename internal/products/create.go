package products

import "context"

func (s *Service) Create(ctx context.Context, product *Product) error {
	if product.Name == "" || product.Price <= 0 || product.Stock < 0 {
		return ErrInvalid
	}

	return s.repository.Create(ctx, product)
}
