package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ponchik327/WarehouseControl/internal/domain"
	"github.com/ponchik327/WarehouseControl/internal/mocks"
	"github.com/ponchik327/WarehouseControl/internal/service"
)

func TestItemService_Create_ValidatesInput(t *testing.T) {
	t.Parallel()
	repo := mocks.NewItemRepository(t)
	svc := service.NewItemService(repo)

	_, err := svc.Create(context.Background(), &domain.User{}, domain.ItemInput{Name: "", Quantity: 1, Price: 1})
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	_, err = svc.Create(context.Background(), &domain.User{}, domain.ItemInput{Name: "x", Quantity: -1, Price: 1})
	require.ErrorIs(t, err, domain.ErrInvalidInput)

	_, err = svc.Create(context.Background(), &domain.User{}, domain.ItemInput{Name: "x", Quantity: 1, Price: -1})
	require.ErrorIs(t, err, domain.ErrInvalidInput)
}

func TestItemService_Create_DelegatesToRepo(t *testing.T) {
	t.Parallel()
	repo := mocks.NewItemRepository(t)
	svc := service.NewItemService(repo)

	user := &domain.User{ID: uuid.New(), Username: "a", Role: domain.RoleAdmin}
	in := domain.ItemInput{Name: "x", Quantity: 1, Price: 1}
	want := &domain.Item{ID: uuid.New(), Name: "x"}

	repo.EXPECT().Create(context.Background(), user, in).Return(want, nil)

	got, err := svc.Create(context.Background(), user, in)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestItemService_Delete_PropagatesNotFound(t *testing.T) {
	t.Parallel()
	repo := mocks.NewItemRepository(t)
	svc := service.NewItemService(repo)

	id := uuid.New()
	user := &domain.User{ID: uuid.New(), Role: domain.RoleAdmin}
	repo.EXPECT().Delete(context.Background(), user, id).Return(domain.ErrNotFound)

	err := svc.Delete(context.Background(), user, id)
	require.ErrorIs(t, err, domain.ErrNotFound)
}
