package main

import (
	"fmt"
	"kafkacleanarch/config"
	"kafkacleanarch/internal/kafka"
)

func main() {

	cfg := config.LoadConfig()

	producer, err := kafka.NewProducer(cfg.Brokers, cfg.Topic)
	if err != nil {
		panic(err)
	}
	defer producer.Close()

	err = producer.ProduceMsg("Hello Kafka!")
	if err != nil {
		fmt.Println("Error producing message:", err)
	}
}
