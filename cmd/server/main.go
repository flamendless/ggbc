package main

import (
	"context"
	"log"
	"os"

	"github.com/flamendless/ggbc/internal/app"
	"github.com/flamendless/ggbc/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	application, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := application.Run(context.Background()); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}
