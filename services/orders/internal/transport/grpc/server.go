package grpc

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	ordersv1 "market/contracts/gen/orders/v1"
	"market/services/orders/internal/model"
	"market/services/orders/internal/service"
)

type Orders interface {
	Create(context.Context, int64, string, []model.Line) (model.Order, error)
	ByID(context.Context, int64) (model.Order, error)
}
type Server struct {
	ordersv1.UnimplementedOrderServiceServer
	orders Orders
}

func New(orders Orders) *Server { return &Server{orders: orders} }
func (s *Server) CreateOrder(ctx context.Context, r *ordersv1.CreateOrderRequest) (*ordersv1.CreateOrderResponse, error) {
	lines := make([]model.Line, 0, len(r.GetLines()))
	for _, line := range r.GetLines() {
		lines = append(lines, model.Line{ProductID: line.GetProductId(), Quantity: int(line.GetQuantity())})
	}
	order, err := s.orders.Create(ctx, r.GetCustomerId(), r.GetIdempotencyKey(), lines)
	if err != nil {
		return nil, mapError(err)
	}
	return &ordersv1.CreateOrderResponse{Order: response(order)}, nil
}
func (s *Server) GetOrder(ctx context.Context, r *ordersv1.GetOrderRequest) (*ordersv1.GetOrderResponse, error) {
	order, err := s.orders.ByID(ctx, r.GetOrderId())
	if err != nil {
		return nil, mapError(err)
	}
	return &ordersv1.GetOrderResponse{Order: response(order)}, nil
}
func response(order model.Order) *ordersv1.Order {
	result := &ordersv1.Order{Id: order.ID, CustomerId: order.CustomerID, Status: order.Status, Total: order.Total}
	for _, line := range order.Lines {
		result.Lines = append(result.Lines, &ordersv1.OrderLine{ProductId: line.ProductID, Quantity: int32(line.Quantity), Price: line.Price})
	}
	return result
}
func mapError(err error) error {
	if code := status.Code(err); code != codes.Unknown {
		return err
	}
	switch {
	case errors.Is(err, service.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, service.ErrConflict):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, model.ErrCustomerNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, model.ErrInsufficientStock), errors.Is(err, model.ErrReservationExpired):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, service.ErrInProgress), errors.Is(err, model.ErrRemoteUnavailable):
		return status.Error(codes.Unavailable, err.Error())
	case errors.Is(err, service.ErrCancelled):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, pgx.ErrNoRows):
		return status.Error(codes.NotFound, "order not found")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
