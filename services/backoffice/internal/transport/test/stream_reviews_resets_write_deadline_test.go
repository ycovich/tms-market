package test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	productsv1 "market/contracts/gen/products/v1"
	"market/services/backoffice/internal/transport"

	"github.com/stretchr/testify/require"
)

func TestStreamReviewsResetsWriteDeadline(t *testing.T) {
	products := productsStub{streamedReviews: []*productsv1.Review{{Id: "review-1"}, {Id: "review-2"}}}
	writer := &streamWriter{}
	request := httptest.NewRequest(http.MethodGet, "/products/7/reviews/stream", nil)

	transport.New(customersStub{}, products, ordersStub{}, nil).ServeHTTP(writer, request)

	require.Len(t, writer.deadlines, 6)
	require.True(t, writer.deadlines[0].IsZero())
	require.False(t, writer.deadlines[1].IsZero())
	require.True(t, writer.deadlines[2].IsZero())
	require.False(t, writer.deadlines[3].IsZero())
	require.True(t, writer.deadlines[4].IsZero())
	require.False(t, writer.deadlines[5].IsZero())
}
