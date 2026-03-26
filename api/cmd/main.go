package main

import (
	"log"

	"github.com/jorgecabrera/cobre-cli/api/internal/application"
)

func main() {
	cfg := application.LoadConfig()

	app, err := application.New(cfg)
	if err != nil {
		log.Fatalf("failed to initialise application: %v", err)
	}

	log.Fatal(app.Run())
}
