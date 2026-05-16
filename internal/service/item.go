package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/ponchik327/WarehouseControl/internal/domain"
	"github.com/ponchik327/WarehouseControl/internal/repository"
)

type itemService struct {
	repo repository.ItemRepository
}

func NewItemService(repo repository.ItemRepository) ItemService {
	return &itemService{repo: repo}
}

func validateInput(in domain.ItemInput) error {
	if strings.TrimSpace(in.Name) == "" {
		return fmt.Errorf("%w: name required", domain.ErrInvalidInput)
	}
	if in.Quantity < 0 {
		return fmt.Errorf("%w: quantity must be >= 0", domain.ErrInvalidInput)
	}
	if in.Price < 0 {
		return fmt.Errorf("%w: price must be >= 0", domain.ErrInvalidInput)
	}
	return nil
}

func (s *itemService) Create(ctx context.Context, actor *domain.User, in domain.ItemInput) (*domain.Item, error) {
	if err := validateInput(in); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, actor, in)
}

func (s *itemService) List(ctx context.Context) ([]domain.Item, error) {
	return s.repo.List(ctx)
}

func (s *itemService) Get(ctx context.Context, id uuid.UUID) (*domain.Item, error) {
	return s.repo.Get(ctx, id)
}

func (s *itemService) Update(ctx context.Context, actor *domain.User, id uuid.UUID, in domain.ItemInput) (*domain.Item, error) {
	if err := validateInput(in); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, actor, id, in)
}

func (s *itemService) Delete(ctx context.Context, actor *domain.User, id uuid.UUID) error {
	return s.repo.Delete(ctx, actor, id)
}
