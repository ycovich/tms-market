package test

import (
	"context"
	"errors"

	"market/services/products/internal/model"
)

type productsFake struct {
	product     model.Product
	sold        bool
	reservation *model.Reservation
	expired     []string
	released    []string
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

func (f *productsFake) Reserve(_ context.Context, reservation *model.Reservation) error {
	for index := range reservation.Lines {
		reservation.Lines[index].Price = 500
	}
	f.reservation = reservation
	return nil
}

func (f *productsFake) ReservationByKey(context.Context, string) (model.Reservation, error) {
	if f.reservation == nil {
		return model.Reservation{}, errors.New("not found")
	}
	return *f.reservation, nil
}

func (f *productsFake) Confirm(context.Context, string) error {
	return nil
}

func (f *productsFake) Release(_ context.Context, reservationID string) ([]int64, error) {
	f.released = append(f.released, reservationID)
	return []int64{1}, nil
}

func (f *productsFake) ReleaseExpired(_ context.Context, reservationID string) ([]int64, error) {
	f.released = append(f.released, reservationID)
	return []int64{1}, nil
}

func (f *productsFake) ExpiredReservations(context.Context) ([]string, error) {
	return f.expired, nil
}

func (f *productsFake) Reopen(_ context.Context, reservation *model.Reservation) error {
	f.reservation = reservation
	return nil
}

type reviewsFake struct {
	reviews []model.Review
}

func (reviewsFake) Create(context.Context, model.Review) error {
	return nil
}

func (reviewsFake) ByProduct(context.Context, int64, int, int64) ([]model.Review, int64, error) {
	return nil, 0, nil
}

func (f reviewsFake) StreamByProduct(_ context.Context, _ int64, yield func(model.Review) error) error {
	for _, review := range f.reviews {
		if err := yield(review); err != nil {
			return err
		}
	}
	return nil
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
