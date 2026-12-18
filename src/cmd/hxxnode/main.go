package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hxxnetwork/hxxnetwork/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx); err != nil {
		log.Printf("node stopped with error: %v", err)
		os.Exit(1)
	}
}
