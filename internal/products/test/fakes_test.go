package test

import (
	"context"

	"market/internal/products"

	"github.com/jackc/pgx/v5"
)

type productRepositoryFake struct{}

func (productRepositoryFake) Create(context.Context, *products.Product) error {
	return nil
}

func (productRepositoryFake) ByID(context.Context, int64) (products.Product, error) {
	return products.Product{}, nil
}

func (productRepositoryFake) Sell(context.Context, pgx.Tx, int64, int) (int64, int, error) {
	return 0, 0, nil
}
