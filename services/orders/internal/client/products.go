package client

import (
	"context"
	productsv1 "market/contracts/gen/products/v1"
	"market/services/orders/internal/model"
)

type Products struct {
	client productsv1.ProductServiceClient
}

func NewProducts(client productsv1.ProductServiceClient) Products { return Products{client: client} }
func (c Products) Sell(ctx context.Context, id int64, quantity int) (model.Line, error) {
	response, err := c.client.SellProduct(ctx, &productsv1.SellProductRequest{ProductId: id, Quantity: int32(quantity)})
	if err != nil {
		return model.Line{}, err
	}
	return model.Line{ProductID: id, Quantity: quantity, Price: response.GetPrice()}, nil
}
