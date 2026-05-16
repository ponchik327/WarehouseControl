package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/ponchik327/WarehouseControl/internal/domain"
)

type UserRepository interface {
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
}

type ItemRepository interface {
	Create(ctx context.Context, actor *domain.User, in domain.ItemInput) (*domain.Item, error)
	List(ctx context.Context) ([]domain.Item, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Item, error)
	Update(ctx context.Context, actor *domain.User, id uuid.UUID, in domain.ItemInput) (*domain.Item, error)
	Delete(ctx context.Context, actor *domain.User, id uuid.UUID) error
}

type HistoryRepository interface {
	List(ctx context.Context, filter domain.HistoryFilter) ([]domain.HistoryEntry, error)
}
