package main

import (
	"context"
	"kira/internal"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg, err := internal.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := internal.Run(ctx, cfg); err != nil {
		log.Fatal(err)
	}
}
