package test

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"

	productsv1 "market/contracts/gen/products/v1"
	"market/services/products/internal/model"
	productgrpc "market/services/products/internal/transport/grpc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestStreamReviewsOverGRPC(t *testing.T) {
	listener := bufconn.Listen(1024 * 1024)
	server := googlegrpc.NewServer()
	productsv1.RegisterProductServiceServer(server, productgrpc.New(productsStub{reviews: []model.Review{{ID: "review-1"}, {ID: "review-2"}}}))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	connection, err := googlegrpc.NewClient(
		"passthrough:///reviews",
		googlegrpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
		googlegrpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, connection.Close()) })

	stream, err := productsv1.NewProductServiceClient(connection).StreamReviews(t.Context(), &productsv1.StreamReviewsRequest{ProductId: 7})
	require.NoError(t, err)
	first, err := stream.Recv()
	require.NoError(t, err)
	second, err := stream.Recv()
	require.NoError(t, err)
	_, err = stream.Recv()

	assert.Equal(t, "review-1", first.Id)
	assert.Equal(t, "review-2", second.Id)
	assert.True(t, errors.Is(err, io.EOF))
}
