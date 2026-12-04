package test

import (
	"context"

	"market/internal/model"
	marketservice "market/internal/service"

	"github.com/jackc/pgx/v5"
)

type productRepositoryFake struct{}

func (productRepositoryFake) CreateProduct(context.Context, *model.Product) error {
	return nil
}

func (productRepositoryFake) ProductByID(context.Context, int64) (model.Product, error) {
	return model.Product{}, nil
}

func (productRepositoryFake) SellProduct(context.Context, pgx.Tx, int64, int) (int64, error) {
	return 0, nil
}

type customerRepositoryFake struct{}

func (customerRepositoryFake) CreateCustomer(context.Context, *model.Customer) error {
	return nil
}

func (customerRepositoryFake) CustomerExists(context.Context, pgx.Tx, int64) error {
	return nil
}

type orderRepositoryFake struct{}

func (orderRepositoryFake) CreateOrder(context.Context, pgx.Tx, *model.Order) error {
	return nil
}

func newTestService() *marketservice.Service {
	return marketservice.New(nil, productRepositoryFake{}, customerRepositoryFake{}, orderRepositoryFake{})
}
