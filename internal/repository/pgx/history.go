package pgxrepo

import (
	"context"
	"fmt"
	"strings"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"

	"github.com/ponchik327/WarehouseControl/internal/domain"
)

type HistoryRepo struct {
	pg *pgxdriver.Postgres
}

func NewHistoryRepo(pg *pgxdriver.Postgres) *HistoryRepo {
	return &HistoryRepo{pg: pg}
}

func (r *HistoryRepo) List(ctx context.Context, f domain.HistoryFilter) ([]domain.HistoryEntry, error) {
	const maxConds = 5
	conds := make([]string, 0, maxConds)
	args := make([]any, 0, maxConds)
	idx := 1
	add := func(cond string, val any) {
		conds = append(conds, fmt.Sprintf(cond, idx))
		args = append(args, val)
		idx++
	}
	if f.ItemID != nil {
		add("item_id = $%d", *f.ItemID)
	}
	if f.ActorID != nil {
		add("actor_id = $%d", *f.ActorID)
	}
	if f.Action != nil {
		add("action = $%d", string(*f.Action))
	}
	if f.From != nil {
		add("created_at >= $%d", *f.From)
	}
	if f.To != nil {
		add("created_at <= $%d", *f.To)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	limit := f.Limit
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	q := fmt.Sprintf(`SELECT id, item_id, action, actor_id, actor_name, changes, created_at
	                  FROM item_history %s ORDER BY created_at DESC LIMIT %d OFFSET %d`,
		where, limit, f.Offset)

	rows, err := r.pg.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query history: %w", err)
	}
	defer rows.Close()

	out := make([]domain.HistoryEntry, 0)
	for rows.Next() {
		var h domain.HistoryEntry
		if err := rows.Scan(&h.ID, &h.ItemID, &h.Action, &h.ActorID, &h.ActorName, &h.Changes, &h.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan history: %w", err)
		}
		out = append(out, h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows: %w", err)
	}
	return out, nil
}
