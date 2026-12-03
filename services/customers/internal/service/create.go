package service

import (
	"context"
	"strings"

	"market/services/customers/internal/model"
)

func (s *Service) Create(ctx context.Context, name string) (model.Customer, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.Customer{}, ErrInvalid
	}

	customer := model.Customer{Name: name}
	if err := s.repository.Create(ctx, &customer); err != nil {
		return model.Customer{}, err
	}

	return customer, nil
}
