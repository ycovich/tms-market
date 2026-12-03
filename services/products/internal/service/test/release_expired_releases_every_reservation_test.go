package test

import (
	"testing"

	productservice "market/services/products/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReleaseExpiredReleasesEveryReservation(t *testing.T) {
	products := &productsFake{expired: []string{"reservation-1", "reservation-2"}}
	cache := &cacheFake{}
	service := productservice.New(products, reviewsFake{}, cache)

	err := service.ReleaseExpired(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{"reservation-1", "reservation-2"}, products.released)
	assert.True(t, cache.deleted)
}
