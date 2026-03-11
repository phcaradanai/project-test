package repository_test

import (
	"context"
	"testing"

	"project-test/internal/domain"
	"project-test/internal/repository"

	"github.com/DATA-DOG/go-sqlmock"
	_ "github.com/lib/pq"
)

func TestProductRepository_CreateProduct(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := repository.NewProductRepository(db)

	p := &domain.Product{
		ID:    "123",
		Name:  "Mock Product",
		Price: 9.99,
	}

	mock.ExpectExec("INSERT INTO products").
		WithArgs(p.ID, p.Name, p.Description, p.SalePrice, p.Price).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.CreateProduct(context.Background(), p)
	if err != nil {
		t.Errorf("error was not expected while inserting product: %s", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func TestProductRepository_PatchProduct(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := repository.NewProductRepository(db)

	updates := map[string]interface{}{
		"name": "Updated Mock",
	}

	mock.ExpectExec("UPDATE products SET name = (.+) WHERE id = (.+)").
		WithArgs("Updated Mock", "123").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.PatchProduct(context.Background(), "123", updates)
	if err != nil {
		t.Errorf("error was not expected while updating product: %s", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}
