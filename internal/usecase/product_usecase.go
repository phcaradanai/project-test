package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"project-test/internal/domain"
)

type productUseCase struct {
	repo      domain.ProductRepository
	publisher domain.EventPublisher
}

// NewProductUseCase creates a new product business logic logic
func NewProductUseCase(repo domain.ProductRepository, publisher domain.EventPublisher) domain.ProductUseCase {
	return &productUseCase{
		repo:      repo,
		publisher: publisher,
	}
}

func (u *productUseCase) CreateProduct(ctx context.Context, p *domain.Product) (*domain.Product, error) {
	p.ID = uuid.NewString()

	err := u.repo.CreateProduct(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("usecase failed: %w", err)
	}

	// Publish Event
	if u.publisher != nil {
		event := domain.ProductCreatedEvent{
			ID:        p.ID,
			Name:      p.Name,
			Price:     p.Price,
			Timestamp: uuid.NewString(), // Ideally use time.Now().Format(...)
		}

		// In a real app we might want to do this asynchronously
		_ = u.publisher.Publish(ctx, "events/product/created", event)
	}

	return p, nil
}

func (u *productUseCase) PatchProduct(ctx context.Context, id string, updates map[string]interface{}) error {
	// Filter updates if necessary or validate them
	if len(updates) == 0 {
		return nil
	}

	err := u.repo.PatchProduct(ctx, id, updates)
	if err != nil {
		return fmt.Errorf("usecase patch failed: %w", err)
	}

	// Publish Event
	if u.publisher != nil {
		event := domain.ProductUpdatedEvent{
			ID:        id,
			Updates:   updates,
			Timestamp: uuid.NewString(), // Ideally time
		}
		_ = u.publisher.Publish(ctx, "events/product/updated", event)
	}

	return nil
}
