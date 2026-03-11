package domain_test

import (
	"encoding/json"
	"testing"

	"project-test/internal/domain"
)

func TestProductJSONMarshalling(t *testing.T) {
	desc := "a very good product"
	salePrice := 50.0

	p := domain.Product{
		ID:          "123",
		Name:        "Test Product",
		Description: &desc,
		SalePrice:   &salePrice,
		Price:       100.0,
	}

	b, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	expected := `{"id":"123","name":"Test Product","description":"a very good product","sale_price":50,"price":100}`
	if string(b) != expected {
		t.Errorf("expected %s, got %s", expected, string(b))
	}
}

func TestProductJSONMarshalling_Nullable(t *testing.T) {
	p := domain.Product{
		ID:          "123",
		Name:        "Test Product",
		Description: nil,
		SalePrice:   nil,
		Price:       100.0,
	}

	b, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	expected := `{"id":"123","name":"Test Product","description":null,"sale_price":null,"price":100}`
	if string(b) != expected {
		t.Errorf("expected %s, got %s", expected, string(b))
	}
}
