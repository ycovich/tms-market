package test

import (
	"errors"
	"testing"

	"market/services/products/internal/model"
	productservice "market/services/products/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamReviewsStopsOnConsumerError(t *testing.T) {
	stop := errors.New("stop")
	service := productservice.New(&productsFake{}, reviewsFake{reviews: []model.Review{{ID: "review-1"}, {ID: "review-2"}}}, &cacheFake{})
	var received []string

	err := service.StreamReviews(t.Context(), 7, func(review model.Review) error {
		received = append(received, review.ID)
		return stop
	})

	require.ErrorIs(t, err, stop)
	assert.Equal(t, []string{"review-1"}, received)
}
