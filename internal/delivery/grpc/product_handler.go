package grpc

import (
	"context"

	productv1 "project-test/gen/go/api/proto/v1"
	"project-test/internal/domain"
)

type ProductHandler struct {
	productv1.UnimplementedProductServiceServer
	usecase domain.ProductUseCase
}

func NewProductHandler(usecase domain.ProductUseCase) *ProductHandler {
	return &ProductHandler{
		usecase: usecase,
	}
}

func (h *ProductHandler) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductResponse, error) {
	p := &domain.Product{
		Name:  req.Name,
		Price: req.Price,
	}

	if req.Description != nil {
		p.Description = req.Description
	}
	if req.SalePrice != nil {
		p.SalePrice = req.SalePrice
	}

	createdProduct, err := h.usecase.CreateProduct(ctx, p)
	if err != nil {
		return &productv1.CreateProductResponse{
			Successful: false,
			ErrorCode:  "INTERNAL_ERROR",
		}, err
	}

	return &productv1.CreateProductResponse{
		Successful: true,
		ErrorCode:  "", // Usually empty when successful
		Data: &productv1.ProductData{
			Data1: createdProduct.ID, // Or anything else mapped
			Data2: "Created successfully",
		},
	}, nil
}

func (h *ProductHandler) PatchProduct(ctx context.Context, req *productv1.PatchProductRequest) (*productv1.PatchProductResponse, error) {
	updates := make(map[string]interface{})

	// Check the FieldMask to apply only requested fields
	if req.UpdateMask != nil && len(req.UpdateMask.Paths) > 0 {
		for _, path := range req.UpdateMask.Paths {
			switch path {
			case "name":
				if req.Name != nil {
					updates["name"] = *req.Name
				}
			case "description":
				if req.Description != nil {
					updates["description"] = *req.Description
				} else {
					updates["description"] = nil
				}
			case "sale_price":
				if req.SalePrice != nil {
					updates["sale_price"] = *req.SalePrice
				} else {
					updates["sale_price"] = nil
				}
			case "price":
				if req.Price != nil {
					updates["price"] = *req.Price
				}
			}
		}
	} else {
		// Fallback if FieldMask is missing
		if req.Name != nil {
			updates["name"] = *req.Name
		}
		if req.Description != nil {
			updates["description"] = *req.Description
		}
		if req.SalePrice != nil {
			updates["sale_price"] = *req.SalePrice
		}
		if req.Price != nil {
			updates["price"] = *req.Price
		}
	}

	err := h.usecase.PatchProduct(ctx, req.Id, updates)
	if err != nil {
		return &productv1.PatchProductResponse{
			Successful: false,
			ErrorCode:  "UPDATE_FAILED",
		}, err
	}

	return &productv1.PatchProductResponse{
		Successful: true,
		ErrorCode:  "",
	}, nil
}
