package test

import (
	"context"

	"market/services/orders/internal/model"
)

type ordersStub struct {
	order model.Order
	err   error
}

func (stub ordersStub) Create(context.Context, int64, string, []model.Line) (model.Order, error) {
	return stub.order, stub.err
}

func (stub ordersStub) ByID(context.Context, int64) (model.Order, error) {
	return stub.order, stub.err
}
