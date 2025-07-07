package integration

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"stocks/internal/bootstrap"
	"stocks/internal/config"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	Client    *http.Client
	BaseURL   string
	cancelCtx context.CancelFunc
	once      sync.Once
)

func Setup() {
	once.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		cancelCtx = cancel

		app, err := bootstrap.NewApp(ctx)
		if err != nil {
			log.Fatalf("❌ Failed to initialize app: %v", err)
		}

		go func() {
			if err := app.Run(); err != nil {
				log.Printf("⚠️ app.Run() returned error: %v", err)
			}
		}()

		BaseURL = "http://localhost:" + app.Config().Listen.Port
		Client = &http.Client{}

		time.Sleep(100 * time.Millisecond)
	})
}

func Teardown() {
	if cancelCtx != nil {
		cancelCtx()
	}
}

func SpinUpPostgresTestContainer(t *testing.T) (testcontainers.Container, string) {
	ctx := context.Background()
	cfg := config.GetConfig()
	psqlPort := fmt.Sprintf("%s/tcp", cfg.Postgres.Port)

	scriptPath := "../../database/init_stocks_db.sh"
	absScriptPath, err := filepath.Abs(scriptPath)
	require.NoError(t, err)

	req := testcontainers.ContainerRequest{
		Image:        "postgres:14.1-alpine",
		ExposedPorts: []string{psqlPort},
		Env: map[string]string{
			"POSTGRES_DB":       cfg.Postgres.DbName,
			"POSTGRES_USER":     cfg.Postgres.UserName,
			"POSTGRES_PASSWORD": cfg.Postgres.Password,
		},
		Files: []testcontainers.ContainerFile{
			{
				HostFilePath:      absScriptPath,
				ContainerFilePath: "/docker-entrypoint-initdb.d/init_stocks_db.sh",
				FileMode:          0o755,
			},
		},
		WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(30 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err)

	host, err := container.Host(ctx)
	require.NoError(t, err)

	port, err := container.MappedPort(ctx, "5432")
	require.NoError(t, err)

	dsn := fmt.Sprintf("postgres://user_stocks:password@%s:%s/stocks?sslmode=disable", host, port.Port())

	return container, dsn
}
