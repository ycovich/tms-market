package test

import (
	"context"
	"errors"

	"market/services/products/internal/model"
)

type productsFake struct {
	product model.Product
	sold    bool
}

func (f *productsFake) Create(_ context.Context, product *model.Product) error {
	product.ID = 1
	f.product = *product
	return nil
}

func (f *productsFake) ByID(context.Context, int64) (model.Product, error) {
	return f.product, nil
}

func (f *productsFake) Sell(_ context.Context, productID int64, quantity int) (model.Sale, error) {
	f.sold = true
	return model.Sale{ProductID: productID, Quantity: quantity, Price: 500, StockAfter: 2}, nil
}

func (f *productsFake) Reserve(context.Context, *model.Reservation) error {
	return nil
}

func (f *productsFake) ReservationByKey(context.Context, string) (model.Reservation, error) {
	return model.Reservation{}, errors.New("not found")
}

func (f *productsFake) Confirm(context.Context, string) error {
	return nil
}

func (f *productsFake) Release(context.Context, string) ([]int64, error) {
	return nil, nil
}

type reviewsFake struct{}

func (reviewsFake) Create(context.Context, model.Review) error {
	return nil
}

func (reviewsFake) ByProduct(context.Context, int64) ([]model.Review, error) {
	return nil, nil
}

type cacheFake struct {
	deleted bool
}

func (cacheFake) Get(context.Context, int64) (model.Product, bool) {
	return model.Product{}, false
}

func (cacheFake) Set(context.Context, model.Product) {}

func (f *cacheFake) Delete(context.Context, int64) {
	f.deleted = true
}
