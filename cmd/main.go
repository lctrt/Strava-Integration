package main

import (
	"fmt"
	"log"
	"net/http"

	"strava-integration/internal/config"
	"strava-integration/internal/db"
	"strava-integration/internal/handlers"
)

func main() {
	cfg := config.Load()

	database, err := db.Connect(cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	h := handlers.New(database)

	http.HandleFunc("/", h.Home)
	http.HandleFunc("/sync", h.Sync)
	http.HandleFunc("/export", h.Export)

	fmt.Printf("Server starting on %s\n", cfg.ServerAddr)
	log.Fatal(http.ListenAndServe(cfg.ServerAddr, nil))
}
