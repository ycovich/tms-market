package test

import (
	"testing"

	ordersv1 "market/contracts/gen/orders/v1"
	"market/services/orders/internal/model"
	ordergrpc "market/services/orders/internal/transport/grpc"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMapErrorKeepsDependencySemantics(t *testing.T) {
	tests := []struct {
		err  error
		code codes.Code
	}{
		{err: model.ErrCustomerNotFound, code: codes.NotFound},
		{err: model.ErrInsufficientStock, code: codes.FailedPrecondition},
		{err: model.ErrRemoteUnavailable, code: codes.Unavailable},
	}
	for _, test := range tests {
		server := ordergrpc.New(ordersStub{err: test.err})
		_, err := server.GetOrder(t.Context(), &ordersv1.GetOrderRequest{OrderId: 7})
		assert.Equal(t, test.code, status.Code(err))
	}
}
