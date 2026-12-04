package service

import (
	"context"
	"strings"

	"market/internal/model"
)

func (s *Service) CreateCustomer(ctx context.Context, customer *model.Customer) error {
	if strings.TrimSpace(customer.Name) == "" {
		return ErrInvalidCustomer
	}

	return s.customers.CreateCustomer(ctx, customer)
}
