package client

import (
	"context"
	"google.golang.org/grpc"
	customersv1 "market/contracts/gen/customers/v1"
)

type Customers struct {
	client customersv1.CustomerServiceClient
}

func NewCustomers(connection grpc.ClientConnInterface) Customers {
	return Customers{client: customersv1.NewCustomerServiceClient(connection)}
}
func (c Customers) Create(ctx context.Context, name string) (*customersv1.Customer, error) {
	response, err := c.client.CreateCustomer(ctx, &customersv1.CreateCustomerRequest{Name: name})
	return response.GetCustomer(), err
}
func (c Customers) ByID(ctx context.Context, id int64) (*customersv1.Customer, error) {
	response, err := c.client.GetCustomer(ctx, &customersv1.GetCustomerRequest{CustomerId: id})
	return response.GetCustomer(), err
}
