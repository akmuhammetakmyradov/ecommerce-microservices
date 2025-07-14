package kafka

import (
	"log"
	"strings"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

const (
	sessionTimeoutMs   = 300000
	heartbeatInterval  = 100000
	maxPollInterval    = 600000
	noTimeout          = -1
	autoCommitInterval = 5000
)

type Handler interface {
	HandleMessage(message []byte, topic kafka.Offset) error
}

type Consumer struct {
	consumer *kafka.Consumer
	handler  Handler
	stop     bool
}

func NewConsumer(handler Handler, address []string, topic, consumerGroup string) (*Consumer, error) {
	config := &kafka.ConfigMap{
		"bootstrap.servers":        strings.Join(address, ","),
		"group.id":                 consumerGroup,
		"session.timeout.ms":       sessionTimeoutMs,
		"heartbeat.interval.ms":    heartbeatInterval,
		"max.poll.interval.ms":     maxPollInterval,
		"enable.auto.offset.store": false,
		"enable.auto.commit":       true,
		"auto.commit.interval.ms":  autoCommitInterval,
		"auto.offset.reset":        "earliest",
	}

	c, err := kafka.NewConsumer(config)
	if err != nil {
		return nil, err
	}

	if err := c.Subscribe(topic, nil); err != nil {
		return nil, err
	}

	return &Consumer{
		consumer: c,
		handler:  handler,
	}, nil
}

func (c *Consumer) Start() {
	for {
		kafkaMsg, err := c.consumer.ReadMessage(noTimeout)
		if err != nil {
			log.Printf("Consumer error: %s", err)
			if kafkaError, ok := err.(kafka.Error); ok {
				if kafkaError.Code() == kafka.ErrAllBrokersDown {
					log.Println("⚠️ All Kafka brokers are down")
				}
			}
		}

		if kafkaMsg == nil {
			continue
		}

		if err := c.handler.HandleMessage(kafkaMsg.Value, kafkaMsg.TopicPartition.Offset); err != nil {
			log.Printf("Consumer error: %s", err)
			continue
		}

		if _, err := c.consumer.StoreMessage(kafkaMsg); err != nil {
			log.Printf("Consumer error: %s", err)
			continue
		}
	}
}

func (c *Consumer) Stop() error {
	c.stop = true
	if _, err := c.consumer.Commit(); err != nil {
		return err
	}

	return c.consumer.Close()
}
