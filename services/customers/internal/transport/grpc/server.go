package grpc

import (
	"context"
	"errors"

	customersv1 "market/contracts/gen/customers/v1"
	"market/services/customers/internal/model"
	"market/services/customers/internal/service"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Customers interface {
	Create(ctx context.Context, name string) (model.Customer, error)
	ByID(ctx context.Context, customerID int64) (model.Customer, error)
}

type Server struct {
	customersv1.UnimplementedCustomerServiceServer
	customers Customers
}

func New(customers Customers) *Server {
	return &Server{customers: customers}
}

func (s *Server) CreateCustomer(ctx context.Context, request *customersv1.CreateCustomerRequest) (*customersv1.CreateCustomerResponse, error) {
	customer, err := s.customers.Create(ctx, request.GetName())
	if err != nil {
		return nil, mapError(err)
	}

	return &customersv1.CreateCustomerResponse{Customer: response(customer)}, nil
}

func (s *Server) GetCustomer(ctx context.Context, request *customersv1.GetCustomerRequest) (*customersv1.GetCustomerResponse, error) {
	customer, err := s.customers.ByID(ctx, request.GetCustomerId())
	if err != nil {
		return nil, mapError(err)
	}

	return &customersv1.GetCustomerResponse{Customer: response(customer)}, nil
}

func response(customer model.Customer) *customersv1.Customer {
	return &customersv1.Customer{Id: customer.ID, Name: customer.Name}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, service.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, pgx.ErrNoRows):
		return status.Error(codes.NotFound, "customer not found")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
