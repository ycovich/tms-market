package test

import (
	"context"

	"market/internal/model"
)

type productRepositoryFake struct{}

func (productRepositoryFake) CreateProduct(context.Context, *model.Product) error {
	return nil
}

func (productRepositoryFake) ProductByID(context.Context, int64) (model.Product, error) {
	return model.Product{}, nil
}
