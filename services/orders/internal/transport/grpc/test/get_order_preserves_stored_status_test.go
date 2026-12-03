package test

import (
	"testing"

	ordersv1 "market/contracts/gen/orders/v1"
	"market/services/orders/internal/model"
	ordergrpc "market/services/orders/internal/transport/grpc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetOrderPreservesStoredStatus(t *testing.T) {
	server := ordergrpc.New(ordersStub{order: model.Order{ID: 7, Status: "cancelled"}})

	response, err := server.GetOrder(t.Context(), &ordersv1.GetOrderRequest{OrderId: 7})

	require.NoError(t, err)
	assert.Equal(t, "cancelled", response.Order.Status)
}
