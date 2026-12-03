package test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"market/services/backoffice/internal/transport"

	"github.com/stretchr/testify/assert"
)

func TestCustomerRoute(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/customers/7", nil)
	transport.New(customersStub{}, productsStub{}, ordersStub{}, nil).ServeHTTP(recorder, request)
	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, `{"id":7,"name":"Анна"}`, recorder.Body.String())
}
