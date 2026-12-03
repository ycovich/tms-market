package client

import (
	"context"
	customersv1 "market/contracts/gen/customers/v1"
)

type Customers struct {
	client customersv1.CustomerServiceClient
}

func NewCustomers(client customersv1.CustomerServiceClient) Customers {
	return Customers{client: client}
}
func (c Customers) Exists(ctx context.Context, id int64) error {
	_, err := c.client.GetCustomer(ctx, &customersv1.GetCustomerRequest{CustomerId: id})
	return err
}
