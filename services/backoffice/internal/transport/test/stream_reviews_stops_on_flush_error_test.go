package test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	productsv1 "market/contracts/gen/products/v1"
	"market/services/backoffice/internal/transport"

	"github.com/stretchr/testify/assert"
)

func TestStreamReviewsStopsOnFlushError(t *testing.T) {
	streamedCount := 0
	products := productsStub{
		streamedReviews: []*productsv1.Review{{Id: "review-1"}, {Id: "review-2"}},
		streamedCount:   &streamedCount,
	}
	writer := &streamWriter{flushErr: errors.New("connection closed")}
	request := httptest.NewRequest(http.MethodGet, "/products/7/reviews/stream", nil)

	transport.New(customersStub{}, products, ordersStub{}, nil).ServeHTTP(writer, request)

	assert.Equal(t, http.StatusOK, writer.status)
	assert.Equal(t, 1, streamedCount)
}
