package pgxrepo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"

	"github.com/ponchik327/WarehouseControl/internal/domain"
)

type UserRepo struct {
	pg *pgxdriver.Postgres
}

func NewUserRepo(pg *pgxdriver.Postgres) *UserRepo {
	return &UserRepo{pg: pg}
}

func (r *UserRepo) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	const q = `SELECT id, username, password, role, created_at FROM users WHERE username = $1`
	row := r.pg.Pool.QueryRow(ctx, q, username)
	var u domain.User
	if err := row.Scan(&u.ID, &u.Username, &u.Password, &u.Role, &u.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &u, nil
}
