package client

import (
	"context"
	"fmt"

	customersv1 "market/contracts/gen/customers/v1"
	"market/services/orders/internal/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Customers struct {
	client customersv1.CustomerServiceClient
}

func NewCustomers(client customersv1.CustomerServiceClient) Customers {
	return Customers{client: client}
}

func (c Customers) Exists(ctx context.Context, customerID int64) error {
	_, err := c.client.GetCustomer(ctx, &customersv1.GetCustomerRequest{CustomerId: customerID})
	if err == nil {
		return nil
	}
	if status.Code(err) == codes.NotFound {
		return model.ErrCustomerNotFound
	}
	return fmt.Errorf("%w: %v", model.ErrRemoteUnavailable, err)
}
