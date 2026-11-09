package factory

import (
	"context"
	cryptorand "crypto/rand"
	mathrand "math/rand/v2"
	"testing"

	"order-flow/internal/modules/product/infrastructure/dto"
)

func (f *Factory) CreateProduct(
	t testing.TB,
	ctx context.Context,
	overrides ...func(*dto.ProductWithInventory),
) dto.ProductWithInventory {
	t.Helper()

	product := dto.ProductWithInventory{
		Product: dto.Product{
			Sku:      cryptorand.Text(),
			Name:     cryptorand.Text(),
			Price:    mathrand.IntN(100_000) + 1,
			Currency: dto.KZTCurrency,
			IsActive: true,
		},
		Inventory: dto.Inventory{
			AvailableQuantity: 10,
		},
	}

	for _, override := range overrides {
		override(&product)
	}

	tx, err := f.pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin product transaction: %v", err)
	}
	defer tx.Rollback(context.Background())

	err = tx.QueryRow(ctx, `
		INSERT INTO products (sku, name, price, currency, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`,
		product.Sku,
		product.Name,
		product.Price,
		product.Currency,
		product.IsActive,
	).Scan(
		&product.ID,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if err != nil {
		t.Fatalf("insert test product: %v", err)
	}

	product.Inventory.ID = product.ID

	err = tx.QueryRow(ctx, `
		INSERT INTO inventory (product_id, available_quantity)
		VALUES ($1, $2)
		RETURNING updated_at
	`,
		product.ID,
		product.Inventory.AvailableQuantity,
	).Scan(&product.Inventory.UpdatedAt)
	if err != nil {
		t.Fatalf("insert test inventory: %v", err)
	}

	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit test product: %v", err)
	}

	return product
}
