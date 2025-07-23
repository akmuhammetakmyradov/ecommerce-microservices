package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"stocks/internal/config"
	"stocks/internal/constants"
	"stocks/internal/migrations"
	kconstructor "stocks/internal/repository/kafka"
	"stocks/internal/repository/postgres"
	"stocks/internal/service"
	"stocks/pkg/postgresql"
	"syscall"

	grpcserver "stocks/internal/delivery/grpc"

	tmsql "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	trm "github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	"google.golang.org/grpc"
)

type App struct {
	db         postgresql.Client
	cfg        *config.Configs
	grpcServer *grpc.Server
	gateway    grpcserver.Gateway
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

	driver := tmsql.NewDefaultFactory(db)
	tm := trm.Must(driver)

	kafkaProd, err := kconstructor.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.Topic)
	if err != nil {
		return nil, fmt.Errorf("failed to connect kafka: %w", err)
	}

	repo := postgres.NewRepository(db, tmsql.DefaultCtxGetter)
	svc := service.NewService(repo, tm, kafkaProd)

	// gRPC Server Setup
	grpcServer := grpcserver.NewGRPCServer(svc)

	// gRPC-Gateway Setup
	gateway, err := grpcserver.NewGateway(ctx, cfg.Listen.GRPCPort, cfg.Listen.GatewayPort)
	if err != nil {
		return nil, fmt.Errorf("failed to create gateway: %w", err)
	}

	return &App{
		db:         db,
		cfg:        cfg,
		grpcServer: grpcServer,
		gateway:    gateway,
	}, nil
}

func (a *App) Run() error {
	serverErrors := make(chan error, 2)

	// Start gRPC server
	go func() {
		lis, err := net.Listen("tcp", ":"+a.cfg.Listen.GRPCPort)
		if err != nil {
			serverErrors <- fmt.Errorf("failed to listen gRPC: %w", err)
			return
		}
		log.Printf("✅ gRPC server is running on port %s\n", a.cfg.Listen.GRPCPort)
		if err := a.grpcServer.Serve(lis); err != nil {
			serverErrors <- fmt.Errorf("gRPC server error: %w", err)
		}
	}()

	// Start Gateway server
	go func() {
		log.Printf("✅ gRPC-Gateway is running on port %s\n", a.cfg.Listen.GatewayPort)
		if err := a.gateway.Run(); err != nil {
			serverErrors <- fmt.Errorf("gateway error: %w", err)
		}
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

	var shutdownErrors []error

	// Shutdown gRPC server
	a.grpcServer.GracefulStop()
	log.Println("✅ gRPC server shutdown complete")

	// Shutdown Gateway
	if err := a.gateway.Shutdown(ctx); err != nil {
		shutdownErrors = append(shutdownErrors, fmt.Errorf("gateway shutdown failed: %w", err))
	} else {
		log.Println("✅ Gateway shutdown complete")
	}

	if a.db != nil {
		a.db.Close()
		log.Println("✅ Database connection closed")
	}

	if len(shutdownErrors) > 0 {
		return fmt.Errorf("shutdown completed with errors: %v", shutdownErrors)
	}

	log.Println("✅ Graceful shutdown complete")

	return nil
}
