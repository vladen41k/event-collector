package main

import (
	"log"

	"github.com/vladen41k/event-collector/config"
	"github.com/vladen41k/event-collector/internal/app"
)

func main() {
	cfg := config.MustLoad()
	if err := app.Start(cfg); err != nil {
		log.Fatalf("Error app Start: %s", err)
	}
}
