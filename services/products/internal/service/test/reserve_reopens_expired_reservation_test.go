package test

import (
	"testing"
	"time"

	"market/services/products/internal/model"
	productservice "market/services/products/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReserveReopensExpiredReservation(t *testing.T) {
	products := &productsFake{}
	service := productservice.New(products, reviewsFake{}, &cacheFake{})
	lines := []model.ReservationLine{{ProductID: 1, Quantity: 2}}
	created, err := service.Reserve(t.Context(), "request-1", lines)
	require.NoError(t, err)
	products.reservation.ExpiresAt = time.Now().Add(-time.Minute)

	reservation, err := service.Reserve(t.Context(), "request-1", lines)

	require.NoError(t, err)
	assert.Equal(t, "pending", reservation.Status)
	assert.True(t, reservation.ExpiresAt.After(time.Now()))
	assert.Equal(t, []string{created.ID}, products.released)
}
