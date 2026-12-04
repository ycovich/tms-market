package test

import (
	"testing"
	"time"

	productsv1 "market/contracts/gen/products/v1"
	"market/services/products/internal/model"
	productgrpc "market/services/products/internal/transport/grpc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamReviews(t *testing.T) {
	createdAt := time.Date(2026, time.December, 4, 12, 0, 0, 0, time.UTC)
	server := productgrpc.New(productsStub{reviews: []model.Review{
		{ID: "review-1", ProductID: 7, Author: "Анна", Rating: 5, CreatedAt: createdAt},
		{ID: "review-2", ProductID: 7, Author: "Иван", Rating: 4, CreatedAt: createdAt},
	}})
	stream := &reviewStream{ctx: t.Context()}

	err := server.StreamReviews(&productsv1.StreamReviewsRequest{ProductId: 7}, stream)

	require.NoError(t, err)
	require.Len(t, stream.reviews, 2)
	assert.Equal(t, "review-1", stream.reviews[0].Id)
	assert.Equal(t, "review-2", stream.reviews[1].Id)
	assert.Equal(t, "2026-12-04T12:00:00Z", stream.reviews[0].CreatedAt)
}
