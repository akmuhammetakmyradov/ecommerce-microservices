package main

import (
	"log"
	"metrics-consumer/internal/config"
	"metrics-consumer/internal/handler"
	kconstructor "metrics-consumer/internal/kafka"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.GetConfig()
	h := handler.NewHandler()

	c, err := kconstructor.NewConsumer(h, cfg.Kafka.Brokers, cfg.Kafka.Topic, cfg.Kafka.GroupID)
	if err != nil {
		log.Fatalf("Failed to create consumer: %s", err)
	}

	log.Println("✅ Successfully created metrics consumer")

	go func() {
		c.Start()
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan

	log.Printf("Shutdown signal received, exiting... %v", c.Stop())
}
