package config

import (
	"os"
	"strings"
)

type KafkaConfig struct {
	Brokers []string
	Topic   string
}

func LoadConfig() *KafkaConfig {
	brokersEnv := os.Getenv("KAFKA_BROKERS")
	topic := os.Getenv("KAFKA_TOPIC")

	brokers := []string{"localhost:9092"}
	if brokersEnv != "" {
		brokers = strings.Split(brokersEnv, ",")
	}

	if topic == "" {
		topic = "test-topic"
	}

	return &KafkaConfig{
		Brokers: brokers,
		Topic:   topic,
	}
}
