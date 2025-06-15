package main

import (
	"log"
	"stocks/internal/bootstrap"
)

func main() {
	app := bootstrap.NewApp()

	if err := app.Run(); err != nil {
		log.Fatalf("❌ Application stopped with error: %v", err)
	}
}
