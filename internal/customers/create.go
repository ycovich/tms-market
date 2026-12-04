package customers

import "context"

func (s *Service) Create(ctx context.Context, customer *Customer) error {
	if customer.Name == "" {
		return ErrInvalid
	}

	return s.repository.Create(ctx, customer)
}
