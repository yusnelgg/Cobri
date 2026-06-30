package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cobri/cobri/internal/blockchain"
	"github.com/cobri/cobri/internal/config"
	"github.com/cobri/cobri/internal/db"
	"github.com/nats-io/nats.go"
)

func main() {
	cfg := config.Load()

	database, err := db.New(cfg.Database.DSN())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()

	nc, err := nats.Connect(cfg.NATS.URL)
	if err != nil {
		log.Fatalf("failed to connect to NATS: %v", err)
	}
	defer nc.Close()

	listener := blockchain.NewListener(database, nc, blockchain.ListenerConfig{
		PollInterval: cfg.Blockchain.PollInterval,
		Confirmations: map[string]int{
			"solana":   1,
			"polygon":  12,
			"bsc":      15,
			"ethereum": 12,
			"base":     12,
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go listener.Start(ctx)

	log.Println("[listener] blockchain listener started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[listener] shutting down...")
	cancel()
	listener.Stop()
	time.Sleep(100 * time.Millisecond)
}
