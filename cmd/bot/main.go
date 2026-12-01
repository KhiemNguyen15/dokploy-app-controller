package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/khiemnguyen15/dokploy-app-controller/internal/bot"
	"github.com/khiemnguyen15/dokploy-app-controller/internal/config"
	"github.com/khiemnguyen15/dokploy-app-controller/internal/dokploy"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	controller := bot.New(cfg, dokploy.New(cfg.DokployBaseURL, cfg.DokployAPIKey, cfg.DokployApplicationID))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := controller.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
