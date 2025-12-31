package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Foxtrot-14/FitRang/indexing-worker/elastic"
	"github.com/Foxtrot-14/FitRang/indexing-worker/eventbus"
	"github.com/joho/godotenv"
)

const (
	ProfileIndexEvent = "profile.index"
)

func main() {
	esURL := os.Getenv("ELASTICSEARCH_URL")
	elasticClient, err := elastic.NewElasticClient(esURL)
	if err != nil {
		log.Fatalf("Failed to connect to Elasticsearch: %v", err)
	}

	godotenv.Load(".env")
	cfg := eventbus.Config{
		Brokers: os.Getenv("KAFKA_URI"),
	}

	bus, err := eventbus.NewEventBus(cfg)
	if err != nil {
		log.Fatalf("failed to init event bus: %v", err)
	}

	consumer, err := bus.NewConsumer(
		"indexing-worker",
		[]string{ProfileIndexEvent},
		func(key, value []byte) error {
			elasticClient.IndexProfile(value)
			log.Printf("indexing event: %s", value)
			return nil
		},
	)
	if err != nil {
		log.Fatalf("failed to create consumer: %v", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	log.Println("Kafka consumer started")

	<-ctx.Done()

	log.Println("shutting down consumer...")
	consumer.Close()

	log.Println("consumer stopped cleanly")
}
