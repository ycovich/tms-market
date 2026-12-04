//go:build integration

package test

import (
	"context"
	"errors"
	"testing"
	"time"

	"market/services/products/internal/model"
	productrepository "market/services/products/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func TestStreamReviewsReadsMongoCursor(t *testing.T) {
	container, err := testcontainers.GenericContainer(t.Context(), testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "mongo:8",
			ExposedPorts: []string{"27017/tcp"},
			WaitingFor:   wait.ForListeningPort("27017/tcp"),
		},
		Started: true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, container.Terminate(context.Background())) })

	endpoint, err := container.Endpoint(t.Context(), "mongodb")
	require.NoError(t, err)
	client, err := mongo.Connect(options.Client().ApplyURI(endpoint))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, client.Disconnect(context.Background())) })
	require.NoError(t, client.Ping(t.Context(), readpref.Primary()))

	database := client.Database("market")
	reviews := productrepository.NewMongoReviews(database)
	require.NoError(t, reviews.EnsureIndexes(t.Context()))
	older := model.Review{ID: "review-older", ProductID: 7, Author: "Анна", Rating: 4, CreatedAt: time.Now().Add(-time.Minute)}
	newer := model.Review{ID: "review-newer", ProductID: 7, Author: "Иван", Rating: 5, CreatedAt: time.Now()}
	require.NoError(t, reviews.Create(t.Context(), older))
	require.NoError(t, reviews.Create(t.Context(), newer))

	var streamed []string
	err = reviews.StreamByProduct(t.Context(), 7, func(review model.Review) error {
		streamed = append(streamed, review.ID)
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"review-newer", "review-older"}, streamed)

	stop := errors.New("stop")
	streamed = nil
	err = reviews.StreamByProduct(t.Context(), 7, func(review model.Review) error {
		streamed = append(streamed, review.ID)
		return stop
	})
	require.ErrorIs(t, err, stop)
	assert.Equal(t, []string{"review-newer"}, streamed)

	streamed = nil
	require.NoError(t, reviews.StreamByProduct(t.Context(), 99, func(review model.Review) error {
		streamed = append(streamed, review.ID)
		return nil
	}))
	assert.Empty(t, streamed)

	_, err = database.Collection("reviews").InsertOne(t.Context(), bson.M{
		"_id": "review-invalid", "product_id": int64(8), "rating": "invalid", "created_at": time.Now(),
	})
	require.NoError(t, err)
	require.Error(t, reviews.StreamByProduct(t.Context(), 8, func(model.Review) error { return nil }))

	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	require.Error(t, reviews.StreamByProduct(cancelled, 7, func(model.Review) error { return nil }))
}
