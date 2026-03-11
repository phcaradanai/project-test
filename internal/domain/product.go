package domain

import (
	"context"
)

// Product represents the product entity
type Product struct {
	ID          string   `json:"id" db:"id"`
	Name        string   `json:"name" db:"name"`
	Description *string  `json:"description" db:"description"`
	SalePrice   *float64 `json:"sale_price" db:"sale_price"`
	Price       float64  `json:"price" db:"price"`
}

// ProductRepository defines the interface for product database operations
type ProductRepository interface {
	CreateProduct(ctx context.Context, product *Product) error
	PatchProduct(ctx context.Context, id string, updates map[string]interface{}) error
}

// ProductUseCase defines the interface for product business logic
type ProductUseCase interface {
	CreateProduct(ctx context.Context, product *Product) (*Product, error)
	PatchProduct(ctx context.Context, id string, updates map[string]interface{}) error
}

// EventPublisher defines the interface for publishing domain events
type EventPublisher interface {
	Publish(ctx context.Context, topic string, event interface{}) error
}

// ProductCreatedEvent payload when product is successfully created
type ProductCreatedEvent struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Timestamp string  `json:"timestamp"`
}

// ProductUpdatedEvent payload when product is successfully updated
type ProductUpdatedEvent struct {
	ID        string                 `json:"id"`
	Updates   map[string]interface{} `json:"updates"`
	Timestamp string                 `json:"timestamp"`
}
