package repository

import (
	"context"
	"order-flow/internal/db"
	"order-flow/internal/modules/product/infrastructure/dto"

	"github.com/jackc/pgx/v5"
)

type ProductRepository struct {
	*db.TxManager
}

func NewProductRepository(txManager *db.TxManager) *ProductRepository {
	return &ProductRepository{TxManager: txManager}
}

func scanProduct(row pgx.Row) (dto.Product, error) {
	var product dto.Product
	err := row.Scan(&product.ID, &product.Sku, &product.Name, &product.Price,
		&product.Currency, &product.IsActive, &product.CreatedAt, &product.UpdatedAt)
	return product, err
}

func scanProductWithInventory(row pgx.Row) (dto.ProductWithInventory, error) {
	var product dto.ProductWithInventory
	err := row.Scan(
		&product.ID,
		&product.Sku,
		&product.Name,
		&product.Price,
		&product.Currency,
		&product.IsActive,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.Inventory.ID,
		&product.Inventory.AvailableQuantity,
		&product.Inventory.UpdatedAt,
	)
	return product, err
}

func (r *ProductRepository) Create(ctx context.Context, data dto.Product) (dto.Product, error) {
	err := r.Executor(ctx).QueryRow(ctx, `
		INSERT INTO products (sku, name, price, currency, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`, data.Sku, data.Name, data.Price, data.Currency, data.IsActive).
		Scan(&data.ID, &data.CreatedAt, &data.UpdatedAt)
	return data, err
}

func (r *ProductRepository) Update(ctx context.Context, data dto.Product) error {
	result, err := r.Executor(ctx).Exec(ctx, `
		UPDATE products SET sku = $2, name = $3, price = $4,
			currency = $5, is_active = $6, updated_at = now()
		WHERE id = $1
	`, data.ID, data.Sku, data.Name, data.Price, data.Currency, data.IsActive)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *ProductRepository) GetAll(ctx context.Context) ([]dto.ProductWithInventory, error) {
	rows, err := r.Executor(ctx).Query(ctx, `
		SELECT p.id, p.sku, p.name, p.price, p.currency, p.is_active, p.created_at, p.updated_at, i.product_id, i.available_quantity, i.updated_at
		FROM products p
		JOIN inventory i ON i.product_id = p.id
		WHERE is_active = true AND i.available_quantity > 0
		ORDER BY p.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := make([]dto.ProductWithInventory, 0)
	for rows.Next() {
		product, err := scanProductWithInventory(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, rows.Err()
}

func (r *ProductRepository) GetById(ctx context.Context, id int) (dto.ProductWithInventory, error) {
	return scanProductWithInventory(r.Executor(ctx).QueryRow(ctx, `
		SELECT p.id, p.sku, p.name, p.price, p.currency, p.is_active, p.created_at, p.updated_at,
			i.product_id, i.available_quantity, i.updated_at
		FROM products p
		JOIN inventory i ON i.product_id = p.id
		WHERE p.id = $1
	`, id))
}

func (r *ProductRepository) CreateInventory(ctx context.Context, data dto.Inventory) (dto.Inventory, error) {
	err := r.Executor(ctx).QueryRow(ctx, `
		INSERT INTO inventory (product_id, available_quantity) VALUES ($1, $2)
		RETURNING updated_at
	`, data.ID, data.AvailableQuantity).Scan(&data.UpdatedAt)
	return data, err
}

func (r *ProductRepository) DecreaseInventory(ctx context.Context, productID, quantity int) (bool, error) {
	result, err := r.Executor(ctx).Exec(ctx, `
		UPDATE inventory
		SET available_quantity = available_quantity - $2, updated_at = now()
		WHERE product_id = $1 AND $2 > 0 AND available_quantity >= $2
	`, productID, quantity)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() == 1, nil
}

func (r *ProductRepository) UnActive(ctx context.Context, id int) error {
	result, err := r.Executor(ctx).Exec(ctx, `
		UPDATE products SET is_active = false, updated_at = now() WHERE id = $1
	`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *ProductRepository) GetUnactive(ctx context.Context) ([]dto.Product, error) {
	rows, err := r.Executor(ctx).Query(ctx, `
		SELECT id, sku, name, price, currency, is_active, created_at, updated_at
		FROM products
		WHERE is_active = false
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := make([]dto.Product, 0)
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, rows.Err()
}
