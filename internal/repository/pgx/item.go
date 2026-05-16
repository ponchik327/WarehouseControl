package pgxrepo

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/dbpg/pgx-driver/transaction"

	"github.com/ponchik327/WarehouseControl/internal/domain"
)

type ItemRepo struct {
	pg *pgxdriver.Postgres
	tm transaction.Manager
}

func NewItemRepo(pg *pgxdriver.Postgres, tm transaction.Manager) *ItemRepo {
	return &ItemRepo{pg: pg, tm: tm}
}

func setActor(ctx context.Context, tx pgxdriver.QueryExecuter, actor *domain.User) error {
	if actor == nil {
		return nil
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.actor_id', $1, true)", actor.ID.String()); err != nil {
		return fmt.Errorf("set actor id: %w", err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.actor_name', $1, true)", actor.Username); err != nil {
		return fmt.Errorf("set actor name: %w", err)
	}
	return nil
}

func scanItem(row pgx.Row, it *domain.Item) error {
	return row.Scan(&it.ID, &it.Name, &it.Description, &it.Quantity, &it.Price, &it.CreatedAt, &it.UpdatedAt)
}

func (r *ItemRepo) Create(ctx context.Context, actor *domain.User, in domain.ItemInput) (*domain.Item, error) {
	var out domain.Item
	err := r.tm.ExecuteInTransaction(ctx, "item-create", func(tx pgxdriver.QueryExecuter) error {
		if err := setActor(ctx, tx, actor); err != nil {
			return err
		}
		const q = `INSERT INTO items (name, description, quantity, price)
		           VALUES ($1, $2, $3, $4)
		           RETURNING id, name, description, quantity, price, created_at, updated_at`
		return scanItem(tx.QueryRow(ctx, q, in.Name, in.Description, in.Quantity, in.Price), &out)
	})
	if err != nil {
		return nil, fmt.Errorf("create item: %w", err)
	}
	return &out, nil
}

func (r *ItemRepo) List(ctx context.Context) ([]domain.Item, error) {
	const q = `SELECT id, name, description, quantity, price, created_at, updated_at FROM items ORDER BY created_at DESC`
	rows, err := r.pg.Pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Item, 0)
	for rows.Next() {
		var it domain.Item
		if err := scanItem(rows, &it); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}
	return items, nil
}

func (r *ItemRepo) Get(ctx context.Context, id uuid.UUID) (*domain.Item, error) {
	const q = `SELECT id, name, description, quantity, price, created_at, updated_at FROM items WHERE id = $1`
	var it domain.Item
	if err := scanItem(r.pg.Pool.QueryRow(ctx, q, id), &it); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get item: %w", err)
	}
	return &it, nil
}

func (r *ItemRepo) Update(ctx context.Context, actor *domain.User, id uuid.UUID, in domain.ItemInput) (*domain.Item, error) {
	var out domain.Item
	err := r.tm.ExecuteInTransaction(ctx, "item-update", func(tx pgxdriver.QueryExecuter) error {
		if err := setActor(ctx, tx, actor); err != nil {
			return err
		}
		const q = `UPDATE items SET name=$1, description=$2, quantity=$3, price=$4
		           WHERE id=$5
		           RETURNING id, name, description, quantity, price, created_at, updated_at`
		if err := scanItem(tx.QueryRow(ctx, q, in.Name, in.Description, in.Quantity, in.Price, id), &out); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrNotFound
			}
			return err
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("update item: %w", err)
	}
	return &out, nil
}

func (r *ItemRepo) Delete(ctx context.Context, actor *domain.User, id uuid.UUID) error {
	err := r.tm.ExecuteInTransaction(ctx, "item-delete", func(tx pgxdriver.QueryExecuter) error {
		if err := setActor(ctx, tx, actor); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "DELETE FROM items WHERE id = $1", id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return err
		}
		return fmt.Errorf("delete item: %w", err)
	}
	return nil
}
