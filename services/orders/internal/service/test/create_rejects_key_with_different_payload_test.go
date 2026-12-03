package test

import (
	"testing"

	"market/services/orders/internal/model"
	orderservice "market/services/orders/internal/service"

	"github.com/stretchr/testify/require"
)

func TestCreateRejectsKeyWithDifferentPayload(t *testing.T) {
	repository := &repositoryFake{}
	service := orderservice.New(repository, customersFake{}, &productsFake{})
	_, err := service.Create(t.Context(), 7, "request-1", []model.Line{{ProductID: 3, Quantity: 2}})
	require.NoError(t, err)

	_, err = service.Create(t.Context(), 7, "request-1", []model.Line{{ProductID: 3, Quantity: 3}})

	require.ErrorIs(t, err, orderservice.ErrConflict)
}
