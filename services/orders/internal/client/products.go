package client

import (
	"context"
	"fmt"

	productsv1 "market/contracts/gen/products/v1"
	"market/services/orders/internal/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Products struct {
	client productsv1.ProductServiceClient
}

func NewProducts(client productsv1.ProductServiceClient) Products {
	return Products{client: client}
}

func (c Products) Reserve(ctx context.Context, key string, lines []model.Line) (model.Reservation, error) {
	request := &productsv1.ReserveStockRequest{
		IdempotencyKey: key,
		Lines:          make([]*productsv1.StockLine, 0, len(lines)),
	}
	for _, line := range lines {
		request.Lines = append(request.Lines, &productsv1.StockLine{
			ProductId: line.ProductID,
			Quantity:  int32(line.Quantity),
		})
	}

	response, err := c.client.ReserveStock(ctx, request)
	if err != nil {
		if status.Code(err) == codes.FailedPrecondition {
			return model.Reservation{}, model.ErrInsufficientStock
		}
		return model.Reservation{}, fmt.Errorf("%w: %v", model.ErrRemoteUnavailable, err)
	}

	reservation := model.Reservation{ID: response.GetReservation().GetId()}
	for _, line := range response.GetReservation().GetLines() {
		reservation.Lines = append(reservation.Lines, model.Line{
			ProductID: line.GetProductId(),
			Quantity:  int(line.GetQuantity()),
			Price:     line.GetPrice(),
		})
	}
	return reservation, nil
}

func (c Products) Confirm(ctx context.Context, reservationID string) error {
	_, err := c.client.ConfirmReservation(ctx, &productsv1.ConfirmReservationRequest{ReservationId: reservationID})
	if err == nil {
		return nil
	}
	if status.Code(err) == codes.FailedPrecondition {
		return model.ErrReservationExpired
	}
	return fmt.Errorf("%w: %v", model.ErrRemoteUnavailable, err)
}
