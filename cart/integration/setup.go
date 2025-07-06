package integration

import (
	"cart/internal/bootstrap"
	"context"
	"log"
	"net/http"
	"sync"
	"time"
)

var (
	Client    *http.Client
	BaseURL   string
	cancelCtx context.CancelFunc
	once      sync.Once
)

func Setup() {
	once.Do(func() {
		StartFakeStockService()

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
