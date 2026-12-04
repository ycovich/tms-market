package client

import (
	"context"
	"errors"
	"google.golang.org/grpc"
	"io"
	productsv1 "market/contracts/gen/products/v1"
)

type Products struct {
	client productsv1.ProductServiceClient
}

func NewProducts(connection grpc.ClientConnInterface) Products {
	return Products{client: productsv1.NewProductServiceClient(connection)}
}
func (c Products) Create(ctx context.Context, name string, price int64, stock int32) (*productsv1.Product, error) {
	response, err := c.client.CreateProduct(ctx, &productsv1.CreateProductRequest{Name: name, Price: price, Stock: stock})
	return response.GetProduct(), err
}
func (c Products) ByID(ctx context.Context, id int64) (*productsv1.Product, error) {
	response, err := c.client.GetProduct(ctx, &productsv1.GetProductRequest{ProductId: id})
	return response.GetProduct(), err
}
func (c Products) AddReview(ctx context.Context, r *productsv1.AddReviewRequest) (*productsv1.Review, error) {
	response, err := c.client.AddReview(ctx, r)
	return response.GetReview(), err
}
func (c Products) Reviews(ctx context.Context, id int64, limit int32, offset int64) ([]*productsv1.Review, int64, error) {
	response, err := c.client.ListReviews(ctx, &productsv1.ListReviewsRequest{ProductId: id, Limit: limit, Offset: offset})
	return response.GetReviews(), response.GetTotal(), err
}
func (c Products) StreamReviews(ctx context.Context, id int64, yield func(*productsv1.Review) error) error {
	stream, err := c.client.StreamReviews(ctx, &productsv1.StreamReviewsRequest{ProductId: id})
	if err != nil {
		return err
	}
	for {
		review, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err = yield(review); err != nil {
			return err
		}
	}
}
