package grpc_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	productv1 "project-test/gen/go/api/proto/v1"
	productgrpc "project-test/internal/delivery/grpc"
	"project-test/internal/domain"

	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

type MockUseCase struct {
	CreatedProduct *domain.Product
	PatchUpdates   map[string]interface{}
}

func (m *MockUseCase) CreateProduct(ctx context.Context, p *domain.Product) (*domain.Product, error) {
	p.ID = uuid.NewString()
	m.CreatedProduct = p
	return p, nil
}

func (m *MockUseCase) PatchProduct(ctx context.Context, id string, updates map[string]interface{}) error {
	m.PatchUpdates = updates
	return nil
}

func TestProductHandler_CreateProduct(t *testing.T) {
	mockUC := &MockUseCase{}
	handler := productgrpc.NewProductHandler(mockUC)

	desc := "test description"
	req := &productv1.CreateProductRequest{
		Name:        "Test Item",
		Description: &desc,
		Price:       19.99,
	}

	res, err := handler.CreateProduct(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !res.Successful {
		t.Errorf("expected success")
	}

	if mockUC.CreatedProduct == nil {
		t.Fatalf("expected usecase to be called")
	}

	if mockUC.CreatedProduct.Name != "Test Item" || mockUC.CreatedProduct.Price != 19.99 {
		t.Errorf("mapped product properties incorrect")
	}
}

func TestProductHandler_PatchProduct(t *testing.T) {
	mockUC := &MockUseCase{}
	handler := productgrpc.NewProductHandler(mockUC)

	newName := "Updated Name"
	req := &productv1.PatchProductRequest{
		Id:   "123",
		Name: &newName,
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: []string{"name"},
		},
	}

	res, err := handler.PatchProduct(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !res.Successful {
		t.Errorf("expected success")
	}

	if len(mockUC.PatchUpdates) != 1 {
		t.Fatalf("expected 1 update field mapped")
	}

	if val, ok := mockUC.PatchUpdates["name"].(string); !ok || val != "Updated Name" {
		t.Errorf("mapped updates incorrect")
	}
}
