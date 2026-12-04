package test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	productsv1 "market/contracts/gen/products/v1"
	"market/services/backoffice/internal/transport"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamReviews(t *testing.T) {
	products := productsStub{streamedReviews: []*productsv1.Review{
		{Id: "review-1", ProductId: 7, Author: "Анна", Rating: 5},
		{Id: "review-2", ProductId: 7, Author: "Иван", Rating: 4},
	}}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/products/7/reviews/stream", nil)

	transport.New(customersStub{}, products, ordersStub{}, nil).ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "application/x-ndjson", recorder.Header().Get("Content-Type"))
	lines := strings.Split(strings.TrimSpace(recorder.Body.String()), "\n")
	require.Len(t, lines, 2)
	assert.JSONEq(t, `{"id":"review-1","product_id":7,"author":"Анна","rating":5}`, lines[0])
	assert.JSONEq(t, `{"id":"review-2","product_id":7,"author":"Иван","rating":4}`, lines[1])
}
