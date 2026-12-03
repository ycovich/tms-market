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

func TestWriteResultPreservesWorkflowStatus(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "idempotency conflict", err: status.Error(codes.AlreadyExists, "conflict"), wantStatus: http.StatusConflict},
		{name: "workflow in progress", err: status.Error(codes.Unavailable, "in progress"), wantStatus: http.StatusServiceUnavailable},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/customers/7", nil)
			transport.New(customersStub{byIDErr: test.err}, productsStub{}, ordersStub{}, nil).ServeHTTP(recorder, request)
			assert.Equal(t, test.wantStatus, recorder.Code)
		})
	}
}
