package usecase_test

import (
	"context"
	"fmt"
	"testing"

	"project-test/internal/domain"
	"project-test/internal/usecase"
)

// MockRepository is a simple mock for the ProductRepository
type MockRepository struct {
	Products   map[string]*domain.Product
	CreateFunc func(ctx context.Context, product *domain.Product) error
	PatchFunc  func(ctx context.Context, id string, updates map[string]interface{}) error
}

func (m *MockRepository) CreateProduct(ctx context.Context, product *domain.Product) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, product)
	}
	m.Products[product.ID] = product
	return nil
}

func (m *MockRepository) PatchProduct(ctx context.Context, id string, updates map[string]interface{}) error {
	if m.PatchFunc != nil {
		return m.PatchFunc(ctx, id, updates)
	}

	p, ok := m.Products[id]
	if !ok {
		return fmt.Errorf("not found")
	}

	if name, ok := updates["name"].(string); ok {
		p.Name = name
	}
	return nil
}

type MockPublisher struct {
	PublishedEvents []interface{}
}

func (m *MockPublisher) Publish(ctx context.Context, topic string, event interface{}) error {
	m.PublishedEvents = append(m.PublishedEvents, event)
	return nil
}

func TestProductUseCase_CreateProduct(t *testing.T) {
	mockRepo := &MockRepository{
		Products: make(map[string]*domain.Product),
	}
	mockPublisher := &MockPublisher{}
	uc := usecase.NewProductUseCase(mockRepo, mockPublisher)

	ctx := context.Background()

	product := &domain.Product{
		Name:  "Test Item",
		Price: 99.99,
	}

	created, err := uc.CreateProduct(ctx, product)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if created.ID == "" {
		t.Errorf("expected generated ID, got empty string")
	}

	if len(mockRepo.Products) != 1 {
		t.Errorf("expected 1 product in repo, got %d", len(mockRepo.Products))
	}
}
