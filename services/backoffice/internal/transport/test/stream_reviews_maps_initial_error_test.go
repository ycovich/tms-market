package test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"market/services/backoffice/internal/transport"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStreamReviewsMapsInitialError(t *testing.T) {
	products := productsStub{streamErr: status.Error(codes.Unavailable, "reviews unavailable")}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products/7/reviews/stream", nil)

	transport.New(customersStub{}, products, ordersStub{}, nil).ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	assert.JSONEq(t, `{"error":"reviews unavailable"}`, recorder.Body.String())
}
