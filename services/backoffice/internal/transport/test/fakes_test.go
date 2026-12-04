package test

import (
	"context"

	customersv1 "market/contracts/gen/customers/v1"
	ordersv1 "market/contracts/gen/orders/v1"
	productsv1 "market/contracts/gen/products/v1"
)

type customersStub struct {
	byIDErr error
}

func (customersStub) Create(context.Context, string) (*customersv1.Customer, error) {
	return nil, nil
}

func (stub customersStub) ByID(context.Context, int64) (*customersv1.Customer, error) {
	if stub.byIDErr != nil {
		return nil, stub.byIDErr
	}
	return &customersv1.Customer{Id: 7, Name: "Анна"}, nil
}

type productsStub struct {
	streamedReviews []*productsv1.Review
	streamErr       error
	streamedCount   *int
}

func (productsStub) Create(context.Context, string, int64, int32) (*productsv1.Product, error) {
	return nil, nil
}

func (productsStub) ByID(context.Context, int64) (*productsv1.Product, error) {
	return nil, nil
}

func (productsStub) AddReview(context.Context, *productsv1.AddReviewRequest) (*productsv1.Review, error) {
	return nil, nil
}

func (productsStub) Reviews(context.Context, int64, int32, int64) ([]*productsv1.Review, int64, error) {
	return nil, 0, nil
}

func (stub productsStub) StreamReviews(_ context.Context, _ int64, yield func(*productsv1.Review) error) error {
	for _, review := range stub.streamedReviews {
		if stub.streamedCount != nil {
			*stub.streamedCount = *stub.streamedCount + 1
		}
		if err := yield(review); err != nil {
			return err
		}
	}
	return stub.streamErr
}

type ordersStub struct{}

func (ordersStub) Create(context.Context, *ordersv1.CreateOrderRequest) (*ordersv1.Order, error) {
	return nil, nil
}

func (ordersStub) ByID(context.Context, int64) (*ordersv1.Order, error) {
	return nil, nil
}
