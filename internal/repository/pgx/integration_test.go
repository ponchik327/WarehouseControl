//go:build integration

package pgxrepo_test

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpg "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/dbpg/pgx-driver/transaction"
	"github.com/wb-go/wbf/logger"

	"github.com/ponchik327/WarehouseControl/internal/domain"
	pgxrepo "github.com/ponchik327/WarehouseControl/internal/repository/pgx"
)

var (
	sharedPG       *pgxdriver.Postgres
	sharedTM       transaction.Manager
	sharedOnce     sync.Once
	errSetupShared error
)

func setupShared(t *testing.T) (*pgxdriver.Postgres, transaction.Manager) {
	t.Helper()
	sharedOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		container, err := tcpg.Run(ctx, "postgres:16-alpine",
			tcpg.WithDatabase("warehouse"),
			tcpg.WithUsername("warehouse"),
			tcpg.WithPassword("warehouse"),
			testcontainers.WithWaitStrategy(
				wait.ForLog("database system is ready to accept connections").
					WithOccurrence(2).WithStartupTimeout(60*time.Second),
			),
		)
		if err != nil {
			errSetupShared = err
			return
		}
		dsn, err := container.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			errSetupShared = err
			return
		}

		log, _ := logger.InitLogger(logger.SlogEngine, "test", "test")

		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			errSetupShared = err
			return
		}
		mig, err := os.ReadFile(filepath.Join("..", "..", "..", "migrations", "0001_init.up.sql"))
		if err != nil {
			errSetupShared = err
			return
		}
		if _, err := pool.Exec(ctx, string(mig)); err != nil {
			errSetupShared = err
			return
		}
		pool.Close()

		pg, err := pgxdriver.New(dsn, log, pgxdriver.MaxConnAttempts(5))
		if err != nil {
			errSetupShared = err
			return
		}
		tm, err := transaction.NewManager(pg, log)
		if err != nil {
			errSetupShared = err
			return
		}
		sharedPG = pg
		sharedTM = tm
	})
	require.NoError(t, errSetupShared)
	return sharedPG, sharedTM
}

func TestItemRepo_CRUDAndHistory(t *testing.T) {
	pg, tm := setupShared(t)
	ctx := context.Background()

	userRepo := pgxrepo.NewUserRepo(pg)
	itemRepo := pgxrepo.NewItemRepo(pg, tm)
	historyRepo := pgxrepo.NewHistoryRepo(pg)

	admin, err := userRepo.GetByUsername(ctx, "admin")
	require.NoError(t, err)

	created, err := itemRepo.Create(ctx, admin, domain.ItemInput{Name: "Widget", Description: "d", Quantity: 5, Price: 1.5})
	require.NoError(t, err)
	require.Equal(t, "Widget", created.Name)

	updated, err := itemRepo.Update(ctx, admin, created.ID, domain.ItemInput{Name: "Widget v2", Description: "d", Quantity: 10, Price: 1.5})
	require.NoError(t, err)
	require.Equal(t, 10, updated.Quantity)

	items, err := itemRepo.List(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, items)

	hist, err := historyRepo.List(ctx, domain.HistoryFilter{ItemID: &created.ID})
	require.NoError(t, err)
	require.Len(t, hist, 2)
	require.Equal(t, domain.ActionUpdate, hist[0].Action)
	require.Equal(t, domain.ActionInsert, hist[1].Action)
	require.NotNil(t, hist[0].ActorName)
	require.Equal(t, "admin", *hist[0].ActorName)

	require.NoError(t, itemRepo.Delete(ctx, admin, created.ID))
	hist, err = historyRepo.List(ctx, domain.HistoryFilter{ItemID: &created.ID})
	require.NoError(t, err)
	require.Len(t, hist, 3)
	require.Equal(t, domain.ActionDelete, hist[0].Action)
}
