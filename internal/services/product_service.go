package services

import (
	"context"
	"go-crud-assignment/internal/models"
	"go-crud-assignment/internal/repositories"
)

type ProductService struct {
	productRepository *repositories.ProductRepository
}

func NewProductService(productRepository *repositories.ProductRepository) *ProductService {
	return &ProductService{productRepository: productRepository}
}

func (ps *ProductService) ListProducts(ctx context.Context) ([]*models.Product, error) {
	return ps.productRepository.FindAll(ctx)
}

func (ps *ProductService) GetProduct(ctx context.Context, id int) (*models.Product, error) {
	return ps.productRepository.FindProductByID(ctx, id)
}

func (ps *ProductService) CreateProduct(ctx context.Context, upsertProductBody *models.UpsertProductBody) (*models.Product, error) {
	product := convertUpsertProductBodyToProduct(upsertProductBody)
	if err := ps.productRepository.CreateProduct(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

func (ps *ProductService) UpdateProduct(ctx context.Context, id int, upsertProductBody *models.UpsertProductBody) (*models.Product, error) {
	product := convertUpsertProductBodyToProduct(upsertProductBody)
	product.ID = id
	if err := ps.productRepository.UpdateProduct(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

func (ps *ProductService) DeleteProduct(ctx context.Context, id int) error {
	return ps.productRepository.DeleteProductByID(ctx, id)
}

func convertUpsertProductBodyToProduct(upsertProductBody *models.UpsertProductBody) *models.Product {
	product := &models.Product{
		Name:        upsertProductBody.Name,
		Description: upsertProductBody.Description,
		Price:       upsertProductBody.Price,
		Quantity:    upsertProductBody.Quantity,
	}
	return product
}
