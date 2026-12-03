package client

import (
	"context"
	"google.golang.org/grpc"
	ordersv1 "market/contracts/gen/orders/v1"
)

type Orders struct{ client ordersv1.OrderServiceClient }

func NewOrders(connection grpc.ClientConnInterface) Orders {
	return Orders{client: ordersv1.NewOrderServiceClient(connection)}
}
func (c Orders) Create(ctx context.Context, r *ordersv1.CreateOrderRequest) (*ordersv1.Order, error) {
	response, err := c.client.CreateOrder(ctx, r)
	return response.GetOrder(), err
}
func (c Orders) ByID(ctx context.Context, id int64) (*ordersv1.Order, error) {
	response, err := c.client.GetOrder(ctx, &ordersv1.GetOrderRequest{OrderId: id})
	return response.GetOrder(), err
}
