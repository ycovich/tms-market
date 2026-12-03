package test

import (
	"context"

	"market/services/orders/internal/model"

	"github.com/jackc/pgx/v5"
)

type repositoryFake struct {
	created model.Order
}

func (f *repositoryFake) Create(_ context.Context, order *model.Order) error {
	order.ID = 10
	f.created = *order
	return nil
}

func (f *repositoryFake) ByID(context.Context, int64) (model.Order, error) {
	return f.created, nil
}

func (f *repositoryFake) ByKey(context.Context, string) (model.Order, error) {
	return model.Order{}, pgx.ErrNoRows
}

type customersFake struct{}

func (customersFake) Exists(context.Context, int64) error {
	return nil
}

type productsFake struct{}

func (productsFake) Sell(_ context.Context, productID int64, quantity int) (model.Line, error) {
	return model.Line{ProductID: productID, Quantity: quantity, Price: 500}, nil
}
