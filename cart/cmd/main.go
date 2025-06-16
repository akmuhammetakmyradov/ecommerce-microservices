package main

import (
	"cart/internal/bootstrap"
	"log"
)

func main() {
	app := bootstrap.NewApp()

	if err := app.Run(); err != nil {
		log.Fatalf("❌ Application stopped with error: %v", err)
	}
}
