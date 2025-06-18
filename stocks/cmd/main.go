package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"stocks/internal/bootstrap"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app, err := bootstrap.NewApp(ctx)
	if err != nil {
		log.Fatalf("❌ Failed to initialize application: %v", err)
	}

	if err := app.Run(); err != nil {
		log.Fatalf("❌ Application stopped with error: %v", err)
	}

	log.Println("✅ Application exited successfully.")
}
