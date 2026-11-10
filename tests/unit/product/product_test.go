package product

import (
	"context"
	"errors"
	"order-flow/internal/config/type_error"
	"order-flow/internal/modules/product/infrastructure/dto"
	"order-flow/internal/modules/product/service"
	"testing"

	"github.com/stretchr/testify/require"
)

type productRepoStub struct {
	service.ProductRepository
	err error
}

func (r *productRepoStub) GetAll(
	ctx context.Context,
) ([]dto.ProductWithInventory, error) {
	return nil, r.err
}

func TestProductAllError(t *testing.T) {
	repo := &productRepoStub{
		err: errors.New("Database unavailable"),
	}

	service := service.NewProductService(repo)
	result := service.GetAll(t.Context())
	require.False(t, result.Status)
	require.Equal(t, string(type_error.UNDEFIEND), result.Code)
}
