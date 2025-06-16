package bootstrap

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"stocks/internal/config"
	httpapi "stocks/internal/delivery/http"
	"stocks/internal/delivery/http/handler"
	"stocks/internal/repository/postgres"
	"stocks/internal/service"
	"stocks/pkg/postgresql"

	"syscall"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

type App struct {
	db     *pgxpool.Pool
	cfg    *config.Configs
	server *http.Server
}

func NewApp() *App {
	cfg := config.GetConfig()

	db, err := postgresql.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to connect to DB: %v", err)
	}

	mux := http.NewServeMux()
	// TODO: Register routes here
	repo := postgres.NewRepository(db)
	svc := service.NewService(repo)
	h := handler.NewHandler(svc)

	httpapi.NewRouter(mux, h)

	server := &http.Server{
		Addr:    ":" + cfg.Listen.Port,
		Handler: mux,
	}

	return &App{
		db:     db,
		cfg:    cfg,
		server: server,
	}
}

func (a *App) Run() error {
	go func() {
		log.Printf("✅ Server is running on port %s\n", a.cfg.Listen.Port)
		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Listen error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	sig := <-quit
	log.Printf("⚠️ Received signal: %s. Shutting down...\n", sig)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := a.server.Shutdown(ctx); err != nil {
		log.Printf("❌ Server Shutdown Failed: %v\n", err)
	}

	if a.db != nil {
		a.db.Close()
	}

	log.Println("✅ Graceful shutdown complete")
	return nil
}
