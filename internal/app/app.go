package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os/signal"
	"strconv"
	"syscall"

	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/dbpg/pgx-driver/transaction"
	"github.com/wb-go/wbf/logger"

	"github.com/ponchik327/WarehouseControl/internal/config"
	pgxrepo "github.com/ponchik327/WarehouseControl/internal/repository/pgx"
	"github.com/ponchik327/WarehouseControl/internal/service"
	httptransport "github.com/ponchik327/WarehouseControl/internal/transport/http"
)

func Run(ctx context.Context, cfgPath, envPath, webDir string) error {
	cfg, err := config.Load(cfgPath, envPath)
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	log, err := logger.InitLogger(logger.Engine(cfg.Logger.Engine), cfg.App.Name, cfg.App.Env,
		logger.WithLevel(parseLevel(cfg.Logger.Level)),
	)
	if err != nil {
		return fmt.Errorf("logger: %w", err)
	}
	log.Info("starting", "name", cfg.App.Name, "env", cfg.App.Env)

	pg, err := pgxdriver.New(cfg.Postgres.DSN(), log,
		pgxdriver.MaxPoolSize(cfg.Postgres.MaxPoolSize),
		pgxdriver.MaxConnAttempts(cfg.Postgres.MaxConnAttempts),
		pgxdriver.BaseRetryDelay(cfg.Postgres.BaseRetryDelay),
		pgxdriver.MaxRetryDelay(cfg.Postgres.MaxRetryDelay),
	)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer pg.Close()

	tm, err := transaction.NewManager(pg, log)
	if err != nil {
		return fmt.Errorf("tx manager: %w", err)
	}

	userRepo := pgxrepo.NewUserRepo(pg)
	itemRepo := pgxrepo.NewItemRepo(pg, tm)
	historyRepo := pgxrepo.NewHistoryRepo(pg)

	authSvc := service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.TTL, cfg.JWT.Issuer)
	itemSvc := service.NewItemService(itemRepo)
	historySvc := service.NewHistoryService(historyRepo)

	handler := httptransport.NewHandler(authSvc, itemSvc, historySvc)
	router := httptransport.NewRouter(handler, authSvc, log, webDir)

	srv := &http.Server{
		Addr:         net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port)),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	stopCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Info("http listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-stopCtx.Done():
		log.Info("shutting down")
	case err := <-errCh:
		return fmt.Errorf("http: %w", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(stopCtx), cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	log.Info("stopped")
	return nil
}

func parseLevel(s string) logger.Level {
	switch s {
	case "debug":
		return logger.DebugLevel
	case "warn":
		return logger.WarnLevel
	case "error":
		return logger.ErrorLevel
	default:
		return logger.InfoLevel
	}
}
