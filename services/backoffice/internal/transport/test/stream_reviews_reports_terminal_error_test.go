package test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	productsv1 "market/contracts/gen/products/v1"
	"market/services/backoffice/internal/transport"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStreamReviewsReportsTerminalError(t *testing.T) {
	products := productsStub{
		streamedReviews: []*productsv1.Review{{Id: "review-1", ProductId: 7}},
		streamErr:       status.Error(codes.Unavailable, "reviews unavailable"),
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products/7/reviews/stream", nil)

	transport.New(customersStub{}, products, ordersStub{}, nil).ServeHTTP(recorder, request)
	response := recorder.Result()

	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, "Unavailable", response.Trailer.Get("X-Stream-Error"))
}
