package bootstrap

import (
	"cart/internal/config"
	"cart/internal/constants"
	httpapi "cart/internal/delivery/http"
	"cart/internal/delivery/http/handler"
	"cart/internal/migrations"
	kconstructor "cart/internal/repository/kafka"
	"cart/internal/repository/postgres"
	"cart/internal/repository/stocks"
	"cart/internal/service"
	"cart/pkg/postgresql"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

type App struct {
	db     postgresql.Client
	cfg    *config.Configs
	server *http.Server
}

func NewApp(ctx context.Context) (*App, error) {
	cfg := config.GetConfig()

	db, err := postgresql.NewPostgres(ctx, cfg)
	if err != nil {
		log.Printf("❌ Failed to connect to DB: %v", err)
		return nil, err
	}

	err = migrations.RunManualMigrations(ctx, db, cfg.Listen.MigrationsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	httpClient := &http.Client{
		Timeout: constants.ServerTimeout,
	}

	mux := http.NewServeMux()

	kafkaProd, err := kconstructor.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.Topic)
	if err != nil {
		return nil, fmt.Errorf("failed to connect kafka: %w", err)
	}

	stockSvc := stocks.NewStockService(httpClient, cfg.Listen.StocksServiceURL)
	repo := postgres.NewRepository(db)
	svc := service.NewService(repo, stockSvc, kafkaProd)
	h := handler.NewHandler(svc)

	httpapi.NewRouter(mux, h)

	server := &http.Server{
		Addr:              ":" + cfg.Listen.Port,
		Handler:           mux,
		ReadHeaderTimeout: constants.ReadHeaderTimeout,
		WriteTimeout:      constants.WriteTimeout,
		IdleTimeout:       constants.IdleTimeout,
	}

	return &App{
		db:     db,
		cfg:    cfg,
		server: server,
	}, nil
}

func (a *App) Run() error {
	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("✅ Server is running on port %s\n", a.cfg.Listen.Port)

		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}

		close(serverErrors)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-quit:
		log.Printf("⚠️ Received signal: %s. Shutting down...\n", sig)
	case err := <-serverErrors:
		return errors.New("server failed to start or stopped unexpectedly: " + err.Error())
	}

	ctx, cancel := context.WithTimeout(context.Background(), constants.ServerTimeout)
	defer cancel()

	if err := a.server.Shutdown(ctx); err != nil {
		log.Printf("❌ Server Shutdown Failed: %v\n", err)
		return errors.New("server shutdown failed: " + err.Error())
	}

	if a.db != nil {
		a.db.Close()
	}

	log.Println("✅ Graceful shutdown complete")

	return nil
}
