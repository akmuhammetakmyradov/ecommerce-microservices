package integration

import (
	"context"
	"log"
	"net/http"
	"stocks/internal/bootstrap"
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
