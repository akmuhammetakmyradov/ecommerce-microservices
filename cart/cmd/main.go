package main

import (
	"cart/internal/bootstrap"
	"log"
)

func main() {
	app, err := bootstrap.NewApp()
	if err != nil {
		log.Fatalf("❌ Failed to initialize application: %v", err)
	}

	if err := app.Run(); err != nil {
		log.Fatalf("❌ Application stopped with error: %v", err)
	}

	log.Println("✅ Application exited successfully.")
}
