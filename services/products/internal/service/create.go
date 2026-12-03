package service

import (
	"context"
	"strings"

	"market/services/products/internal/model"
)

func (s *Service) Create(ctx context.Context, name string, price int64, stock int) (model.Product, error) {
	name = strings.TrimSpace(name)
	if name == "" || price <= 0 || stock < 0 {
		return model.Product{}, ErrInvalid
	}

	product := model.Product{Name: name, Price: price, Stock: stock}
	if err := s.products.Create(ctx, &product); err != nil {
		return model.Product{}, err
	}

	return product, nil
}
