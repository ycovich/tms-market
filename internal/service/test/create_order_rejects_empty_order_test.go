package test

import (
	"errors"
	"testing"

	marketservice "market/internal/service"
)

func TestCreateOrderRejectsEmptyOrder(t *testing.T) {
	_, err := newTestService().CreateOrder(t.Context(), 1, nil)

	if !errors.Is(err, marketservice.ErrInvalidOrder) {
		t.Fatalf("expected invalid order error, got %v", err)
	}
}
