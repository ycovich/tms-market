package test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"market/services/backoffice/internal/transport"

	"github.com/stretchr/testify/require"
)

func TestCreateCustomerReadsExactlyOneBoundedJSONObject(t *testing.T) {
	handler := transport.New(customersStub{}, nil, nil, nil)
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{name: "one object", body: "{\"name\":\"Anna\"}\n", want: http.StatusCreated},
		{name: "second object", body: `{"name":"Anna"} {}`, want: http.StatusBadRequest},
		{name: "trailing invalid JSON", body: `{"name":"Anna"} x`, want: http.StatusBadRequest},
		{name: "null", body: `null`, want: http.StatusBadRequest},
		{name: "oversized value", body: `{"name":"` + strings.Repeat("x", 1<<20) + `"}`, want: http.StatusRequestEntityTooLarge},
		{name: "oversized trailing whitespace", body: `{"name":"Anna"}` + strings.Repeat(" ", 1<<20), want: http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/customers", strings.NewReader(tc.body)))
			require.Equal(t, tc.want, response.Code)
		})
	}
}

func TestListReviewsRejectsMalformedPagination(t *testing.T) {
	handler := transport.New(nil, nil, nil, nil)
	for _, query := range []string{"limit=4294967297", "limit=abc", "offset=abc", "offset=9223372036854775808"} {
		t.Run(query, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/products/7/reviews?"+query, nil))
			require.Equal(t, http.StatusBadRequest, response.Code)
		})
	}
}
