package repositories

import (
	"context"
	"database/sql"
	"go-crud-assignment/internal/models"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) FindProductByID(ctx context.Context, id int) (*models.Product, error) {
	query := `SELECT id, name, description, price, quantity, created_at, updated_at FROM products WHERE id = $1`
	var p models.Product
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) FindAll(ctx context.Context) ([]*models.Product, error) {
	query := `SELECT id, name, description, price, quantity, created_at, updated_at FROM products`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Price, &p.Quantity, &p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		products = append(products, &p)
	}
	return products, nil
}

func (r *ProductRepository) CreateProduct(ctx context.Context, p *models.Product) error {
	query := `INSERT INTO products (name, description, price, quantity, created_at, updated_at) 
              VALUES ($1, $2, $3, $4, NOW(), NOW()) RETURNING id, created_at, updated_at`
	return r.db.QueryRowContext(ctx, query, p.Name, p.Description, p.Price, p.Quantity).Scan(
		&p.ID, &p.CreatedAt, &p.UpdatedAt,
	)
}

func (r *ProductRepository) UpdateProduct(ctx context.Context, p *models.Product) error {
	query := `UPDATE products SET name = $1, description = $2, price = $3, quantity = $4, updated_at = NOW() 
              WHERE id = $5 RETURNING updated_at, created_at`
	return r.db.QueryRowContext(ctx, query, p.Name, p.Description, p.Price, p.Quantity, p.ID).Scan(
		&p.UpdatedAt, &p.CreatedAt,
	)
}

func (r *ProductRepository) DeleteProductByID(ctx context.Context, id int) error {
	query := `DELETE FROM products WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
