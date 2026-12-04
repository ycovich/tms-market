package test

import (
	"context"

	productsv1 "market/contracts/gen/products/v1"
	"market/services/products/internal/model"

	googlegrpc "google.golang.org/grpc"
)

type productsStub struct {
	reviews []model.Review
}

func (productsStub) Create(context.Context, string, int64, int) (model.Product, error) {
	return model.Product{}, nil
}

func (productsStub) ByID(context.Context, int64) (model.Product, error) {
	return model.Product{}, nil
}

func (productsStub) Sell(context.Context, int64, int) (model.Sale, error) {
	return model.Sale{}, nil
}

func (productsStub) AddReview(context.Context, int64, string, int, string) (model.Review, error) {
	return model.Review{}, nil
}

func (productsStub) Reviews(context.Context, int64, int, int64) ([]model.Review, int64, error) {
	return nil, 0, nil
}

func (stub productsStub) StreamReviews(_ context.Context, _ int64, yield func(model.Review) error) error {
	for _, review := range stub.reviews {
		if err := yield(review); err != nil {
			return err
		}
	}
	return nil
}

func (productsStub) Reserve(context.Context, string, []model.ReservationLine) (model.Reservation, error) {
	return model.Reservation{}, nil
}

func (productsStub) Confirm(context.Context, string) error {
	return nil
}

func (productsStub) Release(context.Context, string) error {
	return nil
}

type reviewStream struct {
	googlegrpc.ServerStreamingServer[productsv1.Review]
	ctx     context.Context
	reviews []*productsv1.Review
}

func (stream *reviewStream) Context() context.Context {
	return stream.ctx
}

func (stream *reviewStream) Send(review *productsv1.Review) error {
	stream.reviews = append(stream.reviews, review)
	return nil
}
