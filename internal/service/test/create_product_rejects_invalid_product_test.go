package test

import (
	"errors"
	"testing"

	"market/internal/model"
	marketservice "market/internal/service"
)

func TestCreateProductRejectsInvalidProduct(t *testing.T) {
	err := newTestService().CreateProduct(t.Context(), &model.Product{Price: 100})

	if !errors.Is(err, marketservice.ErrInvalidProduct) {
		t.Fatalf("expected invalid product error, got %v", err)
	}
}
